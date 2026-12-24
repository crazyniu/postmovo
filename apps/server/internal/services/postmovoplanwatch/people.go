package postmovoplanwatch

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/uptrace/bun"

	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/notifications"
	"github.com/openpost/backend/internal/services/postmovoplans"
	"github.com/openpost/backend/internal/services/workspaceteam"
	"github.com/openpost/backend/internal/wording"
)

// fitEverybody looks at each organization with more than one person or with
// somebody its plan paused.
func (s *Service) fitEverybody(ctx context.Context) error {
	var organizations []string
	if err := s.db.NewSelect().TableExpr("workspace_members AS member").ColumnExpr("workspace.organization_id").
		Join("JOIN workspaces AS workspace ON workspace.id = member.workspace_id").
		Where("workspace.organization_id IS NOT NULL").GroupExpr("workspace.organization_id").
		Having("count(DISTINCT member.user_id) FILTER (WHERE member.status = ?) > 1 OR bool_or(member.plan_paused_at IS NOT NULL)", models.WorkspaceMemberStatusActive).
		OrderExpr("workspace.organization_id").Scan(ctx, &organizations); err != nil {
		return fmt.Errorf("loading organizations with a team: %w", err)
	}
	var failed error
	for _, organizationID := range organizations {
		if err := s.fitPeople(ctx, organizationID); err != nil {
			failed = errors.Join(failed, fmt.Errorf("organization %s: %w", organizationID, err))
		}
	}
	return failed
}

// fitPeople pauses whoever the organization's plan has no seat for, writes to
// them, and brings back those it has a seat for again. Without a plan everybody
// stays: nothing goes out, and one of them may choose the next one. Until plans
// are on sale nobody could buy a seat.
func (s *Service) fitPeople(ctx context.Context, organizationID string) error {
	if s.billing == nil {
		return nil
	}
	standing, err := s.plans.Standing(ctx, organizationID)
	if err != nil || standing.Plan == postmovoplans.None {
		return err
	}
	now := s.now()
	return s.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		paused, err := workspaceteam.FitPeople(ctx, tx, organizationID, standing.Limits.Users, now)
		if err != nil {
			return err
		}
		for _, person := range paused {
			words := wording.In(person.Language)
			if err := s.mails.SendPlanMail(ctx, tx, notifications.PlanMail{
				Key:      "access-paused:" + organizationID + ":" + person.ID + ":" + now.Format(time.RFC3339),
				Language: person.Language, Recipient: person.Email,
				Title: words.Say("postmovo_mail_paused_title", "workspace", shortList(person.Workspaces)),
				Body:  words.Say("postmovo_mail_paused_body"),
			}); err != nil {
				return err
			}
		}
		return nil
	})
}

// titleRoom is how long the names in a mail's title can be together.
const titleRoom = 100

// shortList joins names, cut to what a title has room for.
func shortList(names []string) string {
	list := []rune(strings.Join(names, ", "))
	if len(list) <= titleRoom {
		return string(list)
	}
	return string(list[:titleRoom-1]) + "…"
}
