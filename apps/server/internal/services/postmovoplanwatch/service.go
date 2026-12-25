// Package postmovoplanwatch does what follows from an organization's plan: it
// writes the day before a free trial costs money, pauses people a smaller plan
// has no seat for, lets planned posts go on that waited for a plan, says how many
// still wait, and deletes media 90 days after a plan ended.
package postmovoplanwatch

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"slices"
	"strconv"
	"time"

	"github.com/uptrace/bun"

	"github.com/openpost/backend/internal/jobregistry"
	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/notifications"
	"github.com/openpost/backend/internal/services/postmovobilling"
	"github.com/openpost/backend/internal/services/postmovoplans"
	"github.com/openpost/backend/internal/wording"
)

// chargeNotice is how long before the first charge the mail goes out. Paddle
// sends one of its own a week before.
const chargeNotice = 24 * time.Hour

// Resume lets the planned posts of a channel go on.
type Resume func(ctx context.Context, accountID string) error

// Service watches the plans. A nil one has none to watch.
type Service struct {
	db      *bun.DB
	plans   *postmovoplans.Service
	billing *postmovobilling.Service
	mails   *notifications.Service
	resume  Resume
	now     func() time.Time
}

// New returns the service, or nothing on an instance without plans. billing is
// nil until plans are on sale.
func New(db *bun.DB, plans *postmovoplans.Service, billing *postmovobilling.Service, mails *notifications.Service, resume Resume) *Service {
	if plans == nil {
		return nil
	}
	return &Service{db: db, plans: plans, billing: billing, mails: mails, resume: resume, now: func() time.Time { return time.Now().UTC() }}
}

// Schedule makes sure that the hourly look at all plans is planned.
func Schedule(ctx context.Context, db *bun.DB) error {
	_, _, err := jobregistry.Enqueue(ctx, db, jobregistry.Spec{
		Type: jobregistry.TypePostmovoPlanSweep, Payload: "{}",
		Identity: jobregistry.Identity{ScopeID: "global", DedupeKey: "plan-sweep"}, Coalesce: true,
	})
	return err
}

// HandleJob looks at every plan, or at the one that just changed.
func (s *Service) HandleJob(ctx context.Context, jobType, payload string) error {
	switch {
	case s == nil:
		return nil
	case jobType == jobregistry.TypePostmovoPlanSweep:
		return errors.Join(s.announceCharges(ctx), s.fitEverybody(ctx), s.resumePaid(ctx, ""), s.followFreeTrials(ctx), s.followEndedPlans(ctx))
	}
	var change postmovoplans.Change
	if err := json.Unmarshal([]byte(payload), &change); err != nil {
		return fmt.Errorf("decode plan change: %w", err)
	}
	if change.ChannelsOnly {
		return s.resumePaid(ctx, change.OrganizationID)
	}
	return errors.Join(s.fitPeople(ctx, change.OrganizationID), s.resumePaid(ctx, change.OrganizationID),
		s.tellWhatWaits(ctx, change.OrganizationID), s.followEndedPlan(ctx, change.OrganizationID))
}

// announceCharges writes to everybody whose free trial ends within a day and
// then costs money. One that cannot be written holds up nobody else.
func (s *Service) announceCharges(ctx context.Context) error {
	if s.billing == nil {
		return nil
	}
	now := s.now()
	var trials []models.OrganizationPlan
	if err := s.db.NewSelect().Model(&trials).
		Where("paddle_subscription_id <> '' AND subscription_status = ? AND ends_at IS NULL", postmovoplans.StatusTrialing).
		Where("renews_at > ? AND renews_at <= ?", now, now.Add(chargeNotice)).
		Order("renews_at ASC").Scan(ctx); err != nil {
		return fmt.Errorf("loading free trials about to end: %w", err)
	}
	var failed error
	for _, trial := range trials {
		if err := s.announceCharge(ctx, trial); err != nil {
			failed = errors.Join(failed, fmt.Errorf("organization %s: %w", trial.OrganizationID, err))
		}
	}
	return failed
}

