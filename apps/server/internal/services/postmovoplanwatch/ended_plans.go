package postmovoplanwatch

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/medialifecycle"
	"github.com/openpost/backend/internal/services/notifications"
	"github.com/openpost/backend/internal/services/postmovoplans"
	"github.com/openpost/backend/internal/wording"
)

const (
	// mediaKept is how long media stays after a plan ended. The terms say it.
	mediaKept = 90 * 24 * time.Hour
	// deletionNotice is how long before the deletion the mail goes out, at least.
	deletionNotice = 7 * 24 * time.Hour
)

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
		if now.Before(ended.EndedAt.Add(mediaKept - deletionNotice)) {
			return nil
		}
		return s.announceDeletion(ctx, standing, ended)
	case now.Before(ended.MediaDeleteAt):
		return nil
	}
	return s.deleteMedia(ctx, ended)
}

// announceDeletion writes when the media goes. That day counts from the mail.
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
	deleteAt := ended.EndedAt.Add(mediaKept)
	if soonest := s.now().Add(deletionNotice); deleteAt.Before(soonest) {
		deleteAt = soonest
	}
	key := "media-deletion:" + ended.OrganizationID + ":" + ended.EndedAt.UTC().Format(time.RFC3339)
	if err := s.write(ctx, standing, key, func(words wording.Words, home homeWorkspace) notifications.PlanMail {
		date := words.Date(deleteAt.In(home.zone))
		return notifications.PlanMail{
			Title: words.Say("postmovo_mail_media_title", "date", date),
			Body:  words.Say("postmovo_mail_media_body", "size", storedSize(stored), "date", date),
			Label: words.Say("postmovo_plan_choose"), Href: home.plansHref(),
			SecondLabel: words.Say("postmovo_mail_media_open"), SecondHref: "/media?workspace_id=" + url.QueryEscape(home.id),
		}
	}); err != nil {
		return err
	}
	// Nothing is deleted that nobody was told about.
	if told, err := s.mails.PlanMailAsked(ctx, key); err != nil || !told {
		return err
	}
	_, err := s.db.NewUpdate().Model(&ended).Set("media_delete_at = ?", deleteAt).WherePK().Exec(ctx)
	return err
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
			// Somebody may choose a plan while this runs.
			standing, err := s.plans.Standing(ctx, ended.OrganizationID)
			if err != nil || standing.Plan != postmovoplans.None {
				return err
			}
			if more, err = media.DeleteFilesBefore(ctx, workspaceID, ended.EndedAt); err != nil {
				return fmt.Errorf("deleting media of an ended plan: %w", err)
			}
		}
	}
	return s.mediaIsGone(ctx, ended)
}

func (s *Service) mediaIsGone(ctx context.Context, ended models.EndedPlan) error {
	_, err := s.db.NewUpdate().Model(&ended).Set("media_deleted_at = ?", s.now()).WherePK().Exec(ctx)
	return err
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
