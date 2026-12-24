package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humaecho"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"github.com/openpost/backend/internal/api/middleware"
	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/providerreadiness"
	"github.com/openpost/backend/internal/services/publicationauth"
	"github.com/stretchr/testify/require"
)

type reviewClientAuthenticator struct{}

func (reviewClientAuthenticator) AuthenticateBearer(context.Context, string) (*middleware.Principal, error) {
	return &middleware.Principal{UserID: "client-1"}, nil
}

func TestClientApprovalRejectsChangedInheritedMediaText(t *testing.T) {
	srv := newMCPTestServer(t)
	ctx := t.Context()
	h := srv.handler.publicationHandler()
	media := models.MediaAttachment{ID: "review-media", WorkspaceID: "ws-1", FilePath: "review.jpg", MimeType: "image/jpeg", Size: 100, Width: 640, Height: 480, AltText: "The approved screenshot", ProcessingStatus: "ready"}
	_, err := srv.db.NewInsert().Model(&media).Exec(ctx)
	require.NoError(t, err)
	at := time.Now().UTC().Add(time.Hour)
	post, err := h.publicationApplication().Create(ctx, "user-1", CreatePublicationBody{WorkspaceID: "ws-1", SourceText: "A screenshot of the release", SocialAccountIDs: []string{"account-1"}, Media: []PublicationMediaInput{{MediaID: media.ID, Role: "attachment"}}, ScheduledAt: &at})
	require.NoError(t, err)
	// Legacy and inherited media may intentionally leave relation alt text empty.
	_, err = srv.db.NewUpdate().Model((*models.RenditionSegmentMedia)(nil)).Set("alt_text = ''").Where("media_id = ?", media.ID).Exec(ctx)
	require.NoError(t, err)
	_, err = srv.db.NewUpdate().Model((*models.RenditionMedia)(nil)).Set("alt_text = ''").Where("media_id = ?", media.ID).Exec(ctx)
	require.NoError(t, err)
	hashes, err := publicationauth.ReviewFingerprints(ctx, srv.db, post.ID)
	require.NoError(t, err)
	seedHandlerUsers(t, srv.db, "client-1")
	_, err = srv.db.NewInsert().Model(&models.WorkspaceMember{WorkspaceID: "ws-1", UserID: "client-1", Role: models.WorkspaceRoleApprover, Status: models.WorkspaceMemberStatusActive}).Exec(ctx)
	require.NoError(t, err)
	_, err = srv.db.NewInsert().Model(&models.PublicationReview{ID: "media-review", PublicationID: post.ID, WorkspaceID: "ws-1", ReviewerID: "client-1", Epoch: 1, Decision: "approved", FingerprintsJSON: hashes, SnapshotJSON: "{}", CreatedAt: time.Now()}).Exec(ctx)
	require.NoError(t, err)
	_, err = srv.db.NewUpdate().Model((*models.Publication)(nil)).Set("review_id = ?", "media-review").Set("review_epoch = 1").Set("review_state = 'approved'").Where("id = ?", post.ID).Exec(ctx)
	require.NoError(t, err)
	require.NoError(t, publicationauth.RequireReview(ctx, srv.db, post.ID))
	_, err = srv.db.NewUpdate().Model(&media).Set("alt_text = ?", "An unreviewed claim").WherePK().Exec(ctx)
	require.NoError(t, err)
	_, err = h.publicationApplication().Schedule(ctx, "user-1", post.ID, post.Revision, providerreadiness.ExecutionIntentProduction)
	require.ErrorIs(t, err, publicationauth.ErrReviewRequired)
	count, err := srv.db.NewSelect().Model((*models.Job)(nil)).Where("scope_id = ?", post.ID).Count(ctx)
	require.NoError(t, err)
	require.Zero(t, count)
}

