package handlers

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humaecho"
	"github.com/go-webauthn/webauthn/protocol/webauthncbor"
	"github.com/labstack/echo/v4"
	"github.com/pquerna/otp/totp"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/bun"

	"github.com/openpost/backend/internal/api/middleware"
	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/auth"
	"github.com/openpost/backend/internal/services/crypto"
	"github.com/openpost/backend/internal/services/identity"
	"github.com/openpost/backend/internal/services/mfa"
	"github.com/openpost/backend/internal/services/mfarecovery"
	"github.com/openpost/backend/internal/services/sessions"
	"github.com/openpost/backend/internal/testdb"
)

const (
	testAppOrigin     = "https://app.example.com"
	testConsoleOrigin = "https://admin.example.net"
	testPassword      = "correct horse battery"
)

// softwarePasskey answers passkey requests as a phone or a password manager
// does: one key pair, made for one site, that knows whose account it opens.
type softwarePasskey struct {
	key        *ecdsa.PrivateKey
	id         []byte
	userHandle string
	// skipsUserCheck answers like a device that never asked who is holding it.
	skipsUserCheck bool
}

type passkeyCeremony struct {
	ChallengeID string `json:"challenge_id"`
	Options     struct {
		PublicKey struct {
			Challenge string `json:"challenge"`
			RPID      string `json:"rpId"`
			RP        struct {
				ID string `json:"id"`
			} `json:"rp"`
			User struct {
				ID string `json:"id"`
			} `json:"user"`
			UserVerification       string `json:"userVerification"`
			AuthenticatorSelection struct {
				ResidentKey      string `json:"residentKey"`
				UserVerification string `json:"userVerification"`
			} `json:"authenticatorSelection"`
		} `json:"publicKey"`
	} `json:"options"`
}

func base64URL(value []byte) string { return base64.RawURLEncoding.EncodeToString(value) }

func authenticatorData(rpID string, flags byte, attested []byte) []byte {
	hash := sha256.Sum256([]byte(rpID))
	data := append(hash[:], flags)
	return append(binary.BigEndian.AppendUint32(data, 0), attested...)
}

func clientData(t *testing.T, kind, challenge, origin string) []byte {
	t.Helper()
	data, err := json.Marshal(map[string]any{"type": kind, "challenge": challenge, "origin": origin})
	require.NoError(t, err)
	return data
}

func (p *softwarePasskey) create(t *testing.T, ceremony passkeyCeremony, origin string) map[string]any {
	t.Helper()
	options := ceremony.Options.PublicKey
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	require.NoError(t, err)
	p.key, p.id, p.userHandle = key, []byte("console-passkey"), options.User.ID
	point, err := key.PublicKey.Bytes()
	require.NoError(t, err)
	cose, err := webauthncbor.Marshal(map[int]any{1: 2, 3: -7, -1: 1, -2: point[1:33], -3: point[33:]})
	require.NoError(t, err)
	attested := binary.BigEndian.AppendUint16(make([]byte, 16), uint16(len(p.id)))
	attested = append(append(attested, p.id...), cose...)
	attestation, err := webauthncbor.Marshal(map[string]any{
		"fmt": "none", "attStmt": map[string]any{}, "authData": authenticatorData(options.RP.ID, 0x45, attested),
	})
	require.NoError(t, err)
	return map[string]any{
		"id": base64URL(p.id), "rawId": base64URL(p.id), "type": "public-key",
		"response": map[string]any{
			"clientDataJSON":    base64URL(clientData(t, "webauthn.create", options.Challenge, origin)),
			"attestationObject": base64URL(attestation),
		},
	}
}

