package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humaecho"
	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/bun"

	"github.com/openpost/backend/internal/api/middleware"
	"github.com/openpost/backend/internal/jobregistry"
	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/platform"
	"github.com/openpost/backend/internal/services/apitokens"
	"github.com/openpost/backend/internal/services/crypto"
	"github.com/openpost/backend/internal/services/entitlements"
	"github.com/openpost/backend/internal/services/lifecycle"
	"github.com/openpost/backend/internal/testdb"
	"github.com/openpost/backend/internal/youtubepolicy"
)

const (
	youTubeChannelID = "5f2c9a1e-channel"
	youTubePostID    = "youtube-post"
	youTubeVideoID   = "video-at-youtube"
)

// youTubeAuthenticator knows the signed-in person and a program with a key.
type youTubeAuthenticator struct{}

func (youTubeAuthenticator) AuthenticateBearer(_ context.Context, token string) (*middleware.Principal, error) {
	switch token {
	case "web-token":
		return &middleware.Principal{UserID: "user-1", Email: "user@example.com", SessionID: "session-1"}, nil
	case "api-key":
		return &middleware.Principal{UserID: "user-1", Email: "user@example.com", TokenID: "token-1", ClientID: "integration-1", ClientName: "Automation", Scope: apitokens.ScopeCLI}, nil
	}
	return nil, apitokens.ErrInvalidToken
}

// seedYouTubePost stores a channel and a finished Short for it.
func seedYouTubePost(t *testing.T, db *bun.DB, workspaceID string) {
	t.Helper()
	now := time.Now().UTC()
	for _, row := range []any{
		&models.SocialAccount{
			ID: youTubeChannelID, WorkspaceID: workspaceID, Platform: "youtube", AccountID: "UC-at-youtube", Slug: "youtube-wool-studio",
			Alias: "Main channel", AccountUsername: "Wool Studio", AccountAvatarURL: "/avatars/wool-studio.jpg",
			GrantedScopes: "https://www.googleapis.com/auth/youtube.upload", AccessTokenEnc: []byte("token"), IsActive: true, CreatedAt: now,
		},
		&models.MediaAttachment{
			ID: "short", WorkspaceID: workspaceID, FilePath: "short.mp4", FileHash: "short", MimeType: "video/mp4", OriginalFilename: "short.mp4",
			Size: 1024, Width: 1080, Height: 1920, DurationMS: 20_000, AnalysisStatus: "ready", ProcessingStatus: "ready",
		},
		&models.Publication{
			ID: youTubePostID, WorkspaceID: workspaceID, CreatedByID: "user-1", Title: "Winter scarf", ContentProfile: models.ContentProfileShortVideo,
			SourceText: "How it is made", SourceContent: "How it is made", Status: models.PublicationStatusDraft, Revision: 1,
			MetadataJSON: "{}", ReleasePlanJSON: "{}", CreatedAt: now, UpdatedAt: now,
		},
		&models.Rendition{
			ID: "youtube-rendition", PublicationID: youTubePostID, SocialAccountID: youTubeChannelID, Platform: "youtube",
			Profile: models.ContentProfileShortVideo, Title: "Winter scarf", Body: "How it is made",
			SettingsJSON: `{"privacy":"private","category_id":"22"}`, Status: models.RenditionStatusReady,
		},
		&models.RenditionMedia{RenditionID: "youtube-rendition", MediaID: "short"},
	} {
		_, err := db.NewInsert().Model(row).Exec(t.Context())
		require.NoError(t, err)
	}
	ensurePermissiveProviderReadinessFixture(t, db)
}

// requireNothingFromYouTube fails when a program's answer repeats what YouTube said.
func requireNothingFromYouTube(t *testing.T, answer string) {
	t.Helper()
	for _, fromYouTube := range []string{"Wool Studio", "wool-studio", "UC-at-youtube", youTubeVideoID, "quotaExceeded"} {
		require.NotContains(t, answer, fromYouTube)
	}
}

