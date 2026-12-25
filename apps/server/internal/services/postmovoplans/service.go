// Package postmovoplans holds PostMovo's plans: Essentials, Team and Agency,
// each at one price for a number of channels. Signing up, connecting channels
// and preparing posts is free; the first post that goes out asks for a plan,
// whose free trial starts with a card. Accounts made before the plans went on
// sale keep the Free plan. The package answers the limit checks upstream
// already makes (channels, team members, storage) and the ones only PostMovo
// has (whether anything goes out, X, scheduled posts per channel, channels
// locked over the plan's count).
package postmovoplans

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/uptrace/bun"

	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/entitlements"
	"github.com/openpost/backend/internal/services/medialifecycle"
)

// Plan is a plan's ID.
type Plan string

const (
	// None is an organization that has not picked a plan yet. It is worked out,
	// never stored.
	None Plan = "none"
	// Free is what accounts made before the plans went on sale keep.
	Free       Plan = "free"
	Essentials Plan = "essentials"
	Team       Plan = "team"
	Agency     Plan = "agency"
)

// Name is what customers read. It is the same in every language.
func (p Plan) Name() string {
	if p == "" {
		return ""
	}
	return strings.ToUpper(string(p[:1])) + string(p[1:])
}

const platformX = "x"

var (
	// ErrTrialUsed means the organization already had its trial.
	ErrTrialUsed = errors.New("the free trial was already used")
	// ErrTrialNeedsPlan means the trial starts in the checkout, with a plan.
	ErrTrialNeedsPlan = errors.New("the free trial starts with a plan")
	// ErrTrialNotNeeded means the organization already pays for a plan.
	ErrTrialNotNeeded = errors.New("this organization already has a paid plan")
	// ErrNoOrganization means the workspace has no organization to hold a plan.
	ErrNoOrganization = errors.New("workspace has no organization")
)

// LimitError is a plan limit the customer reached. Its text is shown to them.
type LimitError struct{ Message string }

func (e *LimitError) Error() string { return e.Message }

// Standing is an organization's plan at a moment.
type Standing struct {
	OrganizationID string
	// Plan is the plan in effect: the picked one during its trial, Team during
	// a trial without a card.
	Plan Plan
	// TrialActive reports a running trial; TrialClaimed one that was ever started.
	TrialActive    bool
	TrialClaimed   bool
	TrialStartedAt time.Time
	TrialEndsAt    time.Time
	// PaidChannels is how many channels a plan with a price connects, zero
	// without one.
	PaidChannels int
	BillingCycle string
	// BillingEmail is where invoices go; empty means the organization owner's.
	BillingEmail string
	Limits       Limits
	// Subscription is the subscription behind the plan, if there is one.
	Subscription Subscription
}

// Paid reports a plan the customer pays for, which a trial is not.
func (s Standing) Paid() bool { return !s.TrialActive && planRank(s.Plan) > planRank(Free) }

// Service reads and changes organization plans.
type Service struct {
	db    *bun.DB
	now   func() time.Time
	usage usageCache

	// selling is on when plans can be bought here. Organizations made at or
	// after freePlanEnds have no Free plan; zero keeps it for everybody.
	selling      bool
	freePlanEnds time.Time
}

// NewService returns the plan service. It also is the entitlement service of
// an instance that sells plans.
func NewService(db *bun.DB) *Service {
	return &Service{db: db, now: func() time.Time { return time.Now().UTC() }}
}

// Sell puts the plans on sale: a trial then starts in the checkout, with a
// plan and a card, and an organization made at or after freePlanEnds has no
// plan until it picks one. Call it before the service is used.
func (s *Service) Sell(freePlanEnds time.Time) {
	s.selling, s.freePlanEnds = true, freePlanEnds
}

// OrganizationOfWorkspace returns the organization that holds the workspace's plan.
func (s *Service) OrganizationOfWorkspace(ctx context.Context, workspaceID string) (string, error) {
	return organizationOfWorkspaceWithDB(ctx, s.db, workspaceID)
}

func organizationOfWorkspaceWithDB(ctx context.Context, db bun.IDB, workspaceID string) (string, error) {
	var organizationID sql.NullString
	err := db.NewSelect().Model((*models.Workspace)(nil)).Column("organization_id").Where("id = ?", workspaceID).Scan(ctx, &organizationID)
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(organizationID.String) == "" {
		return "", ErrNoOrganization
	}
	return organizationID.String, nil
}

