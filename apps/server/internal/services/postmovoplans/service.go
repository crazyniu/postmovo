// Package postmovoplans holds PostMovo's plans, as Buffer's: Free, Essentials
// and Team, priced per channel, with a 14-day Team trial the customer claims
// once. It answers the limit checks upstream already makes (channels, team
// members) and the ones only PostMovo has (X on paid plans, scheduled posts
// per channel, channels locked over the plan's count).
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
)

// Plan is a plan's ID.
type Plan string

const (
	Free       Plan = "free"
	Essentials Plan = "essentials"
	Team       Plan = "team"
)

const (
	// TrialDays is how long the claimed Team trial runs.
	TrialDays = 14
	// FreeChannels is how many channels the Free plan connects.
	FreeChannels = 3
	// FreeScheduledPerChannel is how many posts a Free channel holds scheduled.
	FreeScheduledPerChannel = 10
	// FreeScheduledThreads is how many threads the Free plan holds scheduled.
	FreeScheduledThreads = 1
	// Unlimited marks a limit the plan does not have.
	Unlimited int64 = -1

	platformX = "x"
)

var (
	// ErrTrialUsed means the organization already claimed its trial.
	ErrTrialUsed = errors.New("the free trial was already used")
	// ErrTrialNotNeeded means the organization already pays for a plan.
	ErrTrialNotNeeded = errors.New("this organization already has a paid plan")
	// ErrNoOrganization means the workspace has no organization to hold a plan.
	ErrNoOrganization = errors.New("workspace has no organization")
)

// LimitError is a plan limit the customer reached. Its text is shown to them.
type LimitError struct{ Message string }

func (e *LimitError) Error() string { return e.Message }

// Limits are what a plan allows. A count of Unlimited has no limit.
type Limits struct {
	Channels                 int64
	ScheduledPostsPerChannel int64
	ScheduledThreads         int64
	Users                    int64
	Workspaces               int64
	// Ideas is how many ideas the organization keeps.
	Ideas int64
	// X reports whether the plan connects X channels.
	X bool
	// APIKeys and AppClients are how many of each a person keeps.
	APIKeys    int64
	AppClients int64
}

// Standing is an organization's plan at a moment.
type Standing struct {
	OrganizationID string
	// Plan is the plan in effect: Team during the trial.
	Plan Plan
	// TrialActive reports a running trial; TrialClaimed one that was ever started.
	TrialActive  bool
	TrialClaimed bool
	TrialEndsAt  time.Time
	// PaidChannels is how many channels a paid plan pays for.
	PaidChannels int
	BillingCycle string
	// BillingEmail is where invoices go; empty means the organization owner's.
	BillingEmail string
	Limits       Limits
	// Subscription is the Paddle subscription behind the plan, if there is one.
	Subscription Subscription
}

// Paid reports a plan the customer pays for, which a trial is not.
func (s Standing) Paid() bool { return !s.TrialActive && s.Plan != Free }

// Service reads and changes organization plans.
type Service struct {
	db    *bun.DB
	now   func() time.Time
	usage usageCache
}

// NewService returns the plan service. It also is the entitlement service of
// an instance that sells plans.
func NewService(db *bun.DB) *Service {
	return &Service{db: db, now: func() time.Time { return time.Now().UTC() }}
}

