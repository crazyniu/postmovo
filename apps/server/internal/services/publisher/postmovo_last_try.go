package publisher

import (
	"context"
	"time"

	"github.com/uptrace/bun"

	"github.com/openpost/backend/internal/deliveryfailure"
	"github.com/openpost/backend/internal/jobregistry"
	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/lifecycle"
	"github.com/openpost/backend/internal/services/providerwrite"
	"github.com/openpost/backend/internal/services/workspacewebhooks"
)

// lastTry reports whether the worker gives up on this job when it fails now.
func lastTry(ctx context.Context) (providerwrite.JobExecution, bool) {
	execution, running := providerwrite.JobExecutionFromContext(ctx)
	definition, known := jobregistry.Lookup(jobregistry.TypePublishPublication)
	return execution, running && known && execution.Attempt+1 >= definition.DefaultMaxAttempts
}

// lastTryKey keeps the failure that ends a job's tries to one event.
func lastTryKey(jobID, renditionID string) string {
	return "publish-failed:" + jobID + ":" + renditionID
}

// announceResult tells people and webhooks how a post ended. A failed channel
// that PostMovo tries again by itself has not ended: the try that settles it
// announces the post, so nobody hears of a failure the next try mends.
func (s *Service) announceResult(ctx context.Context, db bun.IDB, publication *models.Publication, status string, renditions []models.Rendition, at time.Time) error {
	for _, rendition := range renditions {
		if rendition.Status == models.RenditionStatusFailed && rendition.ErrorRetryable {
			return nil
		}
	}
	if err := s.createPublicationResultNotifications(ctx, db, publication, status, renditions); err != nil {
		return err
	}
	if status != models.PublicationStatusFailed {
		return nil
	}
	return workspacewebhooks.EnqueuePostPartial(ctx, db, publication, renditions, publicationNotificationCohort(ctx, publication), at)
}

// reportLastTry records and announces the failures no other try follows, also
// when the job ended without its publisher, such as at its deadline.
func (s *Service) reportLastTry(ctx context.Context, db bun.IDB, jobID string, ended []models.Rendition) error {
	if len(ended) == 0 {
		return nil
	}
	publication := new(models.Publication)
	if err := db.NewSelect().Model(publication).Where("id = ?", ended[0].PublicationID).Scan(ctx); err != nil {
		return err
	}
	now := time.Now().UTC()
	for _, rendition := range ended {
		if _, err := lifecycle.NewService(db).Record(ctx, lifecycle.EventInput{
			WorkspaceID: publication.WorkspaceID, PublicationID: publication.ID, RenditionID: rendition.ID,
			Type: lifecycle.EventFailed, Status: lifecycle.StatusFailed, Message: deliveryfailure.AfterLastTry(rendition.ErrorMessage),
			Metadata: map[string]any{
				"platform": rendition.Platform, "error_kind": rendition.ErrorKind, "error_code": rendition.ErrorCode,
				"http_status": rendition.ErrorHTTPStatus, "retryable": false, "retry": true,
			},
			IdempotencyKey: lastTryKey(jobID, rendition.ID), CreatedAt: now,
		}); err != nil {
			return err
		}
	}
	var renditions []models.Rendition
	if err := db.NewSelect().Model(&renditions).Where("publication_id = ?", publication.ID).Scan(ctx); err != nil {
		return err
	}
	// The job's name keeps this notice apart from one about an earlier failure.
	ctx = providerwrite.WithJobExecution(ctx, jobID, 0, time.Time{})
	return s.announceResult(ctx, db, publication, StatusFor(renditions), renditions, now)
}
