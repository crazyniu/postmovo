package notifications

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/uptrace/bun"

	"github.com/openpost/backend/internal/capabilities"
	"github.com/openpost/backend/internal/jobregistry"
	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/disabledaccounts"
)

// PostMovo: the reminder of a post the person posts themselves. It is the only
// thing that makes such a post go out, so it cannot be turned off by topic.

const TypePostReminder = "post_reminder"

type postReminderJob struct {
	RenditionID string    `json:"rendition_id"`
	At          time.Time `json:"at"`
}

// RemindToPost tells the post's author that a destination is due.
func (s *Service) RemindToPost(ctx context.Context, db bun.IDB, post *models.Publication, rendition *models.Rendition, at time.Time) error {
	if strings.TrimSpace(post.CreatedByID) == "" {
		return nil
	}
	disabled, err := disabledaccounts.Workspace(ctx, db, post.WorkspaceID)
	if err != nil || disabled {
		return err
	}
	payload := map[string]any{
		"publication_id": post.ID, "account_id": rendition.SocialAccountID, "provider": rendition.Platform,
	}
	words := []rune(strings.Join(strings.Fields(rendition.Body), " "))
	putOptionalFact(payload, "text", string(words[:min(len(words), 120)]))
	outcome, err := newOutcome(semanticOutcome{
		recipientID: post.CreatedByID, workspaceID: post.WorkspaceID, topic: TypePostReminder,
		// Editing the post replaces its destination rows, so they cannot name it.
		eventID: post.ID + ":" + rendition.SocialAccountID + ":" + rendition.TargetKey + ":" + pushClock(at).Format(time.RFC3339),
		payload: payload,
	})
	if err != nil {
		return err
	}
	return s.RecordWithDB(ctx, db, outcome)
}

func materializePostReminderOutcome(value semanticOutcome) (createInput, error) {
	input := baseOutcomeInput(value)
	postID, _ := value.payload["publication_id"].(string)
	provider, _ := value.payload["provider"].(string)
	input.Title = "Your turn on " + capabilities.ProviderDisplayName(provider)
	input.Body, _ = value.payload["text"].(string)
	input.Href = "/publications?publication=" + url.QueryEscape(postID)
	input.Actions = []models.NotificationAction{{Label: "Open post", Href: input.Href, Kind: "primary"}}
	return input, nil
}

// ScheduleReminder asks again at a later time the person chose.
func ScheduleReminder(ctx context.Context, db bun.IDB, renditionID string, at time.Time) error {
	payload, err := json.Marshal(postReminderJob{RenditionID: renditionID, At: pushClock(at)})
	if err != nil {
		return err
	}
	_, _, err = jobregistry.Enqueue(ctx, db, jobregistry.Spec{
		Type: jobregistry.TypePostmovoPostReminder, Payload: string(payload), RunAt: pushClock(at),
	})
	return err
}

func (s *Service) handlePostReminder(ctx context.Context, payload string) error {
	var job postReminderJob
	if err := json.Unmarshal([]byte(payload), &job); err != nil {
		return fmt.Errorf("decode post reminder job: %w", err)
	}
	return s.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		var rendition models.Rendition
		err := tx.NewSelect().Model(&rendition).
			Where("id = ? AND status = ? AND delivery_mode = ?", job.RenditionID, models.RenditionStatusScheduled, models.DeliveryReminder).
			Scan(ctx)
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		var post models.Publication
		if err := tx.NewSelect().Model(&post).Where("id = ?", rendition.PublicationID).Scan(ctx); err != nil {
			return err
		}
		planned := post.ScheduledAt
		if !rendition.ScheduleOverride.IsZero() {
			planned = rendition.ScheduleOverride
		}
		// Another "later", or the post moved: this reminder is out of date.
		if !pushClock(rendition.RemindAt).Equal(job.At) || job.At.Before(planned) {
			return nil
		}
		return s.RemindToPost(ctx, tx, &post, &rendition, job.At)
	})
}