func (p *softwarePasskey) answer(t *testing.T, ceremony passkeyCeremony) map[string]any {
	t.Helper()
	client := clientData(t, "webauthn.get", ceremony.Options.PublicKey.Challenge, testConsoleOrigin)
	flags := byte(0x05)
	if p.skipsUserCheck {
		flags = 0x01
	}
	authenticator := authenticatorData("admin.example.net", flags, nil)
	clientHash := sha256.Sum256(client)
	digest := sha256.Sum256(append(bytes.Clone(authenticator), clientHash[:]...))
	signature, err := ecdsa.SignASN1(rand.Reader, p.key, digest[:])
	require.NoError(t, err)
	return map[string]any{
		"id": base64URL(p.id), "rawId": base64URL(p.id), "type": "public-key",
		"response": map[string]any{
			"clientDataJSON":    base64URL(client),
			"authenticatorData": base64URL(authenticator),
			"signature":         base64URL(signature),
			"userHandle":        p.userHandle,
		},
	}
}

type consoleTestServer struct {
	db    *bun.DB
	echo  *echo.Echo
	auth  *auth.Service
	token string // the session requests are sent with
}

func newConsoleTestServer(t *testing.T) consoleTestServer {
	t.Helper()
	db := testdb.New(t)
	authService := auth.NewService("test-secret")
	hash, err := authService.HashPassword(testPassword)
	require.NoError(t, err)
	_, err = db.NewInsert().Model(&models.User{
		ID: "user-1", Email: "user@example.com", PasswordHash: hash, IsAdmin: true, CreatedAt: time.Now().UTC(),
	}).Exec(t.Context())
	require.NoError(t, err)
	passkeys, err := mfa.NewService("PostMovo", mfa.RelyingPartyConfig{ID: "app.example.com", Origins: []string{testAppOrigin}})
	require.NoError(t, err)
	require.NoError(t, passkeys.AddConsole(testConsoleOrigin))

	e := echo.New()
	e.Use(AdminConsole(testConsoleOrigin))
	api := humaecho.NewV4WithGroup(e, e.Group("/api/v1"), huma.DefaultConfig("test", "1"))
	sessionService := sessions.NewService(db)
	authenticator := middleware.NewJWTAuthenticatorWithSessions(authService, sessionService)
	handler := NewAuthHandler(db, authService, authenticator, crypto.NewTokenEncryptor("test-key"), passkeys, false)
	handler.SetSessionService(sessionService)
	handler.SecurityStatus(api)
	handler.BeginPasskeyRegistration(api)
	handler.FinishPasskeyRegistration(api)
	handler.BeginPasskeySignIn(api)
	handler.FinishPasskeySignIn(api)
	handler.Login(api)
	handler.VerifyTOTPLogin(api)
	handler.VerifyRecoveryCodeLogin(api)
	handler.BeginPasskeyLogin(api)
	handler.FinishPasskeyLogin(api)
	NewOIDCHandler(newGoogleTestIdentity(t, db), handler, authenticator).registerPublicRoutes(api)
	NewInstanceAdminHandler(db, authenticator, authService, nil, testConsoleOrigin).RegisterRoutes(api)
	NewInstanceBackupHandler(db, authenticator, InstanceBackupConfig{StorageDriver: "s3"}).RegisterRoutes(e)

	server := consoleTestServer{db: db, echo: e, auth: authService}
	server.token = server.signIn(t, "/auth/login", map[string]any{"email": "user@example.com", "password": testPassword})
	return server
}

