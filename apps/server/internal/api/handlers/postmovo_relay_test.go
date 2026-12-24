package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humaecho"
	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/bun"

	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/platform"
	"github.com/openpost/backend/internal/platform/relay"
	"github.com/openpost/backend/internal/services/crypto"
	"github.com/openpost/backend/internal/services/postmovoplans"
)

// relayTestNetwork answers comment calls and remembers what it was asked.
type relayTestNetwork struct {
	platform.Adapter
	asked   []string
	revoked []string
	err     error
}

func (n *relayTestNetwork) ListComments(_ context.Context, token, accountID, externalID string) ([]platform.Comment, error) {
	n.asked = append(n.asked, "list "+token+" "+accountID+" "+externalID)
	return []platform.Comment{{ID: "c1", Text: "Nice"}}, n.err
}

func (n *relayTestNetwork) ReplyToComment(_ context.Context, token, accountID, commentID, message string) (string, error) {
	n.asked = append(n.asked, "reply "+token+" "+accountID+" "+commentID+" "+message)
	return "c2", n.err
}

func (n *relayTestNetwork) HideComment(context.Context, string, string, string) error   { return n.err }
func (n *relayTestNetwork) DeleteComment(context.Context, string, string, string) error { return n.err }

func (n *relayTestNetwork) RevokeAuthorization(_ context.Context, token string) error {
	n.revoked = append(n.revoked, token)
	return nil
}

type relayTestTokens struct{ err error }

func (s *relayTestTokens) GetValidAccessToken(context.Context, string) (string, error) {
	return "network-token", s.err
}

type relayTest struct {
	t       *testing.T
	db      *bun.DB
	e       *echo.Echo
	handler *RelayHandler
	network *relayTestNetwork
	tokens  *relayTestTokens
	crypto  *crypto.TokenEncryptor
}

func newRelayTest(t *testing.T) *relayTest {
	t.Helper()
	db := newOAuthWorkspaceDB(t)
	r := &relayTest{t: t, db: db, e: echo.New(), network: &relayTestNetwork{}, tokens: &relayTestTokens{}, crypto: crypto.NewTokenEncryptor("0123456789abcdef0123456789abcdef")}
	api := humaecho.NewV4WithGroup(r.e, r.e.Group("/api/v1"), huma.DefaultConfig("Test", "1.0.0"))
	providers := map[string]platform.Adapter{"threads": r.network, "x": r.network}
	oauth := NewOAuthHandler(db, r.crypto, providers, testAuthenticator{}, false, "https://app.openpost.test")
	r.handler = NewRelayHandler(NewDestinationOptionsHandler(db, testAuthenticator{}, providers, r.tokens), oauth)
	r.handler.RegisterRoutes(api)
	return r
}

// account saves a channel with a sign-in of its own.
func (r *relayTest) account(id, network string, createdAt time.Time) {
	r.t.Helper()
	token, err := r.crypto.Encrypt("network-token")
	require.NoError(r.t, err)
	_, err = r.db.NewInsert().Model(&models.OAuthGrant{
		ID: "grant-" + id, WorkspaceID: "ws-1", Provider: network, ProviderSubject: id, AccessTokenEnc: token, CreatedAt: createdAt, UpdatedAt: createdAt,
	}).Exec(r.t.Context())
	require.NoError(r.t, err)
	_, err = r.db.NewInsert().Model(&models.SocialAccount{
		ID: id, WorkspaceID: "ws-1", Slug: id, Platform: network, AccountID: "external-" + id, AccountUsername: "maker",
		AccessTokenEnc: token, OAuthGrantID: "grant-" + id, GrantedScopes: "read write", CapabilityState: `{"account_kind":"creator"}`,
		IsActive: true, CreatedAt: createdAt,
	}).Exec(r.t.Context())
	require.NoError(r.t, err)
}

func (r *relayTest) request(method, path, body string) *httptest.ResponseRecorder {
	r.t.Helper()
	req := httptest.NewRequestWithContext(r.t.Context(), method, "/api/v1/relay/accounts/"+path, bytes.NewBufferString(body))
	req.Header.Set("Authorization", "Bearer web-token")
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	r.e.ServeHTTP(rec, req)
	return rec
}

