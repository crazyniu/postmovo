package providerinbox

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/openpost/backend/internal/jobregistry"
	"github.com/openpost/backend/internal/models"
	servicecrypto "github.com/openpost/backend/internal/services/crypto"
	"github.com/openpost/backend/internal/testdb"
	"github.com/stretchr/testify/require"
)

func inboxTestService(t *testing.T) (*Service, MetaApp, *[]string) {
	t.Helper()
	db := testdb.New(t)
	var err error
	ctx := t.Context()
	_, err = db.NewInsert().Model(&models.Workspace{ID: "ws", Name: "Inbox"}).Exec(ctx)
	require.NoError(t, err)
	_, err = db.NewInsert().Model(&models.OAuthGrant{ID: "grant", WorkspaceID: "ws", Provider: "instagram", ProviderProjectID: "ig-client", ValidationStatus: "valid", GrantedScopes: "instagram_business_basic,instagram_business_manage_comments", AccessTokenEnc: []byte("cipher")}).Exec(ctx)
	require.NoError(t, err)
	_, err = db.NewInsert().Model(&models.SocialAccount{ID: "account", WorkspaceID: "ws", Slug: "instagram", Platform: "instagram", AccountID: "ig-self", OAuthGrantID: "grant", AccessTokenEnc: []byte("cipher"), IsActive: true, CapabilityState: `{"connection_type":"instagram_login"}`}).Exec(ctx)
	require.NoError(t, err)
	refreshed := &[]string{}
	service := NewService(db, servicecrypto.NewTokenEncryptor("test-key"), func(_ context.Context, accountID string, change json.RawMessage) error {
		*refreshed = append(*refreshed, accountID+" "+string(change))
		return nil
	})
	return service, MetaApp{ID: "ig-app", ClientID: "ig-client", Platform: "instagram", ConnectionMode: "instagram_login", AppSecret: "app-secret", VerifyToken: "verify-secret"}, refreshed
}

const commentChange = `{"field":"comments","value":{"id":"comment-1","text":"a comment","media":{"id":"media-1"}}}`

const inboundMetaBody = `{"object":"instagram","entry":[{"id":"ig-self","changes":[` + commentChange + `]}]}`

func signedRequest(body, secret string) *http.Request {
	r := httptest.NewRequestWithContext(context.Background(), http.MethodPost, "https://openpost.test/provider-inbox/ig-app", strings.NewReader(body))
	digest := hmac.New(sha256.New, []byte(secret))
	_, _ = digest.Write([]byte(body))
	r.Header.Set("X-Hub-Signature-256", "sha256="+hex.EncodeToString(digest.Sum(nil)))
	return r
}

func TestMetaIntakeRejectsBadSignatureForeignAppAndWrongLoginMode(t *testing.T) {
	s, app, _ := inboxTestService(t)
	malformed := httptest.NewRecorder()
	s.MetaHandler(app).ServeHTTP(malformed, signedRequest(`not-json`, app.AppSecret))
	require.Equal(t, http.StatusBadRequest, malformed.Code)
	bad := httptest.NewRecorder()
	s.MetaHandler(app).ServeHTTP(bad, signedRequest(inboundMetaBody, "wrong"))
	require.Equal(t, http.StatusForbidden, bad.Code)
	for _, alter := range []func(*MetaApp){func(a *MetaApp) { a.ClientID = "another-app" }, func(a *MetaApp) { a.ConnectionMode = "" }} {
		foreign := app
		alter(&foreign)
		response := httptest.NewRecorder()
		s.MetaHandler(foreign).ServeHTTP(response, signedRequest(inboundMetaBody, foreign.AppSecret))
		require.Equal(t, http.StatusOK, response.Code)
	}
	count, err := s.db.NewSelect().Model((*receipt)(nil)).Count(t.Context())
	require.NoError(t, err)
	require.Zero(t, count)
	response := httptest.NewRecorder()
	s.MetaHandler(app).ServeHTTP(response, httptest.NewRequestWithContext(context.Background(), http.MethodGet, "https://openpost.test/?hub.mode=subscribe&hub.verify_token=verify-secret&hub.challenge=12345", nil))
	require.Equal(t, http.StatusOK, response.Code)
	require.Equal(t, "12345", response.Body.String())
}

func TestMetaIntakeDoesNotAcknowledgeFailedPersistence(t *testing.T) {
	s, app, _ := inboxTestService(t)
	_, err := s.db.ExecContext(t.Context(), "DROP TABLE provider_inbox_receipts")
	require.NoError(t, err)
	response := httptest.NewRecorder()
	s.MetaHandler(app).ServeHTTP(response, signedRequest(inboundMetaBody, app.AppSecret))
	require.Equal(t, http.StatusServiceUnavailable, response.Code)
}

func TestMetaCommentIsStoredOnceAndRefreshedByTheDrainJob(t *testing.T) {
	s, app, refreshed := inboxTestService(t)
	for range 2 {
		response := httptest.NewRecorder()
		s.MetaHandler(app).ServeHTTP(response, signedRequest(inboundMetaBody, app.AppSecret))
		require.Equal(t, http.StatusOK, response.Code)
	}
	// A direct message in the same callback is acknowledged and not stored.
	response := httptest.NewRecorder()
	s.MetaHandler(app).ServeHTTP(response, signedRequest(`{"object":"instagram","entry":[{"id":"ig-self","messaging":[{"message":{"mid":"mid-1","text":"private message"}}]}]}`, app.AppSecret))
	require.Equal(t, http.StatusOK, response.Code)
	receipts, err := s.db.NewSelect().Model((*receipt)(nil)).Count(t.Context())
	require.NoError(t, err)
	require.EqualValues(t, 1, receipts)

	var jobs []models.Job
	require.NoError(t, s.db.NewSelect().Model(&jobs).Where("type = ?", jobregistry.TypeProviderInboxDrain).Scan(t.Context()))
	require.Len(t, jobs, 1, "callbacks share one drain job")
	require.NoError(t, s.HandleJob(t.Context(), jobs[0].Payload))
	require.Len(t, *refreshed, 1)
	require.Equal(t, "account "+commentChange, (*refreshed)[0])
	require.NoError(t, s.HandleJob(t.Context(), jobs[0].Payload))
	require.Len(t, *refreshed, 1, "an acknowledged receipt is not applied again")
}

func TestMetaReceiptCannotCrossReplacementGrant(t *testing.T) {
	s, app, refreshed := inboxTestService(t)
	response := httptest.NewRecorder()
	s.MetaHandler(app).ServeHTTP(response, signedRequest(inboundMetaBody, app.AppSecret))
	require.Equal(t, http.StatusOK, response.Code)
	_, err := s.db.NewUpdate().Model((*models.SocialAccount)(nil)).Set("oauth_grant_id = ''").Where("id = 'account'").Exec(t.Context())
	require.NoError(t, err)
	require.NoError(t, s.HandleJob(t.Context(), "{}"))
	require.Empty(t, *refreshed)
}
