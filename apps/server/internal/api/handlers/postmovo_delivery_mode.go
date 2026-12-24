package handlers

import (
	"context"

	"github.com/danielgtaylor/huma/v2"
	"github.com/uptrace/bun"

	"github.com/openpost/backend/internal/capabilities"
	"github.com/openpost/backend/internal/models"
)

// PostMovo: a destination the person posts themselves. PostMovo reminds them
// at its time and never sends it.

func requireDeliveryMode(mode string) error {
	switch mode {
	case "", models.DeliveryAutomatic, models.DeliveryReminder:
		return nil
	}
	return huma.Error400BadRequest("delivery_mode must be automatic or reminder")
}

// keepDeliveryModes fills in the stored choice where an update leaves it out,
// as clients that do not know it do. Destination rows are replaced on every
// update, so the choice has to travel with the input.
func keepDeliveryModes(ctx context.Context, db bun.IDB, publicationID string, inputs []RenditionInput, accounts map[string]models.SocialAccount) error {
	var stored []models.Rendition
	if err := db.NewSelect().Model(&stored).
		Column("social_account_id", "target_key", "delivery_mode", "remind_at").
		Where("publication_id = ? AND delivery_mode = ?", publicationID, models.DeliveryReminder).
		Scan(ctx); err != nil {
		return err
	}
	if len(stored) == 0 {
		return nil
	}
	for i := range inputs {
		input := &inputs[i]
		key, err := normalizeRenditionTargetKey(accounts[input.SocialAccountID], input.TargetKey, input.Settings)
		if err != nil {
			return huma.Error400BadRequest(err.Error())
		}
		for _, previous := range stored {
			if previous.SocialAccountID != input.SocialAccountID || previous.TargetKey != key {
				continue
			}
			if input.DeliveryMode == "" {
				input.DeliveryMode = models.DeliveryReminder
			}
			if input.DeliveryMode == models.DeliveryReminder {
				input.RemindAt = previous.RemindAt
			}
		}
	}
	return nil
}

// adviseOnly keeps a network's limits visible without blocking: they are the
// limits of its API, and the person posts in its app.
func adviseOnly(issues []capabilities.ValidationIssue) {
	for i := range issues {
		if issues[i].Severity == "error" {
			issues[i].Severity = "warning"
		}
	}
}
