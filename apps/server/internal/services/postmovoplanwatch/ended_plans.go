package postmovoplanwatch

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/uptrace/bun"

	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/medialifecycle"
	"github.com/openpost/backend/internal/services/notifications"
	"github.com/openpost/backend/internal/services/postmovoplans"
	"github.com/openpost/backend/internal/wording"
)

const (
	// mediaKept is how long media stays after a plan ended. The terms say it.
	mediaKept = 90 * 24 * time.Hour
	// deletionNotice is how long before the deletion the mail is out, at least.
	deletionNotice = 7 * 24 * time.Hour
	// deletionLead is how long before the deletion the mail is written. The time
	// more than the notice is for a delivery that needs another try.
	deletionLead = deletionNotice + 24*time.Hour
)

// errPlanCameBack stops a deletion: the organization has a plan again.
var errPlanCameBack = errors.New("the organization has a plan again")

// followEndedPlans deletes the media of organizations that had a plan once their
// time without one is over. One that fails holds up nobody else.
func (s *Service) followEndedPlans(ctx context.Context) error {
	var organizations []string
	if err := s.db.NewRaw(`
		SELECT organization_id FROM organization_plans
		WHERE plan = ? AND (trial_started_at IS NOT NULL OR paddle_subscription_id <> '' OR store_subscription_id <> '')
		UNION SELECT organization_id FROM ended_plans`, string(postmovoplans.Free)).Scan(ctx, &organizations); err != nil {
		return fmt.Errorf("loading organizations that had a plan: %w", err)
	}
	var failed error
	for _, organizationID := range organizations {
		if err := s.followEndedPlan(ctx, organizationID); err != nil {
			failed = errors.Join(failed, fmt.Errorf("organization %s: %w", organizationID, err))
		}
	}
	return failed
}

// followEndedPlan takes the next step for one organization: the note of the day
// its plan ended, the mail, the deletion. A new plan starts the time anew.
func (s *Service) followEndedPlan(ctx context.Context, organizationID string) error {
	standing, err := s.plans.Standing(ctx, organizationID)
	if err != nil {
		return err
	}
	if standing.Plan != postmovoplans.None {
		_, err := s.db.NewDelete().Model((*models.EndedPlan)(nil)).Where("organization_id = ?", organizationID).Exec(ctx)
		return err
	}
	now := s.now()
	ended := models.EndedPlan{OrganizationID: organizationID, EndedAt: now}
	if _, err := s.db.NewInsert().Model(&ended).On("CONFLICT (organization_id) DO NOTHING").Exec(ctx); err != nil {
		return fmt.Errorf("noting the end of a plan: %w", err)
	}
	if err := s.db.NewSelect().Model(&ended).WherePK().Scan(ctx); err != nil {
		return fmt.Errorf("loading the end of a plan: %w", err)
	}
	switch {
	case !ended.MediaDeletedAt.IsZero():
		return nil
	case ended.MediaDeleteAt.IsZero():
		if now.Before(ended.EndedAt.Add(mediaKept - deletionLead)) {
			return nil
		}
		return s.announceDeletion(ctx, standing, ended)
	}
	waiting, err := s.followNotice(ctx, &ended)
	switch {
	case err != nil || waiting || now.Before(ended.MediaDeleteAt):
		return err
	case ended.NoticeSentAt.IsZero() || ended.MediaDeleteAt.Sub(ended.NoticeSentAt) < deletionNotice:
		// The mail failed or came too late for its day. Another one names a new day.
		return s.announceDeletion(ctx, standing, ended)
	}
	return s.deleteMedia(ctx, ended)
}

// followNotice notes when the mail is out. The time is the one of this look, so
// it may be later than the real one but never earlier.
func (s *Service) followNotice(ctx context.Context, ended *models.EndedPlan) (waiting bool, err error) {
	if !ended.NoticeSentAt.IsZero() {
		return false, nil
	}
	sent, waiting, err := s.mails.PlanMailState(ctx, noticeKey(*ended))
	if err != nil || !sent {
		return waiting, err
	}
	ended.NoticeSentAt = s.now()
	return false, s.update(ctx, *ended, "notice_sent_at = ?", ended.NoticeSentAt)
}

// noticeKey names the mail about one day of deletion after one end of a plan.
func noticeKey(ended models.EndedPlan) string {
	return strings.Join([]string{
		"media-deletion", ended.OrganizationID, ended.EndedAt.UTC().Format(time.RFC3339), ended.MediaDeleteAt.UTC().Format(time.RFC3339),
	}, ":")
}

