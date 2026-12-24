package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humaecho"
	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/require"

	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/platform"
	"github.com/openpost/backend/internal/services/apitokens"
	servicecrypto "github.com/openpost/backend/internal/services/crypto"
	"github.com/openpost/backend/internal/services/notifications"
	"github.com/openpost/backend/internal/youtubepolicy"
)

const (
	personToken  = "person-token"
	programToken = "program-token"
)

// The person's own sign-in, and an API key an automation uses for them.
func personAndProgram() publicationAuthorizationAuthenticator {
	return publicationAuthorizationAuthenticator{
		personToken:  {UserID: "user-1", SessionID: "session-1"},
		programToken: {UserID: "user-1", TokenID: "token-1", ClientID: "automation", ClientName: "Automation", Scope: apitokens.ScopeCLI},
	}
}

// youTubeApproval is a post with a video for X and YouTube in two days, not
// scheduled yet, and the API that both use.
type youTubeApproval struct {
	*testing.T
	srv    *mcpTestServer
	api    *echo.Echo
	postID string
	at     time.Time
}

func newYouTubeApproval(t *testing.T) *youTubeApproval {
	t.Helper()
	srv := newMCPTestServer(t)
	for _, row := range []any{
		&models.SocialAccount{
			ID: "account-yt", WorkspaceID: "ws-1", Platform: youtubepolicy.Platform, AccountID: "UC-1", AccountUsername: "launch",
			Slug: "youtube-launch", AccessTokenEnc: []byte("token"), GrantedScopes: "https://www.googleapis.com/auth/youtube.upload", IsActive: true,
		},
		&models.MediaAttachment{
			ID: "video", WorkspaceID: "ws-1", FilePath: "video.mp4", FileHash: "video", MimeType: "video/mp4", Size: 1024,
			Width: 1920, Height: 1080, DurationMS: 60_000, AnalysisStatus: "ready", ProcessingStatus: "ready",
		},
	} {
		_, err := srv.db.NewInsert().Model(row).Exec(t.Context())
		require.NoError(t, err)
	}
	ensurePermissiveProviderReadinessFixture(t, srv.db)
	srv.handler.SetProviderReadiness(permissiveProviderReadiness(t))
	srv.handler.SetNotificationService(notifications.NewService(srv.db))
	handler := srv.handler.publicationHandler()
	handler.auth = personAndProgram()
	server := echo.New()
	api := humaecho.NewV4WithGroup(server, server.Group("/api/v1"), huma.DefaultConfig("Test", "1.0.0"))
	handler.RegisterRoutes(api)
	handler.RegisterYouTubeApprovalRoutes(api)
	at := time.Now().UTC().Add(48 * time.Hour).Truncate(time.Second)
	post, err := handler.publicationApplication().Create(t.Context(), "user-1", CreatePublicationBody{
		WorkspaceID: "ws-1", Title: "Launch", SourceText: "The launch video", ScheduledAt: &at,
		Media: []PublicationMediaInput{{MediaID: "video"}},
		Renditions: []RenditionInput{
			{SocialAccountID: "account-1"},
			{SocialAccountID: "account-yt", Settings: map[string]any{"privacy": "private", "category_id": "22"}},
		},
	})
	require.NoError(t, err)
	return &youTubeApproval{T: t, srv: srv, api: server, postID: post.ID, at: at}
}

func (test *youTubeApproval) request(token, method, action string, body map[string]any) *httptest.ResponseRecorder {
	test.Helper()
	return jsonRequest(test.T, test.api, method, "/api/v1/publications/"+test.postID+action, body, token)
}

func (test *youTubeApproval) post() PublicationResponse {
	test.Helper()
	response := test.request(personToken, http.MethodGet, "", nil)
	require.Equal(test, http.StatusOK, response.Code, response.Body.String())
	var post PublicationResponse
	require.NoError(test, json.Unmarshal(response.Body.Bytes(), &post))
	return post
}

// do changes the post in its current version.
func (test *youTubeApproval) do(token, method, action string, body map[string]any) *httptest.ResponseRecorder {
	test.Helper()
	sent := map[string]any{"expected_revision": test.post().Revision}
	for key, value := range body {
		sent[key] = value
	}
	response := test.request(token, method, action, sent)
	require.Equal(test, http.StatusOK, response.Code, response.Body.String())
	return response
}

// waits reports whether YouTube waits for a person. The other networks never do.
func (test *youTubeApproval) waits() bool {
	test.Helper()
	waiting := false
	for _, rendition := range test.post().Renditions {
		if rendition.SocialAccountID == "account-yt" {
			waiting = rendition.AwaitingApproval
			continue
		}
		require.False(test, rendition.AwaitingApproval, rendition.Platform)
	}
	return waiting
}