func limitsFor(plan Plan, trial bool, paidChannels int) Limits {
	if trial {
		return Limits{Channels: Unlimited, ScheduledPostsPerChannel: Unlimited, ScheduledThreads: Unlimited, Users: Unlimited, Workspaces: Unlimited, Ideas: Unlimited, X: true, APIKeys: TeamAPIKeys, AppClients: TeamAPIKeys}
	}
	switch plan {
	case Essentials:
		return Limits{Channels: int64(max(paidChannels, 1)), ScheduledPostsPerChannel: Unlimited, ScheduledThreads: Unlimited, Users: 1, Workspaces: 1, Ideas: Unlimited, X: true, APIKeys: EssentialsAPIKeys, AppClients: EssentialsAPIKeys}
	case Team:
		return Limits{Channels: int64(max(paidChannels, 1)), ScheduledPostsPerChannel: Unlimited, ScheduledThreads: Unlimited, Users: Unlimited, Workspaces: Unlimited, Ideas: Unlimited, X: true, APIKeys: TeamAPIKeys, AppClients: TeamAPIKeys}
	default:
		return Limits{Channels: FreeChannels, ScheduledPostsPerChannel: FreeScheduledPerChannel, ScheduledThreads: FreeScheduledThreads, Users: 1, Workspaces: 1, Ideas: FreeIdeas, APIKeys: FreeAPIKeys, AppClients: FreeAPIKeys}
	}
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

func (s *Service) standingWithDB(ctx context.Context, db bun.IDB, organizationID string) (Standing, error) {
	var row models.OrganizationPlan
	err := db.NewSelect().Model(&row).Where("organization_id = ?", organizationID).Scan(ctx)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return Standing{}, fmt.Errorf("loading organization plan: %w", err)
	}
	standing := Standing{OrganizationID: organizationID, Plan: Free, BillingCycle: "monthly"}
	if err == nil {
		standing.Plan = Plan(row.Plan)
		standing.PaidChannels = row.Channels
		standing.BillingCycle = row.BillingCycle
		standing.BillingEmail = row.BillingEmail
		standing.TrialClaimed = !row.TrialStartedAt.IsZero()
		standing.TrialEndsAt = row.TrialEndsAt
		standing.Subscription = Subscription{
			ID: row.PaddleSubscriptionID, CustomerID: row.PaddleCustomerID, Status: row.SubscriptionStatus,
			UpdatedAt: row.SubscriptionUpdatedAt, RenewsAt: row.RenewsAt, EndsAt: row.EndsAt,
		}
		// A paid plan outranks a trial still on the clock.
		if standing.Plan == Free && row.TrialEndsAt.After(s.now()) {
			standing.TrialActive = true
			standing.Plan = Team
		}
	}
	standing.Limits = limitsFor(standing.Plan, standing.TrialActive, standing.PaidChannels)
	return standing, nil
}

// StandingOfWorkspace returns the plan of the workspace's organization.
func (s *Service) StandingOfWorkspace(ctx context.Context, workspaceID string) (Standing, error) {
	organizationID, err := s.OrganizationOfWorkspace(ctx, workspaceID)
	if err != nil {
		return Standing{}, err
	}
	return s.Standing(ctx, organizationID)
}

