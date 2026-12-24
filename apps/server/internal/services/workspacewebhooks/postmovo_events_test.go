package workspacewebhooks

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/openpost/backend/internal/models"
)

func TestPostPartialFiresOnlyForAFinishedMixedOutcome(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	service, db, server, got := newTestService(t, http.StatusNoContent)
	_, _, err := service.Create(ctx, "ws-1", "user-1", server.URL, []string{"post.partial"})
	require.NoError(t, err)

	post := &models.Publication{ID: "post-1", WorkspaceID: "ws-1"}
	published := models.Rendition{ID: "v-1", SocialAccountID: "a-1", Status: models.RenditionStatusPublished, ExternalURL: "https://example.test/1"}
	failed := models.Rendition{ID: "v-2", SocialAccountID: "a-2", Status: models.RenditionStatusFailed, ErrorMessage: "Token expired"}
	waiting := models.Rendition{ID: "v-3", SocialAccountID: "a-3", Status: models.RenditionStatusScheduled}
	at := time.Now().UTC()

	require.NoError(t, EnqueuePostPartial(ctx, db, post, []models.Rendition{failed, failed}, "job:1", at))
	require.NoError(t, EnqueuePostPartial(ctx, db, post, []models.Rendition{published, failed, waiting}, "job:1", at))
	require.NoError(t, EnqueuePostPartial(ctx, db, post, []models.Rendition{published, failed}, "job:1", at))
	require.NoError(t, EnqueuePostPartial(ctx, db, post, []models.Rendition{published, failed}, "job:1", at)) // same attempt again
	require.NoError(t, EnqueuePostPartial(ctx, db, post, []models.Rendition{published, failed}, "job:2", at))

	require.Len(t, runJobs(t, db, service), 2)
	require.Len(t, *got, 2)
	first := (*got)[0]
	require.Equal(t, "post.partial", first.event)
	require.Contains(t, first.body, `"post_id":"post-1"`)
	require.Contains(t, first.body, `"published":[{"account_id":"a-1","url":"https://example.test/1","variant_id":"v-1"}]`)
	require.Contains(t, first.body, `"failed":[{"account_id":"a-2","message":"Token expired","variant_id":"v-2"}]`)
}

func TestWebhooksNameNothingFromYouTube(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	service, db, server, got := newTestService(t, http.StatusNoContent)
	_, _, err := service.Create(ctx, "ws-1", "user-1", server.URL, []string{"post.partial", "account.connected", "channel.disconnected"})
	require.NoError(t, err)

	channel := models.SocialAccount{ID: "a-1", WorkspaceID: "ws-1", Platform: "youtube", AccountUsername: "Wool Studio"}
	at := time.Now().UTC()
	require.NoError(t, EnqueueAccountConnected(ctx, db, &channel, false, at))
	require.NoError(t, EnqueueChannelDisconnected(ctx, db, channel, DisconnectExpired, "1", at))
	require.NoError(t, EnqueuePostPartial(ctx, db, &models.Publication{ID: "post-1", WorkspaceID: "ws-1"}, []models.Rendition{
		{ID: "v-1", SocialAccountID: "a-1", Platform: "youtube", Status: models.RenditionStatusPublished, ExternalURL: "https://youtu.be/secret"},
		{ID: "v-2", SocialAccountID: "a-2", Platform: "youtube", Status: models.RenditionStatusFailed, ErrorMessage: "quotaExceeded"},
	}, "job:1", at))

	require.Len(t, runJobs(t, db, service), 3)
	require.Len(t, *got, 3)
	for _, delivery := range *got {
		require.Contains(t, delivery.body, `"a-1"`, "the program hears which channel it is about")
		for _, fromYouTube := range []string{"Wool Studio", "youtu.be", "quotaExceeded"} {
			require.NotContains(t, delivery.body, fromYouTube, delivery.event)
		}
	}
}

func TestAccountConnectedReportsReconnection(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	service, db, server, got := newTestService(t, http.StatusNoContent)
	_, _, err := service.Create(ctx, "ws-1", "user-1", server.URL, []string{"account.connected"})
	require.NoError(t, err)

	account := &models.SocialAccount{ID: "a-1", WorkspaceID: "ws-1", Platform: "threads", AccountUsername: "maker"}
	at := time.Now().UTC()
	require.NoError(t, EnqueueAccountConnected(ctx, db, account, false, at))
	require.NoError(t, EnqueueAccountConnected(ctx, db, account, true, at.Add(time.Hour)))
	require.NoError(t, EnqueueAccountConnected(ctx, db, &models.SocialAccount{ID: "a-2", WorkspaceID: "ws-2", Platform: "x"}, false, at))

	require.Len(t, runJobs(t, db, service), 2)
	require.Len(t, *got, 2)
	require.Equal(t, "account.connected", (*got)[0].event)
	require.Contains(t, (*got)[0].body, `"account_id":"a-1"`)
	require.Contains(t, (*got)[0].body, `"platform":"threads"`)
	require.Contains(t, (*got)[0].body, `"reconnected":false`)
	require.Contains(t, (*got)[1].body, `"reconnected":true`)
}

func TestCommentReceivedFiresOncePerComment(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	service, db, server, got := newTestService(t, http.StatusNoContent)
	_, _, err := service.Create(ctx, "ws-1", "user-1", server.URL, []string{"comment.received"})
	require.NoError(t, err)

	comment := models.EngagementItem{
		ID: "c-1", WorkspaceID: "ws-1", RenditionID: "v-1", SocialAccountID: "a-1", Platform: "instagram",
		RemoteID: "ig-1", AuthorName: "Ann", AuthorHandle: "@ann", Body: "Love it",
	}
	at := time.Now().UTC()
	require.NoError(t, EnqueueCommentReceived(ctx, db, "post-1", comment, at))
	require.NoError(t, EnqueueCommentReceived(ctx, db, "post-1", comment, at))
	ours := comment
	ours.ID, ours.IsOurs = "c-2", true
	require.NoError(t, EnqueueCommentReceived(ctx, db, "post-1", ours, at))
	onYouTube := comment
	onYouTube.ID, onYouTube.Platform = "c-3", "youtube"
	require.NoError(t, EnqueueCommentReceived(ctx, db, "post-1", onYouTube, at))

	require.Len(t, runJobs(t, db, service), 1)
	require.Len(t, *got, 1)
	require.Equal(t, "comment.received", (*got)[0].event)
	require.Contains(t, (*got)[0].body, `"post_id":"post-1"`)
	require.Contains(t, (*got)[0].body, `"comment_id":"c-1"`)
	require.Contains(t, (*got)[0].body, `"text":"Love it"`)
}

func TestAFailedTryIsNoEventWhileAnotherFollows(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	service, db, server, got := newTestService(t, http.StatusNoContent)
	_, _, err := service.Create(ctx, "ws-1", "user-1", server.URL, []string{"post.failed"})
	require.NoError(t, err)

	for _, try := range []struct{ id, metadata string }{{"try-1", `{"retryable":true}`}, {"try-3", `{"retryable":false}`}} {
		require.NoError(t, EnqueueEvent(ctx, db, models.PublicationLifecycleEvent{
			ID: try.id, WorkspaceID: "ws-1", PublicationID: "post-1", RenditionID: "v-1",
			Type: "failed", Status: "failed", Message: "The network is busy.", MetadataJSON: try.metadata,
		}))
	}

	require.Len(t, runJobs(t, db, service), 1)
	require.Len(t, *got, 1)
	require.Contains(t, (*got)[0].body, `"id":"try-3"`)
	require.Contains(t, (*got)[0].body, `"message":"The network is busy."`)
}
