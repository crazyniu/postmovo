package handlers

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humaecho"
	"github.com/labstack/echo/v4"
	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/mfa"
	"github.com/openpost/backend/internal/services/ratelimit"
	"github.com/openpost/backend/internal/testdb"
	"github.com/stretchr/testify/require"
)

func TestPasskeyLoginAttemptLimit(t *testing.T) {
	t.Parallel()
	db := testdb.New(t)
	user := &models.User{ID: "u", Email: "u@example.com", PasswordHash: "unused", CreatedAt: time.Now().UTC()}
	_, err := db.NewInsert().Model(user).Exec(t.Context())
	require.NoError(t, err)
	payload, _ := json.Marshal(loginChallengePayload{Methods: []string{mfaMethodPasskey}})
	challenge := &models.AuthChallenge{ID: "mfa", UserID: "u", Type: authChallengeLoginMFA, Payload: string(payload), ExpiresAt: time.Now().Add(time.Minute), CreatedAt: time.Now()}
	_, err = db.NewInsert().Model(challenge).Exec(t.Context())
	require.NoError(t, err)
	e := echo.New()
	api := humaecho.NewV4WithGroup(e, e.Group("/api/v1"), huma.DefaultConfig("test", "1"))
	handler := NewAuthHandler(db, nil, nil, nil, nil, false)
	handler.BeginPasskeyLogin(api)
	for i := 0; i < 11; i++ {
		resp := jsonRequest(t, e, http.MethodPost, "/api/v1/auth/login/passkey/options", map[string]any{"mfa_token": "mfa"}, "")
		if i < 10 {
			require.Equal(t, http.StatusBadRequest, resp.Code, resp.Body.String())
		} else {
			require.Equal(t, http.StatusTooManyRequests, resp.Code, resp.Body.String())
			require.Equal(t, "900", resp.Header().Get("Retry-After"))
			require.Contains(t, resp.Body.String(), "Too many verification attempts. Try again in 15 minutes.")
		}
	}
}

// A counter that does not answer refuses the attempt, but it is no reached
// limit: nobody has to wait 15 minutes for it.
func TestUnansweredAttemptLimitSaysTryAgain(t *testing.T) {
	t.Parallel()
	db := testdb.New(t)
	_, err := db.NewInsert().Model(&models.User{ID: "u", Email: "u@example.com", PasswordHash: "unused", CreatedAt: time.Now().UTC()}).Exec(t.Context())
	require.NoError(t, err)
	_, err = db.NewInsert().Model(&models.AuthChallenge{ID: "mfa", UserID: "u", Type: authChallengeLoginMFA, Payload: `{"methods":["passkey"]}`, ExpiresAt: time.Now().Add(time.Minute), CreatedAt: time.Now()}).Exec(t.Context())
	require.NoError(t, err)
	_, err = db.ExecContext(t.Context(), "DROP TABLE auth_rate_limits")
	require.NoError(t, err)

	e := echo.New()
	api := humaecho.NewV4WithGroup(e, e.Group("/api/v1"), huma.DefaultConfig("test", "1"))
	handler := NewAuthHandler(db, nil, nil, nil, nil, false)
	handler.SetRateLimiter(ratelimit.NewShared(db))
	handler.Login(api)
	handler.Register(api)
	handler.VerifyTOTPLogin(api)
	for path, body := range map[string]map[string]any{
		"/auth/login":      {"email": "u@example.com", "password": "a long password"},
		"/auth/register":   {"email": "new@example.com", "password": "a long password"},
		"/auth/login/totp": {"mfa_token": "mfa", "code": "123456"},
	} {
		resp := jsonRequest(t, e, http.MethodPost, "/api/v1"+path, body, "")
		require.Equal(t, http.StatusServiceUnavailable, resp.Code, path+": "+resp.Body.String())
		require.Equal(t, "5", resp.Header().Get("Retry-After"), path)
		require.Contains(t, resp.Body.String(), "Try again in a moment.", path)
	}
}

func TestPasskeyBeginRetryKeepsSameCeremony(t *testing.T) {
	t.Parallel()
	db := testdb.New(t)
	user := &models.User{ID: "u", Email: "u@example.com", PasswordHash: "unused", CreatedAt: time.Now().UTC()}
	_, err := db.NewInsert().Model(user).Exec(t.Context())
	require.NoError(t, err)
	_, err = db.NewInsert().Model(&models.UserPasskey{ID: "key", UserID: "u", CredentialID: []byte{1, 2, 3}, CredentialJSON: `{"id":"AQID","publicKey":"AQID"}`, CreatedAt: time.Now().UTC()}).Exec(t.Context())
	require.NoError(t, err)
	challenge := &models.AuthChallenge{ID: "mfa", UserID: "u", Type: authChallengeLoginMFA, Payload: `{"methods":["passkey"]}`, ExpiresAt: time.Now().Add(time.Minute), CreatedAt: time.Now()}
	_, err = db.NewInsert().Model(challenge).Exec(t.Context())
	require.NoError(t, err)
	service, err := mfa.NewService("PostMovo", mfa.RelyingPartyConfig{Name: "PostMovo", ID: "localhost", Origins: []string{"http://localhost"}})
	require.NoError(t, err)
	e := echo.New()
	api := humaecho.NewV4WithGroup(e, e.Group("/api/v1"), huma.DefaultConfig("test", "1"))
	handler := NewAuthHandler(db, nil, nil, nil, service, false)
	handler.BeginPasskeyLogin(api)
	var first json.RawMessage
	for i := 0; i < 2; i++ {
		response := jsonRequest(t, e, http.MethodPost, "/api/v1/auth/login/passkey/options", map[string]any{"mfa_token": "mfa"}, "")
		require.Equal(t, 200, response.Code, response.Body.String())
		if i == 0 {
			first = response.Body.Bytes()
		} else {
			require.JSONEq(t, string(first), response.Body.String())
		}
	}
	count, err := db.NewSelect().Model((*models.AuthChallenge)(nil)).Where("type = ?", authChallengePasskeyLogin).Count(t.Context())
	require.NoError(t, err)
	require.EqualValues(t, 1, count)
}