func TestWorkspaceClientReviewRequirementBlocksUnsubmittedPosts(t *testing.T) {
	t.Setenv("OPENPOST_CLIENT_REVIEWS_ENABLED", "true")
	srv := newMCPTestServer(t)
	ctx := t.Context()
	h := srv.handler.publicationHandler()
	h.auth = testAuthenticator{}
	apiServer := echo.New()
	api := humaecho.NewV4WithGroup(apiServer, apiServer.Group("/api/v1"), huma.DefaultConfig("Test", "1"))
	h.RegisterRoutes(api)
	at := time.Now().UTC().Add(2 * time.Hour)
	post, err := h.publicationApplication().Create(ctx, "user-1", CreatePublicationBody{WorkspaceID: "ws-1", SourceText: "An automation's draft", SocialAccountIDs: []string{"account-1"}, ScheduledAt: &at})
	require.NoError(t, err)

	_, err = srv.db.NewUpdate().Model((*models.Workspace)(nil)).Set("require_client_review = ?", true).Where("id = ?", "ws-1").Exec(ctx)
	require.NoError(t, err)
	_, err = h.publicationApplication().Schedule(ctx, "user-1", post.ID, post.Revision, providerreadiness.ExecutionIntentProduction)
	require.ErrorIs(t, err, publicationauth.ErrReviewRequired)
	response := publicationApplicationRequest(ctx, t, apiServer, http.MethodPost, "/api/v1/publications/"+post.ID+"/publish-now", map[string]any{"expected_revision": post.Revision})
	require.Equal(t, http.StatusConflict, response.Code, response.Body.String())
	require.Contains(t, response.Body.String(), "every post in this workspace needs approval")
	count, err := srv.db.NewSelect().Model((*models.Job)(nil)).Where("scope_id = ?", post.ID).Count(ctx)
	require.NoError(t, err)
	require.Zero(t, count, "an unsubmitted post must not queue delivery")
	require.ErrorIs(t, publicationauth.RequireReview(ctx, srv.db, post.ID), publicationauth.ErrReviewRequired, "the provider-write gate also refuses it")

	seedHandlerUsers(t, srv.db, "client-1")
	_, err = srv.db.NewInsert().Model(&models.WorkspaceMember{WorkspaceID: "ws-1", UserID: "client-1", Role: models.WorkspaceRoleApprover, Status: models.WorkspaceMemberStatusActive}).Exec(ctx)
	require.NoError(t, err)
	draft, err := h.publicationApplication().Get(ctx, "user-1", post.ID)
	require.NoError(t, err)
	response = publicationApplicationRequest(ctx, t, apiServer, http.MethodPost, "/api/v1/publications/"+post.ID+"/reviews", map[string]any{"expected_revision": draft.Revision, "reviewer_id": "client-1", "note": "Ready for approval"})
	require.Equal(t, http.StatusOK, response.Code, response.Body.String())
	var review PublicationReviewResponse
	require.NoError(t, json.Unmarshal(response.Body.Bytes(), &review))
	clientServer := echo.New()
	clientAPI := humaecho.NewV4WithGroup(clientServer, clientServer.Group("/api/v1"), huma.DefaultConfig("Client", "1"))
	NewPublicationHandler(srv.db, reviewClientAuthenticator{}, nil).RegisterRoutes(clientAPI)
	response = publicationApplicationRequest(ctx, t, clientServer, http.MethodPut, "/api/v1/publications/"+post.ID+"/reviews/"+review.ID, map[string]any{"expected_epoch": 1, "decision": "approved", "feedback": ""})
	require.Equal(t, http.StatusOK, response.Code, response.Body.String())
	approved, err := h.publicationApplication().Get(ctx, "user-1", post.ID)
	require.NoError(t, err)
	queued, err := h.publicationApplication().Schedule(ctx, "user-1", post.ID, approved.Revision, providerreadiness.ExecutionIntentProduction)
	require.NoError(t, err, "the approved version can be scheduled")
	require.NotEmpty(t, queued.JobID)
}

func TestReviewEndpointsDoNotRevealStatusOutsideTheWorkspace(t *testing.T) {
	t.Setenv("OPENPOST_CLIENT_REVIEWS_ENABLED", "true")
	srv := newMCPTestServer(t)
	ctx := t.Context()
	h := srv.handler.publicationHandler()
	at := time.Now().UTC().Add(2 * time.Hour)
	post, err := h.publicationApplication().Create(ctx, "user-1", CreatePublicationBody{WorkspaceID: "ws-1", SourceText: "Private launch notes", SocialAccountIDs: []string{"account-1"}, ScheduledAt: &at})
	require.NoError(t, err)
	// A removed client keeps an account and may remember the publication ID.
	seedHandlerUsers(t, srv.db, "client-1")
	_, err = srv.db.NewInsert().Model(&models.WorkspaceMember{WorkspaceID: "ws-1", UserID: "client-1", Role: models.WorkspaceRoleApprover, Status: models.WorkspaceMemberStatusInactive}).Exec(ctx)
	require.NoError(t, err)
	outsider := echo.New()
	outsiderAPI := humaecho.NewV4WithGroup(outsider, outsider.Group("/api/v1"), huma.DefaultConfig("Outsider", "1"))
	NewPublicationHandler(srv.db, reviewClientAuthenticator{}, nil).RegisterRoutes(outsiderAPI)

	for _, status := range []string{models.PublicationStatusDraft, models.PublicationStatusPublished, models.PublicationStatusFailed} {
		_, err = srv.db.NewUpdate().Model((*models.Publication)(nil)).Set("status = ?", status).Where("id = ?", post.ID).Exec(ctx)
		require.NoError(t, err)
		request := publicationApplicationRequest(ctx, t, outsider, http.MethodPost, "/api/v1/publications/"+post.ID+"/reviews", map[string]any{"expected_revision": 1, "reviewer_id": "client-1", "note": ""})
		require.Equal(t, http.StatusForbidden, request.Code, "%s: %s", status, request.Body.String())
		require.NotContains(t, request.Body.String(), "editable")
		decide := publicationApplicationRequest(ctx, t, outsider, http.MethodPut, "/api/v1/publications/"+post.ID+"/reviews/"+uuid.NewString(), map[string]any{"expected_epoch": 1, "decision": "approved", "feedback": ""})
		require.Equal(t, http.StatusForbidden, decide.Code, "%s: %s", status, decide.Body.String())
		require.NotContains(t, decide.Body.String(), "editable")
	}
}