func (test *youTubeApproval) notices() []models.UserNotification {
	test.Helper()
	var notes []models.UserNotification
	require.NoError(test, test.srv.db.NewSelect().Model(&notes).Order("created_at ASC").Scan(test.Context()))
	return notes
}

const approveVideo = "/channels/account-yt/approve"

func TestAProgramsYouTubeVideoGoesOutOnceAPersonApprovedIt(t *testing.T) {
	t.Parallel()
	test := newYouTubeApproval(t)

	var planned struct {
		Renditions []RenditionActionOutcome `json:"renditions"`
	}
	response := test.do(programToken, http.MethodPost, "/schedule", nil)
	require.NoError(t, json.Unmarshal(response.Body.Bytes(), &planned))
	require.Len(t, planned.Renditions, 2)
	for _, outcome := range planned.Renditions {
		require.Equal(t, models.RenditionStatusScheduled, outcome.Status, "a program plans every network the same way")
		require.Equal(t, outcome.SocialAccountID == "account-yt", outcome.AwaitingApproval)
	}
	require.True(t, test.waits())
	notes := test.notices()
	require.Len(t, notes, 1)
	require.Equal(t, notifications.VideoPath("ws-1", test.postID), notes[0].Href)
	jobs := pendingRunAts(t, test.srv, test.postID)

	revision := test.post().Revision
	refused := test.request(programToken, http.MethodPost, approveVideo, map[string]any{"expected_revision": revision})
	require.Equal(t, http.StatusForbidden, refused.Code, refused.Body.String())
	require.Contains(t, refused.Body.String(), youtubepolicy.ErrPersonApproves.Error())
	stale := test.request(personToken, http.MethodPost, approveVideo, map[string]any{"expected_revision": revision + 1})
	require.Equal(t, http.StatusConflict, stale.Code, "the approval covers what the person looked at")
	require.True(t, test.waits())

	test.do(personToken, http.MethodPost, approveVideo, nil)
	require.False(t, test.waits())
	require.Equal(t, jobs, pendingRunAts(t, test.srv, test.postID), "it goes out at the time it had")
	require.Equal(t, revision, test.post().Revision)

	// The program changes the post: a new time is fine, a new text is not.
	test.do(programToken, http.MethodPut, "", map[string]any{"scheduled_at": test.at.Add(time.Hour)})
	require.False(t, test.waits(), "a new time needs no new approval")
	test.do(programToken, http.MethodPut, "", map[string]any{"title": "Another title", "source_text": "Another text"})
	require.True(t, test.waits(), "a new version needs a new approval")
	require.Len(t, test.notices(), 2)
}

func TestWhatAPersonDoesThemselvesNeedsNoSecondApproval(t *testing.T) {
	t.Parallel()
	test := newYouTubeApproval(t)
	test.do(programToken, http.MethodPost, "/schedule", nil)

	// Moving or changing a video that waits does not say that it may go out.
	test.do(personToken, http.MethodPut, "", map[string]any{"scheduled_at": test.at.Add(time.Hour)})
	require.True(t, test.waits())
	test.do(personToken, http.MethodPost, "/schedule", nil)
	require.False(t, test.waits(), "the person schedules it themselves")
	test.do(personToken, http.MethodPut, "", map[string]any{"title": "My title", "source_text": "My text"})
	require.False(t, test.waits(), "their own change stays approved")

	// Taking the post out of the queue takes the approval back.
	test.do(personToken, http.MethodPost, "/cancel", nil)
	test.do(programToken, http.MethodPut, "", map[string]any{"scheduled_at": test.at})
	test.do(programToken, http.MethodPost, "/schedule", nil)
	require.True(t, test.waits())
}

func TestApprovingAVideoWhoseTimeHasPassedSendsItNow(t *testing.T) {
	t.Parallel()
	test := newYouTubeApproval(t)
	test.do(programToken, http.MethodPost, "/schedule", nil)
	// The worker has run: it sent the other channel and left the video waiting.
	_, err := test.srv.db.NewUpdate().Table("jobs").Set("status = 'completed'").
		Where("payload::jsonb->>'publication_id' = ?", test.postID).Exec(t.Context())
	require.NoError(t, err)
	_, err = test.srv.db.NewUpdate().Model((*models.Rendition)(nil)).Set("status = ?", models.RenditionStatusPublished).
		Where("publication_id = ? AND social_account_id = 'account-1'", test.postID).Exec(t.Context())
	require.NoError(t, err)
	pause := &models.ChannelQueuePause{SocialAccountID: "account-yt", WorkspaceID: "ws-1", PausedByID: "user-1", PausedAt: time.Now().UTC()}
	_, err = test.srv.db.NewInsert().Model(pause).Exec(t.Context())
	require.NoError(t, err)

	test.do(personToken, http.MethodPost, approveVideo, nil)
	require.False(t, test.waits())
	require.Empty(t, pendingRunAts(t, test.srv, test.postID), "a paused queue still holds it")
	_, err = test.srv.db.NewDelete().Model(pause).WherePK().Exec(t.Context())
	require.NoError(t, err)

	test.do(personToken, http.MethodPost, approveVideo, nil)
	runAts := pendingRunAts(t, test.srv, test.postID)
	require.Len(t, runAts, 1)
	require.WithinDuration(t, time.Now(), runAts[0], time.Minute)
	require.False(t, test.waits(), "the new job carries the approval")
	test.do(personToken, http.MethodPost, approveVideo, nil)
	require.Len(t, pendingRunAts(t, test.srv, test.postID), 1, "a second click sends nothing twice")
}