// update changes the note of this end of a plan, not the one of a later end.
func (s *Service) update(ctx context.Context, ended models.EndedPlan, set string, values ...any) error {
	_, err := s.db.NewUpdate().Model((*models.EndedPlan)(nil)).Set(set, values...).
		Where("organization_id = ? AND ended_at = ?", ended.OrganizationID, ended.EndedAt).Exec(ctx)
	return err
}

// announceDeletion writes when the media goes. That day counts from the mail,
// and followEndedPlan deletes nothing until it was out for a week.
func (s *Service) announceDeletion(ctx context.Context, standing postmovoplans.Standing, ended models.EndedPlan) error {
	var stored int64
	if err := s.db.NewSelect().Model((*models.MediaAttachment)(nil)).ColumnExpr("COALESCE(SUM(size), 0)").
		Where("workspace_id IN (?)", s.db.NewSelect().Model((*models.Workspace)(nil)).Column("id").Where("organization_id = ?", ended.OrganizationID)).
		Where("created_at < ?", ended.EndedAt).Scan(ctx, &stored); err != nil {
		return fmt.Errorf("counting media of an ended plan: %w", err)
	}
	if stored == 0 {
		return s.mediaIsGone(ctx, ended)
	}
	ended.MediaDeleteAt = ended.EndedAt.Add(mediaKept)
	if soonest := s.now().Add(deletionLead); ended.MediaDeleteAt.Before(soonest) {
		ended.MediaDeleteAt = soonest.Truncate(time.Second) // The key of the mail counts seconds.
	}
	if err := s.update(ctx, ended, "media_delete_at = ?, notice_sent_at = NULL", ended.MediaDeleteAt); err != nil {
		return fmt.Errorf("noting when media is deleted: %w", err)
	}
	return s.write(ctx, standing, noticeKey(ended), func(words wording.Words, home homeWorkspace) notifications.PlanMail {
		date := words.Date(ended.MediaDeleteAt.In(home.zone))
		return notifications.PlanMail{
			Title: words.Say("postmovo_mail_media_title", "date", date),
			Body:  words.Say("postmovo_mail_media_body", "size", storedSize(stored), "date", date),
			Label: words.Say("postmovo_plan_choose"), Href: home.plansHref(),
			SecondLabel: words.Say("postmovo_mail_media_open"), SecondHref: "/media?workspace_id=" + url.QueryEscape(home.id),
		}
	})
}

// deleteMedia deletes what the organization stored until its plan ended. What
// came later stays: some storage is free.
func (s *Service) deleteMedia(ctx context.Context, ended models.EndedPlan) error {
	var workspaces []string
	if err := s.db.NewSelect().Model((*models.Workspace)(nil)).Column("id").
		Where("organization_id = ?", ended.OrganizationID).Scan(ctx, &workspaces); err != nil {
		return fmt.Errorf("loading workspaces of an ended plan: %w", err)
	}
	media := medialifecycle.NewService(s.db, nil)
	for _, workspaceID := range workspaces {
		for more := true; more; {
			var err error
			more, err = media.DeleteFilesBefore(ctx, workspaceID, ended.EndedAt, func(ctx context.Context, tx bun.Tx) error {
				return s.stillEnded(ctx, tx, ended)
			})
			if errors.Is(err, errPlanCameBack) {
				return nil
			}
			if err != nil {
				return fmt.Errorf("deleting media of an ended plan: %w", err)
			}
		}
	}
	return s.mediaIsGone(ctx, ended)
}

// stillEnded makes sure that this is still the end of the plan the mail was
// about. Nobody can choose a plan until the transaction ends.
func (s *Service) stillEnded(ctx context.Context, tx bun.Tx, ended models.EndedPlan) error {
	standing, err := s.plans.HoldStanding(ctx, tx, ended.OrganizationID)
	if err != nil {
		return err
	}
	same, err := tx.NewSelect().Model((*models.EndedPlan)(nil)).
		Where("organization_id = ? AND ended_at = ? AND media_delete_at = ? AND notice_sent_at = ?", ended.OrganizationID, ended.EndedAt, ended.MediaDeleteAt, ended.NoticeSentAt).
		Exists(ctx)
	if err != nil {
		return fmt.Errorf("checking the end of a plan: %w", err)
	}
	if standing.Plan != postmovoplans.None || !same {
		return errPlanCameBack
	}
	return nil
}

func (s *Service) mediaIsGone(ctx context.Context, ended models.EndedPlan) error {
	return s.update(ctx, ended, "media_deleted_at = ?", s.now())
}

// storedSize writes an amount of storage as the plans count it.
func storedSize(bytes int64) string {
	const megabyte = 1 << 20
	size, unit := float64(max(bytes, megabyte))/megabyte, " MB"
	if size >= 1024 {
		size, unit = size/1024, " GB"
	}
	return strings.TrimSuffix(strconv.FormatFloat(size, 'f', 1, 64), ".0") + unit
}