func (s *Service) announceCharge(ctx context.Context, trial models.OrganizationPlan) error {
	key := "trial-ends:" + trial.PaddleSubscriptionID + ":" + trial.RenewsAt.UTC().Format(time.DateOnly)
	if asked, err := s.mails.PlanMailAsked(ctx, key); err != nil || asked {
		return err
	}
	charge, err := s.billing.FirstCharge(ctx, trial.OrganizationID)
	if err != nil || charge == nil {
		return err
	}
	if !charge.At.Equal(trial.RenewsAt) {
		// Paddle moved it. The new date is stored now, and its own day comes.
		return nil
	}
	standing, err := s.plans.Standing(ctx, trial.OrganizationID)
	if err != nil {
		return err
	}
	return s.write(ctx, standing, key, func(words wording.Words, home homeWorkspace) notifications.PlanMail {
		plan, price := standing.Plan.Name(), money(charge.Total, charge.Currency)
		cost := words.Say("postmovo_mail_trial_month", "plan", plan, "amount", price)
		if standing.BillingCycle == "yearly" {
			cost = words.Say("postmovo_mail_trial_year", "plan", plan, "amount", price)
		}
		return notifications.PlanMail{
			Title: words.Say("postmovo_mail_trial_title", "date", words.Date(charge.At.In(home.zone))), Body: cost,
			Label: words.Say("postmovo_mail_trial_open"), Href: home.plansHref(),
			SecondLabel: words.Say("postmovo_mail_trial_cancel"), SecondHref: home.plansHref() + "&cancel=1",
		}
	})
}

// followFreeTrials does it for trials without a card, which end by themselves.
// A trial of the last day may come up again; its mail goes out once.
func (s *Service) followFreeTrials(ctx context.Context) error {
	var ended []string
	now := s.now()
	if err := s.db.NewSelect().Model((*models.OrganizationPlan)(nil)).Column("organization_id").
		Where("plan = ? AND trial_ends_at > ? AND trial_ends_at <= ?", string(postmovoplans.Free), now.Add(-24*time.Hour), now).
		Order("trial_ends_at ASC").Scan(ctx, &ended); err != nil {
		return fmt.Errorf("loading free trials that ended: %w", err)
	}
	var failed error
	for _, organizationID := range ended {
		failed = errors.Join(failed, s.tellWhatWaits(ctx, organizationID))
	}
	return failed
}

// tellWhatWaits writes to whoever pays when planned posts wait, because the
// subscription is over or because a smaller plan locks their channels.
func (s *Service) tellWhatWaits(ctx context.Context, organizationID string) error {
	standing, err := s.plans.Standing(ctx, organizationID)
	if err != nil {
		return err
	}
	subscription := standing.Subscription
	ended := subscription.ID != "" && !subscription.Live()
	if standing.Plan == postmovoplans.None && !ended {
		return nil
	}
	channels, err := s.plans.Unpaid(ctx, standing)
	if err != nil || len(channels) == 0 {
		return err
	}
	var waiting int
	if err := s.db.NewSelect().Model((*models.Rendition)(nil)).ColumnExpr("count(DISTINCT publication_id)").
		Where("social_account_id IN (?) AND status = ? AND delivery_mode <> ?", bun.List(channels), models.RenditionStatusScheduled, models.DeliveryReminder).
		Scan(ctx, &waiting); err != nil {
		return fmt.Errorf("counting posts that wait for a plan: %w", err)
	}
	if waiting == 0 {
		return nil
	}
	posts := strconv.Itoa(waiting)
	if ended {
		return s.write(ctx, standing, "plan-ended:"+string(subscription.Store)+":"+subscription.ID, func(words wording.Words, home homeWorkspace) notifications.PlanMail {
			return notifications.PlanMail{
				Title: words.Say("postmovo_mail_ended_title"), Body: words.Say("postmovo_mail_ended_body", "count", posts),
				Label: words.Say("postmovo_plan_choose"), Href: home.plansHref(),
			}
		})
	}
	// Once for a plan and the time that is paid for.
	key := "channels-locked:" + organizationID + ":" + string(standing.Plan) + ":" + subscription.RenewsAt.UTC().Format(time.DateOnly)
	return s.write(ctx, standing, key, func(words wording.Words, home homeWorkspace) notifications.PlanMail {
		return notifications.PlanMail{
			Title: words.Say("postmovo_mail_locked_title"),
			Body:  words.Say("postmovo_mail_locked_body", "channels", strconv.FormatInt(standing.Limits.Channels, 10), "count", posts),
			Label: words.Say("postmovo_composer_channels_choose"), Href: home.plansHref() + "&channels=1",
		}
	})
}