// Standing returns the organization's plan now.
func (s *Service) Standing(ctx context.Context, organizationID string) (Standing, error) {
	return s.standingWithDB(ctx, s.db, organizationID)
}

// HoldStanding returns the organization's plan and keeps everybody else from
// changing it until the transaction ends. An organization that never had a plan
// has nothing to hold and gets sql.ErrNoRows.
func (s *Service) HoldStanding(ctx context.Context, tx bun.Tx, organizationID string) (Standing, error) {
	var held string
	if err := tx.NewSelect().Model((*models.OrganizationPlan)(nil)).Column("organization_id").
		Where("organization_id = ?", organizationID).For("UPDATE").Scan(ctx, &held); err != nil {
		return Standing{}, fmt.Errorf("locking organization plan: %w", err)
	}
	return s.standingWithDB(ctx, tx, organizationID)
}

func (s *Service) standingWithDB(ctx context.Context, db bun.IDB, organizationID string) (Standing, error) {
	var row models.OrganizationPlan
	err := db.NewSelect().Model(&row).Where("organization_id = ?", organizationID).Scan(ctx)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return Standing{}, fmt.Errorf("loading organization plan: %w", err)
	}
	standing := Standing{OrganizationID: organizationID, Plan: Free, BillingCycle: "monthly"}
	if err == nil {
		standing.Plan = Plan(row.Plan)
		standing.BillingCycle = row.BillingCycle
		standing.BillingEmail = row.BillingEmail
		standing.TrialClaimed = !row.TrialStartedAt.IsZero()
		standing.TrialStartedAt = row.TrialStartedAt
		standing.TrialEndsAt = row.TrialEndsAt
		standing.Subscription = subscriptionOf(row)
		switch {
		case standing.Subscription.Trialing():
			standing.TrialActive = true
			standing.TrialEndsAt = standing.Subscription.paidUntil()
		case standing.Plan == Free && row.TrialEndsAt.After(s.now()):
			standing.TrialActive = true
			standing.Plan = Team
		}
	}
	if standing.Plan == Free {
		if standing.Plan, err = s.planWithoutPayment(ctx, db, organizationID); err != nil {
			return Standing{}, err
		}
	}
	standing.Limits = limitsFor(standing.Plan, row.Channels)
	if planRank(standing.Plan) > planRank(Free) {
		standing.PaidChannels = int(standing.Limits.Channels)
	}
	return standing, nil
}

// PlanWithoutPayment is the plan the organization has once nothing pays for
// another one: Free or None.
func (s *Service) PlanWithoutPayment(ctx context.Context, organizationID string) (Plan, error) {
	return s.planWithoutPayment(ctx, s.db, organizationID)
}

// planWithoutPayment is the plan of an organization that pays for none: Free
// when it was made before that plan ended.
func (s *Service) planWithoutPayment(ctx context.Context, db bun.IDB, organizationID string) (Plan, error) {
	if !s.selling || s.freePlanEnds.IsZero() {
		return Free, nil
	}
	late, err := db.NewSelect().Model((*models.Organization)(nil)).
		Where("id = ? AND created_at >= ?", organizationID, s.freePlanEnds).Exists(ctx)
	if err != nil {
		return "", fmt.Errorf("loading organization age: %w", err)
	}
	if late {
		return None, nil
	}
	return Free, nil
}

// StandingOfWorkspace returns the plan of the workspace's organization.
func (s *Service) StandingOfWorkspace(ctx context.Context, workspaceID string) (Standing, error) {
	organizationID, err := s.OrganizationOfWorkspace(ctx, workspaceID)
	if err != nil {
		return Standing{}, err
	}
	return s.Standing(ctx, organizationID)
}