func (r *relayTest) call(path, body string) relay.CallAnswer {
	r.t.Helper()
	rec := r.request(http.MethodPost, path, body)
	require.Equal(r.t, http.StatusOK, rec.Code, rec.Body.String())
	var answer relay.CallAnswer
	require.NoError(r.t, json.Unmarshal(rec.Body.Bytes(), &answer))
	return answer
}

func TestRelayRunsACallWithTheStoredSignIn(t *testing.T) {
	t.Parallel()
	r := newRelayTest(t)
	r.account("acc-1", "threads", time.Now().UTC())

	rec := r.request(http.MethodGet, "acc-1", "")
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.JSONEq(t, `{"id":"acc-1","platform":"threads","external_id":"external-acc-1","username":"maker",
		"granted_scopes":"read write","capability_state":{"account_kind":"creator"},"needs_reconnect":false}`, rec.Body.String())
	require.NotContains(t, rec.Body.String(), "network-token")

	_, err := r.db.NewUpdate().Model((*models.SocialAccount)(nil)).Set("account_avatar_url = ?", "/avatars/avatar_account_1.jpg").Where("id = 'acc-1'").Exec(t.Context())
	require.NoError(t, err)
	require.Contains(t, r.request(http.MethodGet, "acc-1", "").Body.String(), `"avatar_url":"https://app.openpost.test/avatars/avatar_account_1.jpg"`,
		"the other server has to find the picture")

	answer := r.call("acc-1/calls/comments", `{"external_id":"post-1"}`)
	require.Nil(t, answer.Failure)
	var comments []platform.Comment
	require.NoError(t, json.Unmarshal(answer.Result, &comments))
	require.Equal(t, "Nice", comments[0].Text)
	r.call("acc-1/calls/comment-reply", `{"comment_id":"c1","message":"Thanks"}`)
	require.Equal(t, []string{"list network-token external-acc-1 post-1", "reply network-token external-acc-1 c1 Thanks"}, r.network.asked)
}

func TestRelayReportsWhatWentWrongOnTheNetwork(t *testing.T) {
	t.Parallel()
	r := newRelayTest(t)
	r.account("acc-1", "threads", time.Now().UTC())
	r.account("acc-x", "x", time.Now().UTC())
	comments := `{"external_id":"post-1"}`

	r.network.err = &platform.HTTPError{StatusCode: http.StatusTooManyRequests, Code: "busy", RetryAfter: time.Minute}
	require.Equal(t, &relay.CallFailure{Kind: "provider", HTTPStatus: 429, Code: "busy", RetryAfterSeconds: 60, Message: r.network.err.Error()}, r.call("acc-1/calls/comments", comments).Failure)

	r.network.err, r.tokens.err = nil, errors.New("token refresh is not supported")
	require.Equal(t, relay.ReconnectCode, r.call("acc-1/calls/comments", comments).Failure.Code)
	r.tokens.err = &platform.TransportError{Kind: platform.TransportFailureTimeout}
	require.Equal(t, http.StatusServiceUnavailable, r.call("acc-1/calls/comments", comments).Failure.HTTPStatus, "a network that is out of reach is no reason to connect again")

	r.tokens.err = nil
	require.Equal(t, "call_unsupported", r.call("acc-x/calls/comments", comments).Failure.Kind, "X bills every read")
	require.Equal(t, "call_unsupported", r.call("acc-1/calls/mentions", `{"query":"a"}`).Failure.Kind)
	require.Equal(t, http.StatusBadRequest, r.request(http.MethodPost, "acc-1/calls/no-such-call", `{}`).Code, "404 means the channel is gone")
	require.Equal(t, http.StatusBadRequest, r.request(http.MethodPost, "acc-1/calls/comments", `{"external_id":7}`).Code)
	require.Equal(t, http.StatusNotFound, r.request(http.MethodPost, "nobody/calls/comments", comments).Code)
}

