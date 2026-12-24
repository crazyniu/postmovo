package notifications

import (
	"context"
	"errors"
	"strconv"
	"time"

	"github.com/uptrace/bun"

	"github.com/openpost/backend/internal/models"
)

// PostMovo: in the evening, a person who asked for it hears that tomorrow
// still has free posting slots. The hourly queue sweep looks after it.

const (
	TypeFreeSlots = "free_slots"
	// The evening leaves the hourly sweep room to run late; one event a day.
	eveningFrom, eveningTo = 18, 22
)

// FreeSlotCounter counts a workspace's posting slots that no post has taken.
type FreeSlotCounter func(ctx context.Context, workspaceID string, from, to time.Time) (int, error)

// SetFreeSlotCounter turns the topic's evening check on.
func (s *Service) SetFreeSlotCounter(count FreeSlotCounter) { s.freeSlots = count }

func materializeFreeSlotsOutcome(value semanticOutcome) (createInput, error) {
	input := baseOutcomeInput(value)
	count, _ := value.payload["count"].(string)
	input.Title = count + " free slots tomorrow"
	if count == "1" {
		input.Title = "A free slot tomorrow"
	}
	input.Body = "Tomorrow’s queue has room for another post."
	input.Href = "/calendar"
	input.Actions = []models.NotificationAction{{Label: "Open calendar", Href: input.Href, Kind: "primary"}}
	return input, nil
}

func (s *Service) remindOfFreeSlots(ctx context.Context) error {
	if s.freeSlots == nil {
		return nil
	}
	// Only people who changed their settings can have the topic on.
	var userIDs []string
	if err := s.db.NewSelect().Model((*models.UserNotificationPreference)(nil)).Column("user_id").
		Where("preferences_json::text LIKE ?", "%"+TypeFreeSlots+"%").
		Order("user_id ASC").Scan(ctx, &userIDs); err != nil {
		return err
	}
	// Counted once per workspace, however many of its people ask.
	counts := map[string]int{}
	var failures error
	for _, userID := range userIDs {
		if err := s.remindPersonOfFreeSlots(ctx, userID, counts); err != nil {
			failures = errors.Join(failures, err)
		}
	}
	return failures
}

func (s *Service) remindPersonOfFreeSlots(ctx context.Context, userID string, counts map[string]int) error {
	preferences, err := s.GetPreferences(ctx, userID)
	if err != nil {
		return err
	}
	if wanted := preferences[TypeFreeSlots]; !wanted.InApp && wanted.EmailFrequency == EmailFrequencyOff {
		return nil
	}
	var workspaces []models.Workspace
	if err := s.db.NewSelect().Model(&workspaces).Column("id", "timezone").
		Where("id IN (?)", s.db.NewSelect().Model((*models.WorkspaceMember)(nil)).Column("workspace_id").
			Where("user_id = ? AND status = ?", userID, models.WorkspaceMemberStatusActive)).
		Order("id ASC").Scan(ctx); err != nil {
		return err
	}
	for _, workspace := range workspaces {
		if err := s.remindOfWorkspaceSlots(ctx, userID, workspace, counts); err != nil {
			return err
		}
	}
	return nil
}

// remindOfWorkspaceSlots tells one person in the evening how many of
// tomorrow's slots in one workspace are still free.
func (s *Service) remindOfWorkspaceSlots(ctx context.Context, userID string, workspace models.Workspace, counts map[string]int) error {
	zone, err := time.LoadLocation(normalizedQueueReminderTimezone(workspace.Timezone))
	if err != nil {
		zone = time.UTC
	}
	now := s.now().In(zone)
	if now.Hour() < eveningFrom || now.Hour() >= eveningTo {
		return nil
	}
	allowed, err := authorizeQueueReminderSubscription(ctx, s.db, userID, workspace.ID)
	if err != nil || !allowed {
		return err
	}
	count, known := counts[workspace.ID]
	if !known {
		tomorrow := time.Date(now.Year(), now.Month(), now.Day()+1, 0, 0, 0, 0, zone)
		// A slot at midnight belongs to its day; the range starts after "from".
		count, err = s.freeSlots(ctx, workspace.ID, tomorrow.Add(-time.Second), tomorrow.AddDate(0, 0, 1).Add(-time.Second))
		if err != nil {
			return err
		}
		counts[workspace.ID] = count
	}
	if count == 0 {
		return nil
	}
	outcome, err := newOutcome(semanticOutcome{
		recipientID: userID, workspaceID: workspace.ID, topic: TypeFreeSlots,
		eventID: workspace.ID + ":" + now.Format(time.DateOnly),
		payload: map[string]any{"count": strconv.Itoa(count)},
	})
	if err != nil {
		return err
	}
	return s.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		return s.RecordWithDB(ctx, tx, outcome)
	})
}