// ClaimTrial starts the organization's Team trial without a card. It runs once,
// on the Free plan, and only until the plans are on sale.
func (s *Service) ClaimTrial(ctx context.Context, organizationID string) (Standing, error) {
	if s.selling {
		return Standing{}, ErrTrialNeedsPlan
	}
	now := s.now()
	row := models.OrganizationPlan{
		OrganizationID: organizationID, Plan: string(Free), BillingCycle: "monthly",
		TrialStartedAt: now, TrialEndsAt: now.AddDate(0, 0, TrialDays), UpdatedAt: now,
	}
	result, err := s.db.NewInsert().Model(&row).
		On("CONFLICT (organization_id) DO UPDATE").
		Set("trial_started_at = EXCLUDED.trial_started_at, trial_ends_at = EXCLUDED.trial_ends_at, updated_at = EXCLUDED.updated_at").
		Where("organization_plan.trial_started_at IS NULL AND organization_plan.plan = ?", string(Free)).
		Exec(ctx)
	if err != nil {
		return Standing{}, fmt.Errorf("claiming trial: %w", err)
	}
	standing, err := s.Standing(ctx, organizationID)
	if err != nil {
		return Standing{}, err
	}
	if changed, _ := result.RowsAffected(); changed == 0 {
		if standing.Paid() {
			return Standing{}, ErrTrialNotNeeded
		}
		return Standing{}, ErrTrialUsed
	}
	return standing, nil
}

// SetPlan stores a plan for the organization. It connects the plan's own
// channels, or as many as are granted when that is more.
func (s *Service) SetPlan(ctx context.Context, organizationID string, plan Plan, channels int, cycle string) (Standing, error) {
	if _, sold := PackageOf(plan); !sold {
		if plan != Free {
			return Standing{}, fmt.Errorf("unknown plan %q", plan)
		}
		channels = 0
	}
	if cycle != "yearly" {
		cycle = "monthly"
	}
	row := models.OrganizationPlan{OrganizationID: organizationID, Plan: string(plan), Channels: channels, BillingCycle: cycle, UpdatedAt: s.now()}
	if _, err := s.db.NewInsert().Model(&row).
		On("CONFLICT (organization_id) DO UPDATE").
		Set("plan = EXCLUDED.plan, channels = EXCLUDED.channels, billing_cycle = EXCLUDED.billing_cycle, updated_at = EXCLUDED.updated_at").
		Exec(ctx); err != nil {
		return Standing{}, fmt.Errorf("saving organization plan: %w", err)
	}
	if plan != Free {
		if err := forgetEnd(ctx, s.db, organizationID); err != nil {
			return Standing{}, err
		}
	}
	if err := planChanged(ctx, s.db, organizationID); err != nil {
		return Standing{}, err
	}
	return s.Standing(ctx, organizationID)
}

// SetBillingEmail stores where the organization's invoices go. An empty
// address goes back to the organization owner's.
func (s *Service) SetBillingEmail(ctx context.Context, organizationID, email string) error {
	row := models.OrganizationPlan{OrganizationID: organizationID, Plan: string(Free), BillingCycle: "monthly", BillingEmail: strings.TrimSpace(email), UpdatedAt: s.now()}
	if _, err := s.db.NewInsert().Model(&row).
		On("CONFLICT (organization_id) DO UPDATE").
		Set("billing_email = EXCLUDED.billing_email, updated_at = EXCLUDED.updated_at").
		Exec(ctx); err != nil {
		return fmt.Errorf("saving billing email: %w", err)
	}
	return nil
}

// Members counts the people who work in the organization's workspaces.
func (s *Service) Members(ctx context.Context, organizationID string) (int, error) {
	var count int
	if err := s.db.NewSelect().TableExpr("workspace_members AS member").ColumnExpr("count(DISTINCT member.user_id)").
		Join("JOIN workspaces AS workspace ON workspace.id = member.workspace_id").
		Where("workspace.organization_id = ? AND member.status = ?", organizationID, models.WorkspaceMemberStatusActive).
		Scan(ctx, &count); err != nil {
		return 0, fmt.Errorf("counting organization members: %w", err)
	}
	return count, nil
}

// StandingOfUser returns the best plan among the organizations a person
// belongs to. API keys, app clients and API usage belong to the person, so
// they follow that plan. One that keeps the person out does not count, and a
// person in no organization is on Free.
func (s *Service) StandingOfUser(ctx context.Context, userID string) (Standing, error) {
	var organizationIDs []string
	if err := s.db.NewSelect().TableExpr("organization_members AS seat").ColumnExpr("seat.organization_id").
		Where("seat.user_id = ?", userID).
		Where(`NOT EXISTS (SELECT 1 FROM workspace_members AS member JOIN workspaces AS workspace ON workspace.id = member.workspace_id
			WHERE member.user_id = seat.user_id AND workspace.organization_id = seat.organization_id AND member.plan_paused_at IS NOT NULL)`).
		OrderExpr("seat.created_at ASC").Scan(ctx, &organizationIDs); err != nil {
		return Standing{}, fmt.Errorf("loading organizations: %w", err)
	}
	best := Standing{Plan: Free, BillingCycle: "monthly", Limits: limitsFor(Free, 0)}
	for index, organizationID := range organizationIDs {
		standing, err := s.Standing(ctx, organizationID)
		if err != nil {
			return Standing{}, err
		}
		if index == 0 || planRank(standing.Plan) > planRank(best.Plan) {
			best = standing
		}
	}
	return best, nil
}