func signedIn(ctx context.Context, userID string) context.Context {
	return publicationauth.WithActor(ctx, publicationauth.Actor{Origin: publicationauth.OriginBrowser, UserID: userID, SessionID: "session-" + userID})
}

// smallTeam is an admin ("user-1") and an editor ("client-1") without an approver.
func smallTeam(t *testing.T, everyPost bool) (*mcpTestServer, publicationApplication) {
	t.Helper()
	t.Setenv("OPENPOST_CLIENT_REVIEWS_ENABLED", "true")
	srv := newMCPTestServer(t)
	seedHandlerUsers(t, srv.db, "client-1")
	_, err := srv.db.NewInsert().Model(&models.WorkspaceMember{WorkspaceID: "ws-1", UserID: "client-1", Role: models.WorkspaceRoleEditor, Status: models.WorkspaceMemberStatusActive}).Exec(t.Context())
	require.NoError(t, err)
	_, err = srv.db.NewUpdate().Model((*models.Workspace)(nil)).Set("require_client_review = ?", everyPost).Where("id = ?", "ws-1").Exec(t.Context())
	require.NoError(t, err)
	return srv, srv.handler.publicationHandler().publicationApplication()
}

func reviewRoutes(srv *mcpTestServer, authenticator middleware.Authenticator) *echo.Echo {
	server := echo.New()
	api := humaecho.NewV4WithGroup(server, server.Group("/api/v1"), huma.DefaultConfig("Test", "1"))
	NewPublicationHandler(srv.db, authenticator, nil).RegisterRoutes(api)
	return server
}

func TestAdminApprovesTheDraftOfAnEditor(t *testing.T) {
	srv, app := smallTeam(t, true)
	ctx := t.Context()
	editor, admin := reviewRoutes(srv, reviewClientAuthenticator{}), reviewRoutes(srv, testAuthenticator{})
	at := time.Now().UTC().Add(2 * time.Hour)
	post, err := app.Create(ctx, "client-1", CreatePublicationBody{WorkspaceID: "ws-1", SourceText: "An editor's draft", SocialAccountIDs: []string{"account-1"}, ScheduledAt: &at})
	require.NoError(t, err)
	send := func(reviewerID string) (int, []byte) {
		response := publicationApplicationRequest(ctx, t, editor, http.MethodPost, "/api/v1/publications/"+post.ID+"/reviews", map[string]any{"expected_revision": post.Revision, "reviewer_id": reviewerID, "note": ""})
		return response.Code, response.Body.Bytes()
	}

	status, body := send("client-1")
	require.Equal(t, http.StatusBadRequest, status, "nobody approves an own request: %s", body)
	status, body = send("user-1")
	require.Equal(t, http.StatusOK, status, string(body))
	var review PublicationReviewResponse
	require.NoError(t, json.Unmarshal(body, &review))
	decision := map[string]any{"expected_epoch": 1, "decision": "approved", "feedback": ""}
	path := "/api/v1/publications/" + post.ID + "/reviews/" + review.ID
	require.Equal(t, http.StatusForbidden, publicationApplicationRequest(ctx, t, editor, http.MethodPut, path, decision).Code)
	approval := publicationApplicationRequest(ctx, t, admin, http.MethodPut, path, decision)
	require.Equal(t, http.StatusOK, approval.Code, approval.Body.String())

	approved, err := app.Get(ctx, "client-1", post.ID)
	require.NoError(t, err)
	_, err = app.Schedule(signedIn(ctx, "client-1"), "client-1", post.ID, approved.Revision, providerreadiness.ExecutionIntentProduction)
	require.NoError(t, err)
	require.NoError(t, publicationauth.RequireReview(ctx, srv.db, post.ID))
	leaveWorkspace(t, srv, "user-1")
	require.NoError(t, publicationauth.RequireReview(ctx, srv.db, post.ID), "a scheduled post does not fail because its approver left")
}

func leaveWorkspace(t *testing.T, srv *mcpTestServer, userID string) {
	t.Helper()
	_, err := srv.db.NewDelete().Model((*models.WorkspaceMember)(nil)).Where("workspace_id = ? AND user_id = ?", "ws-1", userID).Exec(t.Context())
	require.NoError(t, err)
}

