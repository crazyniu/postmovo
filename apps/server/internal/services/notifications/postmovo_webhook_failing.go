package notifications

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"github.com/uptrace/bun"

	"github.com/openpost/backend/internal/models"
)

// PostMovo: a workspace webhook endpoint that keeps failing. Its creator and
// the workspace's administrators hear once per failing streak, in the app and
// by email, so integrations do not silently stop receiving events.

const TypeWebhookFailing = "webhook_failing"

// webhookPaused is the state of a notice about an endpoint PostMovo turned off.
const webhookPaused = "paused"

type WebhookFailingFacts struct {
	RecipientUserID string
	WorkspaceID     string
	WebhookID       string
	URL             string
	// Streak separates failing streaks of one endpoint, such as the time the
	// streak crossed the threshold.
	Streak   string
	Failures int
	// Paused: it failed for so long that PostMovo turned it off.
	Paused bool
}

func NewWebhookFailingOutcome(facts WebhookFailingFacts) (Outcome, error) {
	eventID := facts.WebhookID + ":" + facts.Streak
	payload := map[string]any{"webhook_id": facts.WebhookID, "url": facts.URL, "failures": strconv.Itoa(facts.Failures)}
	if facts.Paused {
		eventID += ":paused"
		payload["state"] = webhookPaused
	}
	return newOutcome(semanticOutcome{
		recipientID: facts.RecipientUserID, workspaceID: facts.WorkspaceID,
		topic: TypeWebhookFailing, eventID: eventID, payload: payload,
	})
}

func materializeWebhookFailingOutcome(value semanticOutcome) (createInput, error) {
	input := baseOutcomeInput(value)
	endpoint, _ := value.payload["url"].(string)
	if parsed, err := url.Parse(endpoint); err == nil && parsed.Host != "" {
		endpoint = parsed.Host
	}
	input.Title = "Webhook keeps failing"
	input.Body = fmt.Sprintf("PostMovo couldn’t deliver events to %s several times in a row. Check the endpoint, then resend the failed deliveries.", endpoint)
	if state, _ := value.payload["state"].(string); state == webhookPaused {
		input.Title = "Webhook paused"
		input.Body = fmt.Sprintf("%s took no event for a day, so PostMovo stopped sending to it. Repair it, then switch it on again.", endpoint)
	}
	input.Href = "/settings?tab=webhooks"
	input.Actions = []models.NotificationAction{{Label: "Review webhook", Href: input.Href, Kind: "primary"}}
	return input, nil
}

// WebhookFailingRecipients is the endpoint's creator plus every active
// administrator of its workspace, deduplicated with the creator first.
func WebhookFailingRecipients(ctx context.Context, db bun.IDB, workspaceID, creatorID string) ([]string, error) {
	recipients := make([]string, 0, 4)
	seen := map[string]struct{}{}
	add := func(userID string) {
		userID = strings.TrimSpace(userID)
		if _, ok := seen[userID]; ok || userID == "" {
			return
		}
		seen[userID] = struct{}{}
		recipients = append(recipients, userID)
	}
	var members []models.WorkspaceMember
	if err := db.NewSelect().Model(&members).Column("user_id", "role").
		Where("workspace_id = ? AND status = ?", workspaceID, models.WorkspaceMemberStatusActive).
		Scan(ctx); err != nil {
		return nil, fmt.Errorf("resolve webhook recipients: %w", err)
	}
	for _, member := range members {
		if member.UserID == creatorID {
			add(member.UserID)
		}
	}
	for _, member := range members {
		if member.Role == models.WorkspaceRoleAdmin {
			add(member.UserID)
		}
	}
	return recipients, nil
}
