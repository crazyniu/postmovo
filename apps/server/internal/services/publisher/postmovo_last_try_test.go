package publisher

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/openpost/backend/internal/jobregistry"
	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/platform"
	"github.com/openpost/backend/internal/services/lifecycle"
	"github.com/openpost/backend/internal/services/notifications"
)

// A network that is busy for a minute is nobody's problem: people hear of the
// failure once, when the last try failed too, and read that no other follows.
func TestAFailureIsAnnouncedOnceNoTryFollows(t *testing.T) {
	t.Parallel()
	srv := newPublisherLifecycleTestServer(t, &fakePublisherAdapter{publishErr: &platform.HTTPError{StatusCode: 429}})
	srv.service.SetNotificationService(notifications.NewService(srv.db))
	ctx := t.Context()
	notices := func() int64 {
		t.Helper()
		count, err := srv.db.NewSelect().Model((*models.UserNotification)(nil)).
			Where("user_id = ? AND type = ?", "user-1", notifications.TypePublishFailed).Count(ctx)
		require.NoError(t, err)
		return count
	}
	load := func() (rendition models.Rendition) {
		t.Helper()
		require.NoError(t, srv.db.NewSelect().Model(&rendition).Where("id = ?", "rendition-1").Scan(ctx))
		return rendition
	}

	var payload string
	for try := range 3 {
		var jobCtx context.Context
		jobCtx, payload = srv.authorizedPublicationJob(t)
		var retry *RetryableError
		require.ErrorAs(t, srv.service.HandlePublishPublicationJob(jobCtx, payload), &retry, "try %d", try+1)
		require.Contains(t, load().ErrorMessage, " limits how often this channel can post. PostMovo will try again.")
		require.Zero(t, notices(), "try %d", try+1)
		_, err := srv.db.NewUpdate().Model((*models.Job)(nil)).Set("attempts = attempts + 1").Where("id = ?", srv.jobID).Exec(ctx)
		require.NoError(t, err)
	}
	require.NoError(t, srv.service.MarkTerminalPublishFailure(ctx, srv.db, srv.jobID, jobregistry.TypePublishPublication, payload))

	last := load()
	require.False(t, last.ErrorRetryable)
	require.Contains(t, last.ErrorMessage, " limits how often this channel can post. Several tries failed, so publish the post again later.")
	require.EqualValues(t, 1, notices())

	var anotherFollows []bool
	for _, event := range srv.lifecycleEvents(t) {
		if event.Type != lifecycle.EventFailed {
			continue
		}
		var failure struct {
			Retryable bool `json:"retryable"`
		}
		require.NoError(t, json.Unmarshal([]byte(event.MetadataJSON), &failure))
		anotherFollows = append(anotherFollows, failure.Retryable)
	}
	require.Equal(t, []bool{true, true, false}, anotherFollows, "each try is in the history once")
}
