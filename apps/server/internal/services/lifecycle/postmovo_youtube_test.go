package lifecycle_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/lifecycle"
	"github.com/openpost/backend/internal/testdb"
)

// The person's own post history keeps what YouTube answered; the workspace's
// webhooks go to other programs and hear only that the video went out.
func TestWebhooksHearThatAVideoWentOutAndNothingFromYouTube(t *testing.T) {
	t.Parallel()
	db := testdb.New(t)
	ctx := t.Context()
	insert := func(model any) {
		t.Helper()
		_, err := db.NewInsert().Model(model).Exec(ctx)
		require.NoError(t, err)
	}
	insert(&models.User{ID: "user", Email: "user@example.test"})
	insert(&models.Workspace{ID: "ws", Name: "Workspace"})
	insert(&models.WorkspaceWebhook{
		ID: "hook", WorkspaceID: "ws", URL: "https://customer.example/hooks", SecretEncrypted: []byte("x"),
		EventTypes: "post.published post.failed", Enabled: true, CreatedByID: "user", CreatedAt: time.Now().UTC(),
	})
	insert(&models.Publication{ID: "post", WorkspaceID: "ws", CreatedByID: "user", Title: "Post", SourceContent: "Post", MetadataJSON: "{}", ReleasePlanJSON: "{}"})
	for _, network := range []string{"youtube", "tiktok"} {
		insert(&models.SocialAccount{ID: network, WorkspaceID: "ws", Slug: network, Platform: network, AccountID: network, AccessTokenEnc: []byte("token"), IsActive: true})
		insert(&models.Rendition{ID: network, PublicationID: "post", SocialAccountID: network, Platform: network, Status: models.RenditionStatusPublished, SettingsJSON: "{}"})
	}
	sent := func(network, status, message string) string {
		t.Helper()
		kind := lifecycle.EventPublished
		if status == lifecycle.StatusFailed {
			kind = lifecycle.EventFailed
		}
		event, err := lifecycle.NewService(db).Record(ctx, lifecycle.EventInput{
			WorkspaceID: "ws", PublicationID: "post", RenditionID: network, Type: kind, Status: status, Message: message,
			Metadata: map[string]any{"platform": network, "external_id": network + "-id", "external_url": "https://video.example/" + network, "retryable": false},
		})
		require.NoError(t, err)
		require.Contains(t, event.MetadataJSON, network+"-id", "PostMovo keeps it for the person")
		var delivery models.WorkspaceWebhookDelivery
		require.NoError(t, db.NewSelect().Model(&delivery).Where("event_id = ?", event.ID).Scan(ctx))
		return delivery.PayloadJSON
	}

	require.Contains(t, sent("tiktok", lifecycle.StatusSucceeded, ""), "https://video.example/tiktok")
	published := sent("youtube", lifecycle.StatusSucceeded, "")
	require.NotContains(t, published, "youtube-id")
	require.NotContains(t, published, "https://video.example/youtube")
	require.NotContains(t, sent("youtube", lifecycle.StatusFailed, "The channel is suspended"), "suspended")
}
