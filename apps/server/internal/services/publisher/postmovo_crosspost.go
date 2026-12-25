package publisher

import (
	"context"
	"log"

	"github.com/openpost/backend/internal/platform"
	"github.com/openpost/backend/internal/services/lifecycle"
	"github.com/openpost/backend/internal/services/providerwrite"
)

// crosspostBestEffort passes a published message on to the followers of its
// channel. As with a first comment, a failure is recorded beside the post and
// never fails or repeats the post.
func (s *Service) crosspostBestEffort(ctx context.Context, target *deliveryTarget, externalID string, settings map[string]any) {
	poster, ok := target.provider.(platform.Crossposter)
	if !ok || externalID == "" || !platform.WantsCrosspost(settings) {
		return
	}
	publication, rendition := target.publication, target.rendition
	err := providerwrite.RequireCurrentJobExecution(ctx, s.db, "")
	if err == nil {
		err = poster.Crosspost(ctx, settings, externalID)
	}
	if err == nil {
		return
	}
	log.Printf("[Publisher] sending rendition %s to followers failed: %v", rendition.ID, err)
	s.recordPublicationLifecycleEvent(ctx, publication.WorkspaceID, publication.ID, rendition.ID, lifecycle.EventModerationActionFailed, lifecycle.StatusFailed, "sending to followers failed", map[string]any{
		"platform":     rendition.Platform,
		"provider_key": rendition.Platform,
		"error":        err.Error(),
	})
}