func TestAProgramPreparesAYouTubePostAndThePersonPublishesIt(t *testing.T) {
	t.Parallel()
	db := testdb.New(t)
	seedHandlerWorkspace(t, db)
	seedHandlerUsers(t, db, "user-1")
	_, err := db.NewInsert().Model(&models.WorkspaceMember{WorkspaceID: "workspace-1", UserID: "user-1", Role: models.WorkspaceRoleAdmin}).Exec(t.Context())
	require.NoError(t, err)
	seedYouTubePost(t, db, "workspace-1")
	e := echo.New()
	newReadyPublicationHandler(t, db, youTubeAuthenticator{}).RegisterRoutes(humaecho.NewV4WithGroup(e, e.Group("/api/v1"), huma.DefaultConfig("Test", "1.0.0")))
	path := "/api/v1/publications/" + youTubePostID
	queued := func() int64 {
		count, err := db.NewSelect().Model((*models.Job)(nil)).Where("type = ?", jobTypePublishPublication).Count(t.Context())
		require.NoError(t, err)
		return count
	}

	refused := jsonRequest(t, e, http.MethodPost, path+"/publish-now", map[string]any{"expected_revision": 1}, "api-key")
	require.Equal(t, http.StatusConflict, refused.Code, refused.Body.String())
	require.Contains(t, refused.Body.String(), youtubepolicy.ErrPersonRequired.Error())
	var post models.Publication
	require.NoError(t, db.NewSelect().Model(&post).Where("id = ?", youTubePostID).Scan(t.Context()))
	require.Equal(t, models.PublicationStatusDraft, post.Status)
	require.Zero(t, queued())

	approved := jsonRequest(t, e, http.MethodPost, path+"/publish-now", map[string]any{"expected_revision": 1}, "web-token")
	require.Equal(t, http.StatusOK, approved.Code, approved.Body.String())
	require.EqualValues(t, 1, queued())

	_, err = db.NewUpdate().Model((*models.Rendition)(nil)).Set("status = ?", models.RenditionStatusPublished).
		Set("external_id = ?", youTubeVideoID).Set("external_url = ?", "https://youtu.be/"+youTubeVideoID).
		Where("id = ?", "youtube-rendition").Exec(t.Context())
	require.NoError(t, err)
	mine := jsonRequest(t, e, http.MethodGet, path, nil, "web-token")
	require.Equal(t, http.StatusOK, mine.Code, mine.Body.String())
	require.Contains(t, mine.Body.String(), youTubeVideoID)
	require.Contains(t, mine.Body.String(), "Wool Studio")
	theirs := jsonRequest(t, e, http.MethodGet, path, nil, "api-key")
	require.Equal(t, http.StatusOK, theirs.Code, theirs.Body.String())
	require.Contains(t, theirs.Body.String(), `"status":"published"`)
	requireNothingFromYouTube(t, theirs.Body.String())
}

func TestAIAppsPrepareYouTubeDraftsForThePerson(t *testing.T) {
	t.Parallel()
	srv := newMCPTestServer(t)
	seedYouTubePost(t, srv.db, "ws-1")

	accounts := mustJSON(mcpRequireToolSuccess(t, srv, "accounts", "list_accounts", map[string]any{"workspace_id": "ws-1"}))
	require.Contains(t, accounts, youTubeChannelID)
	requireNothingFromYouTube(t, accounts)
	requireNothingFromYouTube(t, mustJSON(mcpRequireToolSuccess(t, srv, "post", "get_post", map[string]any{"post_id": youTubePostID})))

	for _, dryRun := range []bool{false, true} {
		out := mcpCallToolResult(t, srv, "publish", "publish_post_now", map[string]any{
			"post_id": youTubePostID, "expected_revision": 1, "confirm": true, "dry_run": dryRun,
		})
		result, ok := out["result"].(map[string]any)
		require.True(t, ok, out)
		require.Equal(t, true, result["isError"], result)
		answer := mustJSON(result)
		require.Contains(t, answer, youtubepolicy.ErrPersonRequired.Error())
		require.Contains(t, answer, "https://app.openpost.test/publications/"+youTubePostID, "the AI app can pass on where to approve it")
	}
	require.Empty(t, pendingRunAts(t, srv, youTubePostID))
}

func TestProgramsLearnThatAYouTubeChannelIsConnectedAndNoMore(t *testing.T) {
	t.Parallel()
	srv := newWorkspaceTestServerWithAuthenticator(t, entitlements.NewSelfHostedService(), youTubeAuthenticator{})
	seedWorkspaceUserAndMember(t, srv.db, "user-1", "user@example.com", models.WorkspaceRoleAdmin)
	seedYouTubePost(t, srv.db, "ws-1")
	oauth := NewOAuthHandler(srv.db, crypto.NewTokenEncryptor("0123456789abcdef0123456789abcdef"),
		map[string]platform.Adapter{"youtube": &directOAuthTestAdapter{}}, youTubeAuthenticator{}, false, "https://app.openpost.test")
	oauth.ListAccounts(srv.api)
	oauth.GetAuthURL(srv.api)
	NewConnectLinksHandler(srv.db, youTubeAuthenticator{}, oauth).RegisterRoutes(srv.api)
	channel := func(token string) AccountResponse {
		t.Helper()
		res := jsonRequest(t, srv.echo, http.MethodGet, "/api/v1/accounts?workspace_id=ws-1", nil, token)
		require.Equal(t, http.StatusOK, res.Code, res.Body.String())
		var listed []AccountResponse
		require.NoError(t, json.Unmarshal(res.Body.Bytes(), &listed))
		require.Len(t, listed, 1)
		return listed[0]
	}

	require.Equal(t, "Wool Studio", channel("web-token").AccountUsername)
	theirs := channel("api-key")
	require.Equal(t, youTubeChannelID, theirs.ID)
	require.Equal(t, "youtube", theirs.Platform)
	require.Equal(t, "Main channel", theirs.Alias, "the person's own name for the channel")
	require.Equal(t, "youtube-5f2c9a1e", theirs.Slug)
	requireNothingFromYouTube(t, mustJSON(theirs))

	// Only the person connects a channel.
	for _, refused := range []struct {
		method, path string
		body         any
	}{
		{http.MethodGet, "/api/v1/accounts/youtube/auth-url?workspace_id=ws-1", nil},
		{http.MethodPost, "/api/v1/connect-links", map[string]any{"workspace_id": "ws-1", "return_url": "https://customer.example/done", "platforms": []string{"youtube"}}},
	} {
		res := jsonRequest(t, srv.echo, refused.method, refused.path, refused.body, "api-key")
		require.Equal(t, http.StatusForbidden, res.Code, res.Body.String())
		require.Contains(t, res.Body.String(), youtubepolicy.ErrPersonConnects.Error())
	}
	everyNetwork := jsonRequest(t, srv.echo, http.MethodPost, "/api/v1/connect-links", map[string]any{"workspace_id": "ws-1", "return_url": "https://customer.example/done"}, "api-key")
	require.Equal(t, http.StatusOK, everyNetwork.Code, everyNetwork.Body.String())
	var link models.ConnectLink
	require.NoError(t, srv.db.NewSelect().Model(&link).Scan(t.Context()))
	require.Contains(t, link.Platforms, "tiktok")
	require.NotContains(t, link.Platforms, "youtube")
}