// ClaimTrial starts the organization's 14-day Team trial. It runs once, and
// only on the Free plan.
func (s *Service) ClaimTrial(ctx context.Context, organizationID string) (Standing, error) {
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

// SetPlan stores the plan the organization pays for and how many channels it
// covers. Free clears the channel count.
func (s *Service) SetPlan(ctx context.Context, organizationID string, plan Plan, channels int, cycle string) (Standing, error) {
	if plan != Free && plan != Essentials && plan != Team {
		return Standing{}, fmt.Errorf("unknown plan %q", plan)
	}
	if cycle != "yearly" {
		cycle = "monthly"
	}
	if plan == Free {
		channels = 0
	} else if channels < 1 {
		channels = 1
	}
	row := models.OrganizationPlan{OrganizationID: organizationID, Plan: string(plan), Channels: channels, BillingCycle: cycle, UpdatedAt: s.now()}
	if _, err := s.db.NewInsert().Model(&row).
		On("CONFLICT (organization_id) DO UPDATE").
		Set("plan = EXCLUDED.plan, channels = EXCLUDED.channels, billing_cycle = EXCLUDED.billing_cycle, updated_at = EXCLUDED.updated_at").
		Exec(ctx); err != nil {
		return Standing{}, fmt.Errorf("saving organization plan: %w", err)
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

// OwnerEmail is the address of the organization's first owner, where invoices
// go until a billing email is set.
func (s *Service) OwnerEmail(ctx context.Context, organizationID string) (string, error) {
	var email string
	err := s.db.NewSelect().TableExpr("organization_members AS member").
		Join("JOIN users AS person ON person.id = member.user_id").
		ColumnExpr("person.email").
		Where("member.organization_id = ? AND member.role = ?", organizationID, models.OrganizationRoleOwner).
		OrderExpr("member.created_at ASC").Limit(1).Scan(ctx, &email)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return "", fmt.Errorf("loading organization owner: %w", err)
	}
	return email, nil
}

// Members counts the people in the organization.
func (s *Service) Members(ctx context.Context, organizationID string) (int, error) {
	count, err := s.db.NewSelect().Model((*models.OrganizationMember)(nil)).Where("organization_id = ?", organizationID).Count(ctx)
	if err != nil {
		return 0, fmt.Errorf("counting organization members: %w", err)
	}
	return int(count), nil
}

// StandingOfUser returns the best plan among the organizations a person
// belongs to. API keys, app clients and API usage belong to the person, so
// they follow that plan. A person in no organization is on Free.
func (s *Service) StandingOfUser(ctx context.Context, userID string) (Standing, error) {
	var organizationIDs []string
	if err := s.db.NewSelect().Model((*models.OrganizationMember)(nil)).Column("organization_id").
		Where("user_id = ?", userID).Order("created_at ASC").Scan(ctx, &organizationIDs); err != nil {
		return Standing{}, fmt.Errorf("loading organizations: %w", err)
	}
	best := Standing{Plan: Free, BillingCycle: "monthly", Limits: limitsFor(Free, false, 0)}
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

func planRank(plan Plan) int {
	switch plan {
	case Team:
		return 2
	case Essentials:
		return 1
	default:
		return 0
	}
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
	ID       string `bun:"id"`
	Platform string `bun:"platform"`
}

func channelsWithDB(ctx context.Context, db bun.IDB, organizationID string) ([]channelRow, error) {
	var rows []channelRow
	err := db.NewSelect().
		TableExpr("social_accounts AS account").
		ColumnExpr("account.id, account.platform").
		Join("JOIN workspaces AS workspace ON workspace.id = account.workspace_id").
		Where("workspace.organization_id = ?", organizationID).
		Where("account.is_active = ?", true).
		OrderExpr("account.created_at ASC, account.id ASC").
		Scan(ctx, &rows)
	if err != nil {
		return nil, fmt.Errorf("loading organization channels: %w", err)
	}
	return rows, nil
}

// Channels returns how many channels the organization has connected and which
// of them the plan locks: X channels on a plan without X, and every channel
// past the plan's count, oldest kept first. A locked channel stays connected
// and keeps its posts, but nothing publishes to it.
func (s *Service) Channels(ctx context.Context, standing Standing) (connected int, locked []string, err error) {
	rows, err := channelsWithDB(ctx, s.db, standing.OrganizationID)
	if err != nil {
		return 0, nil, err
	}
	kept := int64(0)
	locked = []string{}
	for _, row := range rows {
		switch {
		case row.Platform == platformX && !standing.Limits.X:
			locked = append(locked, row.ID)
		case standing.Limits.Channels != Unlimited && kept >= standing.Limits.Channels:
			locked = append(locked, row.ID)
		default:
			kept++
		}
	}
	return len(rows), locked, nil
}

// ChannelLocked reports whether the plan locks the channel.
func (s *Service) ChannelLocked(ctx context.Context, accountID string) (bool, error) {
	var workspaceID string
	err := s.db.NewSelect().Model((*models.SocialAccount)(nil)).Column("workspace_id").Where("id = ?", accountID).Scan(ctx, &workspaceID)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	standing, err := s.StandingOfWorkspace(ctx, workspaceID)
	if errors.Is(err, ErrNoOrganization) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	_, locked, err := s.Channels(ctx, standing)
	if err != nil {
		return false, err
	}
	for _, id := range locked {
		if id == accountID {
			return true, nil
		}
	}
	return false, nil
}

// CheckNetwork rejects connecting a network the plan does not include.
func (s *Service) CheckNetwork(ctx context.Context, workspaceID, platform string) error {
	if platform != platformX {
		return nil
	}
	standing, err := s.StandingOfWorkspace(ctx, workspaceID)
	if errors.Is(err, ErrNoOrganization) {
		return nil
	}
	if err != nil {
		return err
	}
	if !standing.Limits.X {
		return &LimitError{Message: "X is part of the paid plans. Start the free trial or upgrade to connect it."}
	}
	return nil
}

// Check answers upstream's limit checks from the plan: connected channels,
// team members and workspaces. Every other limit is open.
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
	case entitlements.LimitSocialAccounts, entitlements.LimitTeamMembers, entitlements.LimitWorkspaces:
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
	limit, reason := standing.Limits.Users, "Your plan has one user. Upgrade to Team to invite people."
	switch req.Limit {
	case entitlements.LimitWorkspaces:
		limit, reason = standing.Limits.Workspaces, "Your plan has one workspace. Upgrade to Team to add more."
	case entitlements.LimitSocialAccounts:
		limit = standing.Limits.Channels
		reason = fmt.Sprintf("Your plan connects %d channels. Start the free trial or upgrade to connect more.", limit)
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
		return &LimitError{Message: fmt.Sprintf("The Free plan holds %d scheduled posts per channel, and %s is full. Start the free trial or upgrade to schedule more.", perChannel, strings.Join(full, ", "))}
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
		return &LimitError{Message: fmt.Sprintf("The Free plan holds %d scheduled thread. Start the free trial or upgrade to schedule more.", threads)}
	}
	return nil
}