// newGoogleTestIdentity signs user-1 in through a Google that agrees to everything.
func newGoogleTestIdentity(t *testing.T, db *bun.DB) *identity.Service {
	t.Helper()
	google := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"user":{"id":"google-user","identities":[{"provider":"google","identity_data":{"sub":"google-1","email":"user@example.com","email_verified":true}}]}}`))
	}))
	t.Cleanup(google.Close)
	service := identity.NewService(db, crypto.NewTokenEncryptor("test-key"), identity.Config{
		PublicURL: testAppOrigin,
		Supabase:  identity.SupabaseConfig{URL: google.URL, PublishableKey: "test"},
		FirstParty: []identity.EnvironmentProviderConfig{{
			ID: identity.GoogleProviderID, Source: "first_party", Issuer: "https://accounts.google.com",
			ClientID: "supabase", Name: "Google",
		}},
	})
	require.NoError(t, service.SyncEnvironmentProvider(t.Context()))
	_, err := db.NewInsert().Model(&models.UserIdentity{
		ID: "identity-1", UserID: "user-1", ProviderID: identity.GoogleProviderID, Subject: "google-1",
		LinkedEmail: "user@example.com", CreatedAt: time.Now().UTC(),
	}).Exec(t.Context())
	require.NoError(t, err)
	return service
}

// signIn sends the last request of a sign-in and returns the session's token.
func (s consoleTestServer) signIn(t *testing.T, path string, body any) string {
	t.Helper()
	rec := s.send(t, http.MethodPost, path, body, true)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	return sessionToken(t, rec)
}

func sessionToken(t *testing.T, rec *httptest.ResponseRecorder) string {
	t.Helper()
	for _, cookie := range rec.Result().Cookies() {
		if cookie.Name == "openpost_session" {
			return cookie.Value
		}
	}
	require.Fail(t, "no session was created", rec.Body.String())
	return ""
}

// passwordStep gives the right password and returns what the second step needs.
func (s consoleTestServer) passwordStep(t *testing.T) string {
	t.Helper()
	rec := s.send(t, http.MethodPost, "/auth/login", map[string]any{"email": "user@example.com", "password": testPassword}, true)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	var body struct {
		MFAToken string `json:"mfa_token"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	require.NotEmpty(t, body.MFAToken)
	return body.MFAToken
}

func (s consoleTestServer) signInWithGoogle(t *testing.T) string {
	t.Helper()
	rec := s.send(t, http.MethodGet, "/auth/oidc/google/start", nil, false)
	authorize, err := url.Parse(rec.Header().Get("Location"))
	require.NoError(t, err)
	callback, err := url.Parse(authorize.Query().Get("redirect_to"))
	require.NoError(t, err)
	query := callback.Query()
	query.Set("code", "google-code")
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, callback.Path+"?"+query.Encode(), nil)
	for _, cookie := range rec.Result().Cookies() {
		req.AddCookie(cookie)
	}
	rec = httptest.NewRecorder()
	s.echo.ServeHTTP(rec, req)
	return sessionToken(t, rec)
}

func (s consoleTestServer) send(t *testing.T, method, path string, body any, console bool) *httptest.ResponseRecorder {
	t.Helper()
	raw, err := json.Marshal(body)
	require.NoError(t, err)
	req := httptest.NewRequestWithContext(t.Context(), method, "/api/v1"+path, bytes.NewReader(raw))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+s.token)
	if console {
		req.Header.Set(consoleOriginHeader, testConsoleOrigin)
	}
	rec := httptest.NewRecorder()
	s.echo.ServeHTTP(rec, req)
	return rec
}

func (s consoleTestServer) begin(t *testing.T, path string, body any, console bool) passkeyCeremony {
	t.Helper()
	rec := s.send(t, http.MethodPost, path, body, console)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	var ceremony passkeyCeremony
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &ceremony))
	return ceremony
}

func (s consoleTestServer) addConsolePasskey(t *testing.T) *softwarePasskey {
	t.Helper()
	ceremony := s.begin(t, "/auth/security/passkeys/begin", map[string]any{"name": "Laptop", "current_password": testPassword}, true)
	require.Equal(t, "admin.example.net", ceremony.Options.PublicKey.RP.ID)
	require.Equal(t, "required", ceremony.Options.PublicKey.AuthenticatorSelection.ResidentKey)
	require.Equal(t, "required", ceremony.Options.PublicKey.AuthenticatorSelection.UserVerification)
	passkey := &softwarePasskey{}
	rec := s.send(t, http.MethodPost, "/auth/security/passkeys/finish", map[string]any{
		"challenge_id": ceremony.ChallengeID, "name": "Laptop", "credential": passkey.create(t, ceremony, testConsoleOrigin),
	}, true)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	return passkey
}