func TestProgramsDoNotReadWhyYouTubeRefusedAVideo(t *testing.T) {
	t.Parallel()
	srv := newJobsTestServerWithAuthenticator(t, youTubeAuthenticator{})
	seedYouTubePost(t, srv.db, "ws-1")
	for post, reason := range map[string]string{youTubePostID: "quotaExceeded", "publication-1": "TikTok is busy"} {
		job, err := jobregistry.NewJob(jobTypePublishPublication, mustJSON(map[string]string{"publication_id": post}), time.Now().UTC())
		require.NoError(t, err)
		job.ScopeID, job.Status, job.LastError = post, "failed", reason
		_, err = srv.db.NewInsert().Model(job).Exec(t.Context())
		require.NoError(t, err)
	}
	mine := jsonRequest(t, srv.echo, http.MethodGet, "/api/v1/jobs?workspace_id=ws-1", nil, "web-token")
	require.Equal(t, http.StatusOK, mine.Code, mine.Body.String())
	require.Contains(t, mine.Body.String(), "quotaExceeded")
	theirs := jsonRequest(t, srv.echo, http.MethodGet, "/api/v1/jobs?workspace_id=ws-1", nil, "api-key")
	require.Equal(t, http.StatusOK, theirs.Code, theirs.Body.String())
	require.Contains(t, theirs.Body.String(), youTubePostID)
	require.Contains(t, theirs.Body.String(), "TikTok is busy")
	requireNothingFromYouTube(t, theirs.Body.String())

	// The post's history says the same.
	event := models.PublicationLifecycleEvent{
		ID: "failed", WorkspaceID: "ws-1", PublicationID: youTubePostID, RenditionID: "youtube-rendition",
		Type: lifecycle.EventFailed, Status: lifecycle.StatusFailed, Message: "quotaExceeded",
		MetadataJSON: `{"platform":"youtube","external_id":"` + youTubeVideoID + `","error_message":"quotaExceeded"}`, CreatedAt: time.Now().UTC(),
	}
	_, err := srv.db.NewInsert().Model(&event).Exec(t.Context())
	require.NoError(t, err)
	post := &models.Publication{ID: youTubePostID, WorkspaceID: "ws-1"}
	items, err := (&PublicationHandler{db: srv.db}).loadLifecycleHistoryItems(youtubepolicy.WithOutside(t.Context()), post, 50, nil)
	require.NoError(t, err)
	require.Len(t, items, 1)
	requireNothingFromYouTube(t, mustJSON(items[0].response))
}

func TestNotificationsKeepYouTubeNamesFromPrograms(t *testing.T) {
	t.Parallel()
	items := func() []models.UserNotification {
		return []models.UserNotification{
			{ID: "1", PayloadJSON: `{"provider":"youtube","author_name":"Wool Studio","post_id":"post-1"}`},
			{ID: "2", PayloadJSON: `{"provider":"tiktok","author_name":"Ann"}`},
		}
	}
	mine, theirs := items(), items()
	hideYouTubeNames(t.Context(), mine)
	require.Equal(t, items(), mine)
	hideYouTubeNames(youtubepolicy.WithOutside(t.Context()), theirs)
	require.JSONEq(t, `{"provider":"youtube","post_id":"post-1"}`, theirs[0].PayloadJSON)
	require.Equal(t, items()[1], theirs[1])
}