func TestAnAIAppIsToldWhereTheVideoWaits(t *testing.T) {
	t.Parallel()
	test := newYouTubeApproval(t)
	link := "https://app.openpost.test" + notifications.VideoPath("ws-1", test.postID)

	planned := mcpRequireToolSuccess(t, test.srv, "plan", mcpToolSchedulePub, map[string]any{"post_id": test.postID, "expected_revision": test.post().Revision})
	post := planned["structuredContent"].(map[string]any)["post"].(map[string]any)
	require.Equal(t, models.PublicationStatusScheduled, post["status"])
	require.Equal(t, true, post["awaiting_approval"])
	require.Equal(t, link, post["approval_url"])
	text := planned["content"].([]any)[0].(map[string]any)["text"]
	require.Contains(t, text, "waits until the user approves it in PostMovo: "+link)

	test.do(personToken, http.MethodPost, approveVideo, nil)
	moved := mcpRequireToolSuccess(t, test.srv, "move", mcpToolSchedulePub, map[string]any{"post_id": test.postID, "expected_revision": test.post().Revision})
	post = moved["structuredContent"].(map[string]any)["post"].(map[string]any)
	require.NotContains(t, post, "awaiting_approval", "the approved version may be planned again")
}

func TestAProgramAnswersYouTubeCommentsThroughTheirPerson(t *testing.T) {
	t.Parallel()
	srv := newCommentsTestServer(t, map[string]platform.Adapter{youtubepolicy.Platform: fakeCommentAdapter{}})
	for _, table := range []string{"social_accounts", "renditions"} {
		_, err := srv.db.NewUpdate().Table(table).Set("platform = ?", youtubepolicy.Platform).Where("TRUE").Exec(t.Context())
		require.NoError(t, err)
	}
	_, err := srv.db.NewInsert().Model(&models.EngagementItem{
		ID: "comment", WorkspaceID: "ws-1", RenditionID: "rendition-1", SocialAccountID: "account-1", Platform: youtubepolicy.Platform,
		RemoteID: "stored", CanReply: true, Body: "When?", LastSeenAt: time.Now().UTC(),
	}).Exec(t.Context())
	require.NoError(t, err)
	server := echo.New()
	handler := NewCommentHandler(srv.db, personAndProgram(), srv.providers, servicecrypto.NewTokenEncryptor("test-comment-key"))
	handler.SetFeatureGate(alwaysEnabledCommentsGate{})
	handler.SetNotificationService(notifications.NewService(srv.db))
	handler.RegisterRoutes(humaecho.NewV4WithGroup(server, server.Group("/api/v1"), huma.DefaultConfig("Test", "1.0.0")))
	act := func(token, comment, action string, body any) *httptest.ResponseRecorder {
		t.Helper()
		id, err := encodeCommentReference(commentReference{RenditionID: "rendition-1", ProviderCommentID: comment})
		require.NoError(t, err)
		return jsonRequest(t, server, http.MethodPost, "/api/v1/comments/"+id+action, body, token)
	}
	reply := map[string]any{"body": "Tomorrow!"}

	waiting := act(programToken, "stored", "/reply", reply)
	require.Equal(t, http.StatusOK, waiting.Code, waiting.Body.String())
	require.Contains(t, waiting.Body.String(), `"awaiting_approval":true`)
	require.NotContains(t, waiting.Body.String(), `"id"`)
	unknown := act(programToken, "never-seen", "/reply", reply)
	require.Equal(t, http.StatusConflict, unknown.Code, unknown.Body.String())
	hidden := act(programToken, "stored", "/hide", nil)
	require.Equal(t, http.StatusForbidden, hidden.Code, hidden.Body.String())
	require.Contains(t, hidden.Body.String(), youtubepolicy.ErrPersonModerates.Error())

	sent := act(personToken, "stored", "/reply", reply)
	require.Equal(t, http.StatusOK, sent.Code, sent.Body.String())
	require.NotContains(t, sent.Body.String(), "awaiting_approval")
	count, err := srv.db.NewSelect().Model((*models.Job)(nil)).Count(t.Context())
	require.NoError(t, err)
	require.EqualValues(t, 1, count, "only the person's own reply goes to YouTube")
}