func TestConsolePasskeySignsInWithoutAPassword(t *testing.T) {
	t.Parallel()
	server := newConsoleTestServer(t)
	passkey := server.addConsolePasskey(t)

	ceremony := server.begin(t, "/auth/passkey/options", map[string]any{}, true)
	require.Equal(t, "admin.example.net", ceremony.Options.PublicKey.RPID)
	require.Equal(t, "required", ceremony.Options.PublicKey.UserVerification)
	answer := map[string]any{
		"challenge_id": ceremony.ChallengeID,
		"credential":   passkey.answer(t, ceremony),
	}
	rec := server.send(t, http.MethodPost, "/auth/passkey/verify", answer, true)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.Contains(t, rec.Body.String(), `"user@example.com"`)
	require.Contains(t, rec.Header().Get("Set-Cookie"), "openpost_session=")

	// The same answer opens nothing a second time.
	rec = server.send(t, http.MethodPost, "/auth/passkey/verify", answer, true)
	require.Equal(t, http.StatusUnauthorized, rec.Code, rec.Body.String())
}

func TestPasskeySignInRefusesAnotherSitesPasskey(t *testing.T) {
	t.Parallel()
	server := newConsoleTestServer(t)
	passkey := server.addConsolePasskey(t)

	// A request from the app itself asks for the app's passkeys.
	ceremony := server.begin(t, "/auth/passkey/options", map[string]any{}, false)
	require.Equal(t, "app.example.com", ceremony.Options.PublicKey.RPID)
	rec := server.send(t, http.MethodPost, "/auth/passkey/verify", map[string]any{
		"challenge_id": ceremony.ChallengeID,
		"credential":   passkey.answer(t, ceremony),
	}, true)
	require.Equal(t, http.StatusUnauthorized, rec.Code, rec.Body.String())

	// An invented challenge is no request of ours.
	rec = server.send(t, http.MethodPost, "/auth/passkey/verify", map[string]any{
		"challenge_id": "bm90LW91cnM", "credential": passkey.answer(t, ceremony),
	}, true)
	require.Equal(t, http.StatusUnauthorized, rec.Code, rec.Body.String())
}

func TestPasskeySignInNeedsTheDeviceToConfirmThePerson(t *testing.T) {
	t.Parallel()
	server := newConsoleTestServer(t)
	passkey := server.addConsolePasskey(t)
	signIn := func() int {
		ceremony := server.begin(t, "/auth/passkey/options", map[string]any{}, true)
		return server.send(t, http.MethodPost, "/auth/passkey/verify", map[string]any{
			"challenge_id": ceremony.ChallengeID,
			"credential":   passkey.answer(t, ceremony),
		}, true).Code
	}

	passkey.skipsUserCheck = true
	require.Equal(t, http.StatusUnauthorized, signIn())
	passkey.skipsUserCheck = false
	require.Equal(t, http.StatusOK, signIn())
}

func TestAConsolePasskeyMakesThePasswordNotEnough(t *testing.T) {
	t.Parallel()
	server := newConsoleTestServer(t)
	password := map[string]any{"email": "user@example.com", "password": testPassword}

	rec := server.send(t, http.MethodPost, "/auth/login", password, false)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.NotEmpty(t, rec.Header().Get("Set-Cookie"))

	server.addConsolePasskey(t)
	// On the app too: a session from there would open the console as well.
	rec = server.send(t, http.MethodPost, "/auth/login", password, false)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.Empty(t, rec.Header().Get("Set-Cookie"))
	require.Contains(t, rec.Body.String(), `"mfa_methods":["passkey"]`)
}