func TestSignedInAdminSendsAnOwnPostWhereEveryPostNeedsApproval(t *testing.T) {
	srv, app := smallTeam(t, true)
	ctx := t.Context()
	at := time.Now().UTC().Add(2 * time.Hour)
	post, err := app.Create(ctx, "user-1", CreatePublicationBody{WorkspaceID: "ws-1", SourceText: "The admin's own post", SocialAccountIDs: []string{"account-1"}, ScheduledAt: &at})
	require.NoError(t, err)

	token := publicationauth.WithActor(ctx, publicationauth.Actor{Origin: publicationauth.OriginAPI, UserID: "user-1", TokenID: "token-1"})
	_, err = app.Schedule(token, "user-1", post.ID, post.Revision, providerreadiness.ExecutionIntentProduction)
	require.ErrorIs(t, err, publicationauth.ErrWorkspaceReviewRequired, "an automation cannot approve")
	_, err = app.Schedule(signedIn(ctx, "user-1"), "user-1", post.ID, post.Revision, providerreadiness.ExecutionIntentProduction)
	require.NoError(t, err)
	require.NoError(t, publicationauth.RequireReview(ctx, srv.db, post.ID), "the check before the provider write agrees")

	// A teammate may move what the admin sent, and needs approval for another version.
	resend := func(text *string, later time.Time) error {
		scheduled, err := app.Get(ctx, "client-1", post.ID)
		require.NoError(t, err)
		require.NoError(t, app.Cancel(ctx, "client-1", post.ID, scheduled.Revision))
		draft, err := app.Get(ctx, "client-1", post.ID)
		require.NoError(t, err)
		require.NoError(t, app.Update(ctx, "client-1", post.ID, PublicationUpdateBody{ExpectedRevision: draft.Revision, SourceText: text, ScheduledAt: &later}))
		draft, err = app.Get(ctx, "client-1", post.ID)
		require.NoError(t, err)
		_, err = app.Schedule(signedIn(ctx, "client-1"), "client-1", post.ID, draft.Revision, providerreadiness.ExecutionIntentProduction)
		return err
	}
	require.NoError(t, resend(nil, at.Add(time.Hour)))
	leaveWorkspace(t, srv, "user-1")
	require.NoError(t, publicationauth.RequireReview(ctx, srv.db, post.ID), "it goes out after the admin left, too")
	changed := "Changed by the editor"
	require.ErrorIs(t, resend(&changed, at.Add(2*time.Hour)), publicationauth.ErrWorkspaceReviewRequired)
}

func TestSignedInAdminSendsATeammatesPostAfterCorrectingIt(t *testing.T) {
	srv, app := smallTeam(t, false)
	ctx := t.Context()
	at := time.Now().UTC().Add(2 * time.Hour)
	post, err := app.Create(ctx, "client-1", CreatePublicationBody{WorkspaceID: "ws-1", SourceText: "A draft with a tpyo", SocialAccountIDs: []string{"account-1"}, ScheduledAt: &at})
	require.NoError(t, err)
	response := publicationApplicationRequest(ctx, t, reviewRoutes(srv, reviewClientAuthenticator{}), http.MethodPost, "/api/v1/publications/"+post.ID+"/reviews", map[string]any{"expected_revision": post.Revision, "reviewer_id": "user-1", "note": ""})
	require.Equal(t, http.StatusOK, response.Code, response.Body.String())
	sent, err := app.Get(ctx, "user-1", post.ID)
	require.NoError(t, err)
	text := "A draft without a typo"
	require.NoError(t, app.Update(ctx, "user-1", post.ID, PublicationUpdateBody{ExpectedRevision: sent.Revision, SourceText: &text}))
	corrected, err := app.Get(ctx, "user-1", post.ID)
	require.NoError(t, err)
	require.Equal(t, "needs_review", corrected.ReviewState)

	_, err = app.Schedule(signedIn(ctx, "client-1"), "client-1", post.ID, corrected.Revision, providerreadiness.ExecutionIntentProduction)
	require.ErrorIs(t, err, publicationauth.ErrReviewRequired, "the editor still waits for the approval")
	_, err = app.Schedule(signedIn(ctx, "user-1"), "user-1", post.ID, corrected.Revision, providerreadiness.ExecutionIntentProduction)
	require.NoError(t, err)
	require.NoError(t, publicationauth.RequireReview(ctx, srv.db, post.ID))
	scheduled, err := app.Get(ctx, "user-1", post.ID)
	require.NoError(t, err)
	require.Empty(t, scheduled.ReviewState, "the request ends when the approver sends the post")
	require.Empty(t, scheduled.ReviewID)
}