// ResetTrial lets the organization claim the trial again, ending one that is
// running. For support: a customer who could not use their trial.
func (s *Service) ResetTrial(ctx context.Context, organizationID string) error {
	_, err := s.db.NewUpdate().Model((*models.OrganizationPlan)(nil)).
		Set("trial_started_at = NULL, trial_ends_at = NULL, updated_at = ?", s.now()).
		Where("organization_id = ?", organizationID).
		Exec(ctx)
	if err != nil {
		return fmt.Errorf("resetting trial: %w", err)
	}
	return nil
}

type channelRow struct {
	Channel

	ID          string `bun:"id"`
	WorkspaceID string `bun:"workspace_id"`
}

// channelsWithDB lists the organization's channels in the order the plan gives
// them its places: first those somebody chose to keep, then the oldest.
func channelsWithDB(ctx context.Context, db bun.IDB, organizationID string) ([]channelRow, error) {
	var rows []channelRow
	err := db.NewSelect().
		TableExpr("social_accounts AS account").
		ColumnExpr("account.id, account.workspace_id, account.platform, account.account_id, account.instance_url").
		ColumnExpr("COALESCE(NULLIF(account.account_username, ''), account.platform) AS name").
		Join("JOIN workspaces AS workspace ON workspace.id = account.workspace_id").
		Where("workspace.organization_id = ?", organizationID).
		Where("account.is_active = ?", true).
		OrderExpr("account.plan_kept DESC, account.created_at ASC, account.id ASC").
		Scan(ctx, &rows)
	if err != nil {
		return nil, fmt.Errorf("loading organization channels: %w", err)
	}
	return rows, nil
}

// lockedChannels names the channels the limits leave without a place.
func lockedChannels(rows []channelRow, limits Limits) []string {
	kept := int64(0)
	locked := []string{}
	for _, row := range rows {
		switch {
		case row.Platform == platformX && !limits.X:
			locked = append(locked, row.ID)
		case limits.Channels != Unlimited && kept >= limits.Channels:
			locked = append(locked, row.ID)
		default:
			kept++
		}
	}
	return locked
}

// Channels returns how many channels the organization has connected and which
// of them the plan locks: X channels on a plan without X, and every channel
// past the plan's count. A locked channel stays connected and keeps its posts,
// but nothing publishes to it.
func (s *Service) Channels(ctx context.Context, standing Standing) (connected int, locked []string, err error) {
	rows, err := channelsWithDB(ctx, s.db, standing.OrganizationID)
	if err != nil {
		return 0, nil, err
	}
	return len(rows), lockedChannels(rows, standing.Limits), nil
}

// Check answers upstream's limit checks from the plan: connected channels,
// team members, workspaces and stored media. Every other limit is open.
func (s *Service) Check(ctx context.Context, req entitlements.Request) (entitlements.Decision, error) {
	return s.CheckWithDB(ctx, s.db, req)
}

