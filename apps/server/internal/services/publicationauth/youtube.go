package publicationauth

import (
	"context"
	"fmt"
	"slices"

	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/youtubepolicy"
	"github.com/uptrace/bun"
)

// ByPerson reports whether the signed-in person confirmed a write. Every
// other origin is a program acting for them.
func (actor Actor) ByPerson() bool { return personOrigin(actor.Origin) }

// personOrigin also accepts legacy: sign-ins from before sessions had IDs.
func personOrigin(origin string) bool {
	return origin == OriginBrowser || origin == OriginLegacy
}

// YouTubeNeedsPerson reports whether one of these destinations is an upload to
// YouTube still ahead. The person posts reminder destinations themselves, so
// those send nothing to YouTube.
func YouTubeNeedsPerson(renditions []models.Rendition) bool {
	return slices.ContainsFunc(renditions, func(rendition models.Rendition) bool {
		return youtubepolicy.IsYouTube(rendition.Platform) && !rendition.ByPerson() &&
			rendition.Status != models.RenditionStatusPublished
	})
}

// requirePersonForYouTube refuses the receipt when a program, not the signed-in
// person, asks for a YouTube upload or reply. Every queued write needs a
// receipt, so no other path reaches YouTube.
func requirePersonForYouTube(ctx context.Context, db bun.IDB, input BatchInput, renditionIDs []string) error {
	if input.Actor.ByPerson() && !youtubepolicy.Outside(ctx) {
		return nil
	}
	return refuseYouTubeWrites(ctx, db, input.Action, renditionIDs)
}

// requirePersonReceipts checks the same before the worker sends anything.
func requirePersonReceipts(ctx context.Context, db bun.IDB, action string, receipts []models.PublicationAuthorization) error {
	byProgram := []string{}
	for _, receipt := range receipts {
		if !personOrigin(receipt.ActorOrigin) {
			byProgram = append(byProgram, receipt.RenditionID)
		}
	}
	return refuseYouTubeWrites(ctx, db, action, byProgram)
}

func refuseYouTubeWrites(ctx context.Context, db bun.IDB, action string, renditionIDs []string) error {
	if len(renditionIDs) == 0 {
		return nil
	}
	var renditions []models.Rendition
	if err := db.NewSelect().Model(&renditions).
		Column("id", "platform", "status", "delivery_mode").
		Where("id IN (?)", bun.List(renditionIDs)).
		Scan(ctx); err != nil {
		return fmt.Errorf("load authorization destinations: %w", err)
	}
	if action == ActionReply {
		// A reply follows a published video.
		if slices.ContainsFunc(renditions, func(rendition models.Rendition) bool {
			return youtubepolicy.IsYouTube(rendition.Platform)
		}) {
			return youtubepolicy.ErrPersonRequired
		}
		return nil
	}
	if YouTubeNeedsPerson(renditions) {
		return youtubepolicy.ErrPersonRequired
	}
	return nil
}
