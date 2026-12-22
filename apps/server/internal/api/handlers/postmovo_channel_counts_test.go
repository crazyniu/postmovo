package handlers

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/entitlements"
)

func TestChannelQueueCountsCountOnlyScheduledPosts(t *testing.T) {
	t.Parallel()
	srv := newWorkspaceTestServer(t, entitlements.NewSelfHostedService())
	seedWorkspaceUserAndMember(t, srv.db, "user-1", "user@example.com", models.WorkspaceRoleAdmin)
	accounts := []models.SocialAccount{
		{ID: "channel-1", WorkspaceID: "ws-1", Platform: "x", AccountID: "x-1", Slug: "x-1", AccessTokenEnc: []byte("token"), IsActive: true},
		{ID: "channel-2", WorkspaceID: "ws-1", Platform: "x", AccountID: "x-2", Slug: "x-2", AccessTokenEnc: []byte("token"), IsActive: true},
	}
	_, err := srv.db.NewInsert().Model(&accounts).Exec(t.Context())
	require.NoError(t, err)
	posts := []models.Publication{
		{ID: "pub-1", WorkspaceID: "ws-1", CreatedByID: "user-1", Title: "One", SourceContent: "One", Status: models.PublicationStatusScheduled},
		{ID: "pub-2", WorkspaceID: "ws-1", CreatedByID: "user-1", Title: "Two", SourceContent: "Two", Status: models.PublicationStatusScheduled},
		{ID: "pub-3", WorkspaceID: "ws-1", CreatedByID: "user-1", Title: "Sent", SourceContent: "Sent", Status: models.PublicationStatusPublished},
	}
	_, err = srv.db.NewInsert().Model(&posts).Exec(t.Context())
	require.NoError(t, err)
	variants := []models.Rendition{
		{ID: "r-1", PublicationID: "pub-1", SocialAccountID: "channel-1", TargetKey: "a", Platform: "x", Profile: "post", Status: models.RenditionStatusScheduled},
		{ID: "r-2", PublicationID: "pub-1", SocialAccountID: "channel-2", TargetKey: "b", Platform: "x", Profile: "post", Status: models.RenditionStatusScheduled},
		{ID: "r-3", PublicationID: "pub-2", SocialAccountID: "channel-1", TargetKey: "a", Platform: "x", Profile: "post", Status: models.RenditionStatusPublishing},
		{ID: "r-4", PublicationID: "pub-3", SocialAccountID: "channel-2", TargetKey: "b", Platform: "x", Profile: "post", Status: models.RenditionStatusPublished},
	}
	_, err = srv.db.NewInsert().Model(&variants).Exec(t.Context())
	require.NoError(t, err)
	NewPostingScheduleHandler(srv.db, testAuthenticator{}).RegisterChannelQueueCounts(srv.api)

	res := srv.getJSON(t, "/api/v1/posting-schedules/channel-queue-counts?workspace_id=ws-1", "web-token").Result()
	defer func() { require.NoError(t, res.Body.Close()) }()
	require.Equal(t, http.StatusOK, res.StatusCode)
	var out struct {
		Items []ChannelQueueCount `json:"items"`
	}
	require.NoError(t, json.NewDecoder(res.Body).Decode(&out))
	require.Equal(t, []ChannelQueueCount{
		{SocialAccountID: "channel-1", Queued: 2},
		{SocialAccountID: "channel-2", Queued: 1},
	}, out.Items)
}
