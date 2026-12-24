package handlers

import (
	"net/http"
	"testing"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humaecho"
	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/require"

	"github.com/openpost/backend/internal/models"
)

func TestPersonPostsOneChannelThemselves(t *testing.T) {
	t.Parallel()
	srv := newMCPTestServer(t)
	seedQueueChannels(t, srv)
	ctx := t.Context()
	postID, revision := queueTestPost(t, srv, "reminder-create", "account-1", "account-2")
	stored := renditionsByAccount(t, srv, postID)

	handler := srv.handler.publicationHandler()
	handler.auth = testAuthenticator{}
	commands := handler.publicationApplication()
	inputs := func(mode string) []RenditionInput {
		return []RenditionInput{
			{SocialAccountID: "account-1", TargetKey: stored["account-1"].TargetKey, Body: "Mine", DeliveryMode: mode},
			{SocialAccountID: "account-2", TargetKey: stored["account-2"].TargetKey},
		}
	}
	updated, err := commands.updateWithResponse(ctx, "user-1", postID, PublicationUpdateBody{ExpectedRevision: revision, Renditions: inputs(models.DeliveryReminder)})
	require.NoError(t, err)
	// A client that does not know the choice must not undo it.
	updated, err = commands.updateWithResponse(ctx, "user-1", postID, PublicationUpdateBody{ExpectedRevision: updated.Revision, Renditions: inputs("")})
	require.NoError(t, err)
	require.Equal(t, models.DeliveryReminder, updated.Renditions[0].DeliveryMode)
	require.Equal(t, models.DeliveryAutomatic, updated.Renditions[1].DeliveryMode)
	mcpRequireToolSuccess(t, srv, "reminder-queue", "add_post_to_queue", map[string]any{"post_id": postID, "expected_revision": updated.Revision})
	require.Len(t, pendingRunAts(t, srv, postID), 2)

	e := echo.New()
	handler.RegisterPostByPersonRoutes(humaecho.NewV4WithGroup(e, e.Group("/api/v1"), huma.DefaultConfig("Test", "1.0.0")))
	path := "/api/v1/publications/" + postID + "/channels/"
	later := jsonRequest(t, e, http.MethodPost, path+"account-1/remind-later", map[string]any{"minutes": 30}, "web-token")
	require.Equal(t, http.StatusOK, later.Code, later.Body.String())
	require.Contains(t, later.Body.String(), `"remind_at"`)
	other := jsonRequest(t, e, http.MethodPost, path+"account-2/posted", map[string]any{}, "web-token")
	require.Equal(t, http.StatusConflict, other.Code, "PostMovo posts that one")
	bad := jsonRequest(t, e, http.MethodPost, path+"account-1/posted", map[string]any{"url": "javascript:alert(1)"}, "web-token")
	require.Equal(t, http.StatusBadRequest, bad.Code)

	posted := jsonRequest(t, e, http.MethodPost, path+"account-1/posted", map[string]any{"url": "https://example.com/p/1"}, "web-token")
	require.Equal(t, http.StatusOK, posted.Code, posted.Body.String())
	after := renditionsByAccount(t, srv, postID)
	require.Equal(t, models.RenditionStatusPublished, after["account-1"].Status)
	require.False(t, after["account-1"].PublishedAt.IsZero())
	require.Equal(t, "https://example.com/p/1", after["account-1"].ExternalURL)
	require.Equal(t, models.RenditionStatusScheduled, after["account-2"].Status)
	require.Len(t, pendingRunAts(t, srv, postID), 1, "only the other channel's job is left")
	var publication models.Publication
	require.NoError(t, srv.db.NewSelect().Model(&publication).Where("id = ?", postID).Scan(ctx))
	require.Equal(t, models.PublicationStatusScheduled, publication.Status)

	again := jsonRequest(t, e, http.MethodPost, path+"account-1/posted", map[string]any{}, "web-token")
	require.Equal(t, http.StatusConflict, again.Code)
}