func TestAdminAPIAsksEverySessionForItsSecondStep(t *testing.T) {
	t.Parallel()
	server := newConsoleTestServer(t)
	open := func(t *testing.T, token, path string) *httptest.ResponseRecorder {
		t.Helper()
		server.token = token
		return server.send(t, http.MethodGet, path, nil, true)
	}
	passwordOnly := server.token
	rec := open(t, passwordOnly, "/admin/overview")
	require.Equal(t, http.StatusForbidden, rec.Code, rec.Body.String())
	require.Contains(t, rec.Body.String(), "Turn on two-step verification")

	// The account gets a passkey, an authenticator app and recovery codes.
	passkey := server.addConsolePasskey(t)
	key, err := totp.Generate(totp.GenerateOpts{Issuer: "PostMovo", AccountName: "user@example.com"})
	require.NoError(t, err)
	secret, err := crypto.NewTokenEncryptor("test-key").Encrypt(key.Secret())
	require.NoError(t, err)
	_, err = server.db.NewUpdate().Model((*models.User)(nil)).
		Set("totp_secret_encrypted = ?", secret).Set("totp_enabled_at = ?", time.Now().UTC()).
		Where("id = 'user-1'").Exec(t.Context())
	require.NoError(t, err)
	recovery := mfarecovery.NewService(server.db)
	codes, err := recovery.Generate()
	require.NoError(t, err)
	require.NoError(t, recovery.ReplaceWithDB(t.Context(), server.db, "user-1", codes, time.Now().UTC()))

	stored, err := sessions.NewService(server.db).CreateSession(t.Context(), sessions.CreateInput{
		UserID: "user-1", ExpiresAt: time.Now().UTC().Add(time.Hour),
	})
	require.NoError(t, err)
	unmarked, err := server.auth.GenerateTokenWithSession("user-1", "user@example.com", stored.ID, stored.ExpiresAt)
	require.NoError(t, err)
	for name, token := range map[string]string{
		"password, before the second step existed": passwordOnly,
		"Google":          server.signInWithGoogle(t),
		"earlier sign-in": unmarked,
	} {
		t.Run(name, func(t *testing.T) {
			for _, path := range []string{"/admin/overview", "/admin/backup"} {
				rec := open(t, token, path)
				require.Equal(t, http.StatusForbidden, rec.Code, "%s: %s", path, rec.Body.String())
				require.Contains(t, rec.Body.String(), "Sign in again")
			}
			// Everything but the admin API stays open to it.
			rec := open(t, token, "/auth/security")
			require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		})
	}

	code, err := totp.GenerateCode(key.Secret(), time.Now().UTC())
	require.NoError(t, err)
	alone := server.begin(t, "/auth/passkey/options", map[string]any{}, true)
	second := server.begin(t, "/auth/login/passkey/options", map[string]any{"mfa_token": server.passwordStep(t)}, true)
	for name, token := range map[string]string{
		"passkey": server.signIn(t, "/auth/passkey/verify", map[string]any{
			"challenge_id": alone.ChallengeID, "credential": passkey.answer(t, alone),
		}),
		"password and passkey": server.signIn(t, "/auth/login/passkey/verify", map[string]any{
			"challenge_id": second.ChallengeID, "credential": passkey.answer(t, second),
		}),
		"password and authenticator app": server.signIn(t, "/auth/login/totp", map[string]any{
			"mfa_token": server.passwordStep(t), "code": code,
		}),
		"password and recovery code": server.signIn(t, "/auth/login/recovery-code", map[string]any{
			"mfa_token": server.passwordStep(t), "code": codes.Codes[0],
		}),
	} {
		t.Run(name, func(t *testing.T) {
			for _, path := range []string{"/admin/overview", "/admin/backup"} {
				rec := open(t, token, path)
				require.Equal(t, http.StatusOK, rec.Code, "%s: %s", path, rec.Body.String())
			}
		})
	}
}
