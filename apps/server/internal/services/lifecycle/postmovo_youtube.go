package lifecycle

import (
	"context"
	"encoding/json"

	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/youtubepolicy"
)

// ownFacts are the event details PostMovo itself knows. The others come from
// the network: a video's ID and address, or why it was refused.
var ownFacts = []string{"platform", "delivery_mode", "job_id", "run_at", "retry", "retryable"}

// PostMovo fork: webhooks go to other programs, which get nothing that comes
// from YouTube (see internal/youtubepolicy). They hear that a video went out
// or failed.
func (s *Service) eventForWebhooks(ctx context.Context, event models.PublicationLifecycleEvent) (models.PublicationLifecycleEvent, error) {
	if event.RenditionID == "" {
		return event, nil
	}
	onYouTube, err := s.db.NewSelect().Model((*models.Rendition)(nil)).
		Where("id = ? AND platform = ?", event.RenditionID, youtubepolicy.Platform).Exists(ctx)
	if err != nil || !onYouTube {
		return event, err
	}
	var facts map[string]any
	if err := json.Unmarshal([]byte(event.MetadataJSON), &facts); err != nil {
		return event, err
	}
	kept := map[string]any{}
	for _, name := range ownFacts {
		if value, ok := facts[name]; ok {
			kept[name] = value
		}
	}
	encoded, err := json.Marshal(kept)
	if err != nil {
		return event, err
	}
	event.MetadataJSON = string(encoded)
	if event.Status == StatusFailed {
		event.Message = youtubepolicy.Failure(event.Message)
	}
	return event, nil
}