// write sends a mail to the organization's billing address in its owner's
// language.
func (s *Service) write(ctx context.Context, standing postmovoplans.Standing, key string, text func(wording.Words, homeWorkspace) notifications.PlanMail) error {
	contact, err := s.plans.Contact(ctx, standing.OrganizationID, standing.BillingEmail)
	if err != nil {
		return err
	}
	home, err := s.home(ctx, standing.OrganizationID)
	if err != nil {
		return err
	}
	mail := text(wording.In(contact.Language), home)
	mail.Key, mail.Language, mail.Recipient = key, contact.Language, contact.Email
	return s.mails.SendPlanMail(ctx, s.db, mail)
}

// homeWorkspace is the organization's first workspace. The mails use its time
// zone and link to it: whoever reads them may stand in another organization's.
type homeWorkspace struct {
	id   string
	zone *time.Location
}

func (h homeWorkspace) plansHref() string {
	return "/settings?tab=plans&workspace_id=" + url.QueryEscape(h.id)
}

func (s *Service) home(ctx context.Context, organizationID string) (homeWorkspace, error) {
	var workspace models.Workspace
	err := s.db.NewSelect().Model(&workspace).Column("id", "timezone").
		Where("organization_id = ?", organizationID).Order("created_at ASC").Limit(1).Scan(ctx)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return homeWorkspace{}, fmt.Errorf("loading organization's first workspace: %w", err)
	}
	zone, err := time.LoadLocation(workspace.Timezone)
	if err != nil {
		zone = time.UTC
	}
	return homeWorkspace{id: workspace.ID, zone: zone}, nil
}

// resumePaid lets the posts of channels go on whose queue PostMovo paused for
// want of a plan and that one covers again: of one organization, or of all.
func (s *Service) resumePaid(ctx context.Context, organizationID string) error {
	var channels []string
	query := s.db.NewSelect().Model((*models.ChannelQueuePause)(nil)).Column("social_account_id").
		Where("paused_by_id = ''").Order("paused_at ASC")
	if organizationID != "" {
		query = query.Where("workspace_id IN (?)",
			s.db.NewSelect().Model((*models.Workspace)(nil)).Column("id").Where("organization_id = ?", organizationID))
	}
	if err := query.Scan(ctx, &channels); err != nil {
		return fmt.Errorf("loading queues that wait for a plan: %w", err)
	}
	var failed error
	for _, channel := range channels {
		paid, err := s.plans.ChannelPaid(ctx, channel)
		if err == nil && paid {
			err = s.resume(ctx, channel)
		}
		failed = errors.Join(failed, err)
	}
	return failed
}

// wholeCurrencies have no smaller unit.
var wholeCurrencies = []string{"JPY", "KRW", "CLP", "VND"}

// money writes an amount that is given in the currency's smallest unit.
func money(total int64, currency string) string {
	number := strconv.FormatInt(total, 10)
	if !slices.Contains(wholeCurrencies, currency) {
		number = fmt.Sprintf("%d.%02d", total/100, total%100)
	}
	if currency == "USD" {
		return "$" + number
	}
	return number + " " + currency
}