func TestRelayNeedsAccessToTheWorkspace(t *testing.T) {
	t.Parallel()
	r := newRelayTest(t)
	r.account("acc-1", "threads", time.Now().UTC())
	setRole := func(role string) {
		_, err := r.db.NewUpdate().Model((*models.WorkspaceMember)(nil)).Set("role = ?", role).Where("user_id = 'user-1'").Exec(t.Context())
		require.NoError(t, err)
	}

	setRole(models.WorkspaceRoleViewer)
	require.Equal(t, http.StatusOK, r.request(http.MethodPost, "acc-1/calls/comments", `{"external_id":"p"}`).Code)
	require.Equal(t, http.StatusForbidden, r.request(http.MethodPost, "acc-1/calls/comment-reply", `{"comment_id":"c1","message":"Hi"}`).Code)
	require.Equal(t, http.StatusForbidden, r.request(http.MethodDelete, "acc-1", "").Code)

	_, err := r.db.NewDelete().Model((*models.WorkspaceMember)(nil)).Where("user_id = 'user-1'").Exec(t.Context())
	require.NoError(t, err)
	require.Equal(t, http.StatusForbidden, r.request(http.MethodGet, "acc-1", "").Code)
	require.Equal(t, http.StatusForbidden, r.request(http.MethodPost, "acc-1/calls/comments", `{"external_id":"p"}`).Code)

	for r.handler.limiter.Allow("user-1", relayCallLimit, relayCallWindow) {
		continue
	}
	limited := r.request(http.MethodGet, "acc-1", "")
	require.Equal(t, http.StatusTooManyRequests, limited.Code)
	require.Equal(t, "180", limited.Header().Get("Retry-After"))
}

func TestAServerWithoutAPlanOnlyReadsItsChannels(t *testing.T) {
	t.Parallel()
	r := newRelayTest(t)
	r.account("acc-1", "threads", time.Now().UTC())
	plans := postmovoplans.NewService(r.db)
	plans.Sell(time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC))
	r.handler.WithPlans(plans)

	require.Equal(t, http.StatusOK, r.request(http.MethodGet, "acc-1", "").Code)
	require.Nil(t, r.call("acc-1/calls/comments", `{"external_id":"post-1"}`).Failure)
	refused := r.request(http.MethodPost, "acc-1/calls/comment-reply", `{"comment_id":"c1","message":"Thanks"}`)
	require.Equal(t, http.StatusPaymentRequired, refused.Code, refused.Body.String())
	require.Contains(t, refused.Body.String(), problemPlanRequired)
	require.Len(t, r.network.asked, 1, "only the comments were read")
}

func TestRelayEndsOnlyConnectionsTheOtherServerMade(t *testing.T) {
	t.Parallel()
	r := newRelayTest(t)
	now := time.Now().UTC()
	link := func(id, accounts string, createdAt time.Time) {
		_, err := r.db.NewInsert().Model(&models.ConnectLink{
			ID: id, WorkspaceID: "ws-1", CreatedByID: "user-1", TokenHash: id, TokenEncrypted: []byte("x"), ReturnURL: "http://nas.local/done",
			Platforms: "threads", Status: connectLinkConnected, AccountIDs: accounts, ExpiresAt: now, CreatedAt: createdAt, UpdatedAt: createdAt,
		}).Exec(t.Context())
		require.NoError(t, err)
	}
	active := func(id string) bool {
		found, err := r.db.NewSelect().Model((*models.SocialAccount)(nil)).Where("id = ? AND is_active", id).Exists(t.Context())
		require.NoError(t, err)
		return found
	}
	release := func(id string) {
		rec := r.request(http.MethodDelete, id, "")
		require.Less(t, rec.Code, 300, rec.Body.String())
	}

	r.account("connected-here", "threads", now.Add(-time.Hour))
	link("link-1", "connected-here", now) // signed in again through a link later
	r.account("by-link", "threads", now.Add(time.Minute))
	r.account("scheduled", "threads", now.Add(time.Minute))
	link("link-2", "by-link scheduled", now)
	seedPipelinePublication(t, r.db, models.PublicationStatusScheduled)
	_, err := r.db.NewInsert().Model(&models.Rendition{
		ID: "rendition-1", PublicationID: pipelinePublicationID, SocialAccountID: "scheduled", TargetKey: "threads", Platform: "threads",
		Profile: models.ContentProfileShortText, SettingsJSON: "{}", Status: models.RenditionStatusScheduled,
	}).Exec(t.Context())
	require.NoError(t, err)

	release("connected-here")
	release("scheduled")
	require.True(t, active("connected-here"))
	require.True(t, active("scheduled"))
	require.Empty(t, r.network.revoked)

	release("by-link")
	require.False(t, active("by-link"))
	require.Equal(t, []string{"network-token"}, r.network.revoked)
	require.Equal(t, http.StatusNotFound, r.request(http.MethodGet, "by-link", "").Code)
}