// CheckWithDB is Check through the caller's transaction.
func (s *Service) CheckWithDB(ctx context.Context, db bun.IDB, req entitlements.Request) (entitlements.Decision, error) {
	decision := entitlements.Decision{Allowed: true, Current: req.Current, Amount: req.Amount}
	if req.Amount <= 0 {
		decision.Allowed = false
		return decision, fmt.Errorf("entitlement check amount must be positive")
	}
	switch req.Limit {
	case entitlements.LimitSocialAccounts, entitlements.LimitTeamMembers, entitlements.LimitWorkspaces, entitlements.LimitMediaBytesStored:
	default:
		decision.Unlimited = true
		return decision, nil
	}
	organizationID, err := organizationOfRequest(ctx, db, req)
	if err != nil {
		return entitlements.Decision{}, err
	}
	if organizationID == "" {
		decision.Unlimited = true
		return decision, nil
	}
	standing, err := s.standingWithDB(ctx, db, organizationID)
	if err != nil {
		return entitlements.Decision{}, err
	}
	limit, reason := standing.Limits.Users, "Inviting people comes with Team and Agency."
	switch req.Limit {
	case entitlements.LimitWorkspaces:
		limit, reason = standing.Limits.Workspaces, "More than one workspace comes with Team and Agency."
	case entitlements.LimitMediaBytesStored:
		limit, reason = standing.Limits.StorageBytes, "Your media storage is full. Delete unused media or upgrade your plan, then upload again."
		// The caller counted its own workspace; storage is the organization's.
		elsewhere, err := storedOutsideWorkspace(ctx, db, organizationID, req.WorkspaceID)
		if err != nil {
			return entitlements.Decision{}, err
		}
		decision.Current += elsewhere
	case entitlements.LimitSocialAccounts:
		limit, reason = standing.Limits.Channels, channelLimitReason(standing)
		// Channels count across the organization, not one workspace.
		rows, err := channelsWithDB(ctx, db, organizationID)
		if err != nil {
			return entitlements.Decision{}, err
		}
		decision.Current = int64(len(rows))
	}
	if limit == Unlimited {
		decision.Unlimited = true
		return decision, nil
	}
	// The team counts its seats itself, so the reason also comes with a
	// request that still fits.
	decision.Limit, decision.Reason = limit, reason
	decision.Allowed = decision.Current+req.Amount <= limit
	return decision, nil
}

func channelLimitReason(standing Standing) string {
	if standing.Plan == None {
		return fmt.Sprintf("You can connect %d channels without a plan. Choose one to connect more.", standing.Limits.Channels)
	}
	return fmt.Sprintf("Your plan connects %d channels. Upgrade to connect more.", standing.Limits.Channels)
}

// StoredBytes sums the media of the organization's workspaces.
func (s *Service) StoredBytes(ctx context.Context, organizationID string) (int64, error) {
	return storedOutsideWorkspace(ctx, s.db, organizationID, "")
}

// storedOutsideWorkspace sums the media of the organization's other workspaces.
func storedOutsideWorkspace(ctx context.Context, db bun.IDB, organizationID, workspaceID string) (int64, error) {
	var others []string
	if err := db.NewSelect().Model((*models.Workspace)(nil)).Column("id").
		Where("organization_id = ? AND id <> ?", organizationID, workspaceID).Scan(ctx, &others); err != nil {
		return 0, fmt.Errorf("loading organization workspaces: %w", err)
	}
	total := int64(0)
	for _, id := range others {
		stored, err := medialifecycle.StoredBytes(ctx, db, id, "")
		if err != nil {
			return 0, fmt.Errorf("counting stored media: %w", err)
		}
		total += stored
	}
	return total, nil
}

// organizationOfRequest names the organization a limit check is about, or
// nothing when the request has no organization to hold a plan.
func organizationOfRequest(ctx context.Context, db bun.IDB, req entitlements.Request) (string, error) {
	if organizationID := strings.TrimSpace(req.OrganizationID); organizationID != "" {
		return organizationID, nil
	}
	if strings.TrimSpace(req.WorkspaceID) == "" {
		return "", nil
	}
	organizationID, err := organizationOfWorkspaceWithDB(ctx, db, req.WorkspaceID)
	if errors.Is(err, ErrNoOrganization) || errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return organizationID, err
}

// CheckScheduling rejects scheduling the publication for a future time when
// the plan's scheduled-post limits are full: posts per channel, and threads
// across the organization. A zero time means the publication's stored one. A
// post that goes out now is never held back.
func (s *Service) CheckScheduling(ctx context.Context, publicationID string, at time.Time) error {
	return s.CheckSchedulingWithDB(ctx, s.db, publicationID, at)
}

// CheckSchedulingWithDB reads the queue under the caller's organization lock,
// so counting and queue admission can commit together. Each destination counts
// at its own time: one that goes out now takes no place, one planned for later
// does even when another destination of the post goes out now.
func (s *Service) CheckSchedulingWithDB(ctx context.Context, db bun.IDB, publicationID string, at time.Time) error {
	now := s.now()
	var post models.Publication
	if err := db.NewSelect().Model(&post).Column("workspace_id", "scheduled_at").Where("id = ?", publicationID).Scan(ctx); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}
		return err
	}
	if at.IsZero() {
		at = post.ScheduledAt
	}
	if at.IsZero() {
		return nil
	}
	soon := now.Add(2 * time.Minute)
	if !at.After(soon) {
		later, err := db.NewSelect().Model((*models.Rendition)(nil)).
			Where("publication_id = ? AND status <> ? AND schedule_override > ?", publicationID, models.RenditionStatusPublished, soon).
			Exists(ctx)
		if err != nil {
			return fmt.Errorf("reading destination times: %w", err)
		}
		if !later {
			return nil
		}
	}
	organizationID, err := organizationOfWorkspaceWithDB(ctx, db, post.WorkspaceID)
	if errors.Is(err, ErrNoOrganization) {
		return nil
	}
	if err != nil {
		return err
	}
	standing, err := s.standingWithDB(ctx, db, organizationID)
	if err != nil {
		return err
	}
	if err := s.checkScheduledPerChannel(ctx, db, standing, publicationID, at, now); err != nil {
		return err
	}
	return s.checkScheduledThreads(ctx, db, standing, publicationID, now)
}

func (s *Service) checkScheduledPerChannel(ctx context.Context, db bun.IDB, standing Standing, publicationID string, at, now time.Time) error {
	perChannel := standing.Limits.ScheduledPostsPerChannel
	if perChannel == Unlimited {
		return nil
	}
	var full []string
	err := db.NewSelect().
		TableExpr("renditions AS mine").
		ColumnExpr("COALESCE(NULLIF(account.account_username, ''), account.platform)").
		Join("JOIN social_accounts AS account ON account.id = mine.social_account_id").
		Where("mine.publication_id = ? AND mine.status <> ?", publicationID, models.RenditionStatusPublished).
		Where("COALESCE(mine.schedule_override, ?) > ?", at, now.Add(2*time.Minute)).
		Where(`(SELECT count(DISTINCT other.publication_id) FROM renditions AS other
			JOIN publications AS post ON post.id = other.publication_id
			WHERE other.social_account_id = mine.social_account_id AND post.id <> ?
			AND post.status IN (?, ?) AND other.status IN (?, ?)
			AND COALESCE(other.schedule_override, post.scheduled_at) > ?) >= ?`,
			publicationID, models.PublicationStatusScheduled, models.PublicationStatusPublishing,
			models.RenditionStatusScheduled, models.RenditionStatusPublishing, now, perChannel).
		OrderExpr("1").
		Scan(ctx, &full)
	if err != nil {
		return fmt.Errorf("counting scheduled posts: %w", err)
	}
	if len(full) > 0 {
		return &LimitError{Message: fmt.Sprintf("The Free plan holds %d scheduled posts per channel, and there is no room left on %s. Choose a plan to schedule more.", perChannel, strings.Join(full, ", "))}
	}
	return nil
}

func (s *Service) checkScheduledThreads(ctx context.Context, db bun.IDB, standing Standing, publicationID string, now time.Time) error {
	threads := standing.Limits.ScheduledThreads
	if threads == Unlimited {
		return nil
	}
	segments, err := db.NewSelect().Model((*models.PublicationSegment)(nil)).Where("publication_id = ?", publicationID).Count(ctx)
	if err != nil {
		return fmt.Errorf("counting thread posts: %w", err)
	}
	if segments <= 1 {
		return nil
	}
	others, err := db.NewSelect().
		TableExpr("publications AS post").
		Join("JOIN workspaces AS workspace ON workspace.id = post.workspace_id").
		Where("workspace.organization_id = ?", standing.OrganizationID).
		Where("post.id <> ? AND post.status IN (?, ?)", publicationID, models.PublicationStatusScheduled, models.PublicationStatusPublishing).
		Where(`EXISTS (SELECT 1 FROM renditions AS destination WHERE destination.publication_id = post.id
			AND destination.status IN (?, ?) AND COALESCE(destination.schedule_override, post.scheduled_at) > ?)`,
			models.RenditionStatusScheduled, models.RenditionStatusPublishing, now).
		Where("(SELECT count(*) FROM publication_segments AS segment WHERE segment.publication_id = post.id) > 1").
		Count(ctx)
	if err != nil {
		return fmt.Errorf("counting scheduled threads: %w", err)
	}
	if others >= threads {
		return &LimitError{Message: fmt.Sprintf("The Free plan holds %d scheduled thread. Choose a plan to schedule more.", threads)}
	}
	return nil
}
