package identity

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/openpost/backend/internal/models"
	servicecrypto "github.com/openpost/backend/internal/services/crypto"
	"github.com/openpost/backend/internal/services/signups"
	"github.com/openpost/backend/internal/testdb"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/bun"
	"golang.org/x/oauth2"
)

const supabaseGoogleIdentity = `{"provider":"google","identity_data":{"sub":"google-account-1","email":"Person@Example.com","email_verified":true,"full_name":"Google Person","avatar_url":"https://example.com/a.png"}}`

type fakeSupabase struct {
	server     *httptest.Server
	challenge  string
	identities string
	exchanges  int
}

func newSupabaseTestService(t *testing.T) (*Service, *bun.DB, *fakeSupabase) {
	t.Helper()
	fake := &fakeSupabase{identities: supabaseGoogleIdentity}
	fake.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fake.exchanges++
		var body map[string]string
		assert.NoError(t, json.NewDecoder(r.Body).Decode(&body))
		if r.Method != http.MethodPost || r.URL.RequestURI() != "/auth/v1/token?grant_type=pkce" ||
			r.Header.Get("apikey") != "sb_publishable_test" || body["auth_code"] != "supabase-code" ||
			oauth2.S256ChallengeFromVerifier(body["code_verifier"]) != fake.challenge {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"access_token":"unused","user":{"id":"supabase-user","email":"other@example.com","identities":[` + fake.identities + `]}}`))
	}))
	t.Cleanup(fake.server.Close)
	db := testdb.New(t)
	service := NewService(db, servicecrypto.NewTokenEncryptor("identity-test-key"), Config{
		PublicURL: "https://app.example",
		Supabase:  SupabaseConfig{URL: fake.server.URL + "/", PublishableKey: " sb_publishable_test "},
		FirstParty: []EnvironmentProviderConfig{{
			ID: GoogleProviderID, Source: "first_party", Issuer: "https://accounts.google.com",
			ClientID: "supabase", Name: "Google", JITEnabled: true,
		}, {
			ID: AppleProviderID, Source: "first_party", Issuer: "https://appleid.apple.com",
			ClientID: "supabase", Name: "Apple", JITEnabled: true,
		}},
	})
	require.NoError(t, service.SyncEnvironmentProvider(context.Background()))
	return service, db, fake
}

func beginSupabase(t *testing.T, service *Service, fake *fakeSupabase, input BeginInput) (*BeginResult, string) {
	t.Helper()
	input.ProviderID, input.ReturnPath = GoogleProviderID, "/publish"
	result, err := service.Begin(context.Background(), input)
	require.NoError(t, err)
	authorize, err := url.Parse(result.AuthorizationURL)
	require.NoError(t, err)
	require.Equal(t, "/auth/v1/authorize", authorize.Path)
	query := authorize.Query()
	require.Equal(t, "google", query.Get("provider"))
	require.Equal(t, "s256", query.Get("code_challenge_method"))
	fake.challenge = query.Get("code_challenge")
	redirect, err := url.Parse(query.Get("redirect_to"))
	require.NoError(t, err)
	require.Equal(t, "https://app.example/api/v1/auth/oidc/google/callback", redirect.Scheme+"://"+redirect.Host+redirect.Path)
	require.NotEmpty(t, redirect.Query().Get("state"))
	return result, redirect.Query().Get("state")
}

func TestSupabaseGoogleLoginKeepsTheAccountLinkedByDirectGoogleSignIn(t *testing.T) {
	t.Parallel()
	service, db, fake := newSupabaseTestService(t)
	ctx := context.Background()
	existing, err := service.createJITUser(ctx, models.IdentityProvider{
		ID: GoogleProviderID, Source: "environment", Issuer: "https://accounts.google.com", JITEnabled: true,
	}, VerifiedIdentity{Subject: "google-account-1", Email: "person@example.com", EmailVerified: true, Name: "Before"}, signups.Origin{})
	require.NoError(t, err)

	result, state := beginSupabase(t, service, fake, BeginInput{Intent: models.OIDCIntentLogin})
	completion, err := service.Complete(ctx, GoogleProviderID, state, "supabase-code", result.BrowserBinding)
	require.NoError(t, err)
	require.False(t, completion.NewUser)
	require.Equal(t, existing.ID, completion.User.ID)
	require.Equal(t, "/publish", completion.Request.ReturnPath)
	require.Equal(t, 1, fake.exchanges)

	var linked models.UserIdentity
	require.NoError(t, db.NewSelect().Model(&linked).Where("user_id = ?", existing.ID).Scan(ctx))
	require.Equal(t, "person@example.com", linked.LinkedEmail)
	require.Equal(t, "Google Person", linked.LinkedName)

	_, err = service.Complete(ctx, GoogleProviderID, state, "supabase-code", result.BrowserBinding)
	require.ErrorIs(t, err, ErrInvalidAuthRequest)
	require.Equal(t, 1, fake.exchanges)
}

func TestSupabaseGoogleLoginRejectsUnsafeResults(t *testing.T) {
	t.Parallel()
	service, _, fake := newSupabaseTestService(t)
	ctx := context.Background()

	_, state := beginSupabase(t, service, fake, BeginInput{Intent: models.OIDCIntentLogin})
	_, err := service.Complete(ctx, GoogleProviderID, state, "supabase-code", "another-browser")
	require.ErrorIs(t, err, ErrBrowserBinding)
	require.Zero(t, fake.exchanges)

	fake.identities = `{"provider":"google","identity_data":{"sub":"google-account-2","email":"a@example.com","email_verified":false}}`
	result, state := beginSupabase(t, service, fake, BeginInput{Intent: models.OIDCIntentLogin})
	_, err = service.Complete(ctx, GoogleProviderID, state, "supabase-code", result.BrowserBinding)
	require.ErrorIs(t, err, ErrVerifiedEmailRequired)

	fake.identities = `{"provider":"email","identity_data":{"sub":"supabase-user","email":"a@example.com","email_verified":true}}`
	result, state = beginSupabase(t, service, fake, BeginInput{Intent: models.OIDCIntentLogin})
	_, err = service.Complete(ctx, GoogleProviderID, state, "supabase-code", result.BrowserBinding)
	require.ErrorContains(t, err, "no google identity")
}

func TestSupabaseGoogleConfirmsASensitiveActionForTheLinkedAccountOnly(t *testing.T) {
	t.Parallel()
	service, db, fake := newSupabaseTestService(t)
	ctx := context.Background()
	result, state := beginSupabase(t, service, fake, BeginInput{Intent: models.OIDCIntentLogin})
	signedIn, err := service.Complete(ctx, GoogleProviderID, state, "supabase-code", result.BrowserBinding)
	require.NoError(t, err)
	now := time.Now().UTC()
	_, err = db.NewInsert().Model(&models.UserSession{
		ID: "session", UserID: signedIn.User.ID, ExpiresAt: now.Add(time.Hour), LastUsedAt: now, CreatedAt: now,
	}).Exec(ctx)
	require.NoError(t, err)
	confirm := BeginInput{
		Intent: models.OIDCIntentReauth, UserID: signedIn.User.ID, SessionID: "session", ReauthAction: "account.delete",
	}

	result, state = beginSupabase(t, service, fake, confirm)
	confirmed, err := service.Complete(ctx, GoogleProviderID, state, "supabase-code", result.BrowserBinding)
	require.NoError(t, err)
	require.NotEmpty(t, confirmed.ReauthGrant)
	require.ErrorIs(t, service.ConsumeReauthGrant(ctx, confirmed.ReauthGrant, signedIn.User.ID, "session", "account.export"), ErrInvalidReauthGrant)
	require.NoError(t, service.ConsumeReauthGrant(ctx, confirmed.ReauthGrant, signedIn.User.ID, "session", "account.delete"))

	// Another Google account chosen in the same browser confirms nothing.
	fake.identities = `{"provider":"google","identity_data":{"sub":"google-account-2","email":"b@example.com","email_verified":true}}`
	result, state = beginSupabase(t, service, fake, confirm)
	_, err = service.Complete(ctx, GoogleProviderID, state, "supabase-code", result.BrowserBinding)
	require.ErrorIs(t, err, ErrIdentityCollision)
}

func TestSupabaseAppleMakesAnAccountOnceAndNeverBySurprise(t *testing.T) {
	t.Parallel()
	service, db, fake := newSupabaseTestService(t)
	ctx := context.Background()
	fake.identities = `{"provider":"apple","identity_data":{"sub":"001234.apple.5678","email":"x7k2@privaterelay.appleid.com","email_verified":true}}`
	signIn := func(intent string, origin signups.Origin) (*Completion, error) {
		t.Helper()
		begun, err := service.Begin(ctx, BeginInput{ProviderID: AppleProviderID, Intent: intent, Origin: origin})
		require.NoError(t, err)
		authorize, err := url.Parse(begun.AuthorizationURL)
		require.NoError(t, err)
		require.Equal(t, "apple", authorize.Query().Get("provider"))
		require.False(t, authorize.Query().Has("prompt"), "Apple does not know Google's prompt")
		fake.challenge = authorize.Query().Get("code_challenge")
		redirect, err := url.Parse(authorize.Query().Get("redirect_to"))
		require.NoError(t, err)
		return service.Complete(ctx, AppleProviderID, redirect.Query().Get("state"), "supabase-code", begun.BrowserBinding)
	}

	// Signing in with a hidden address must not make a second, empty account.
	_, err := signIn(models.OIDCIntentLogin, signups.Origin{})
	require.ErrorIs(t, err, ErrHiddenEmailUnknown)
	people, err := db.NewSelect().Model((*models.User)(nil)).Count(ctx)
	require.NoError(t, err)
	require.Zero(t, people)

	made, err := signIn(models.OIDCIntentSignup, signups.Origin{Reported: true, Referrer: "www.google.com", Country: "TW"})
	require.NoError(t, err)
	require.True(t, made.NewUser)
	var row models.UserSignUp
	require.NoError(t, db.NewSelect().Model(&row).Where("user_id = ?", made.User.ID).Scan(ctx))
	require.Equal(t, []string{"web", "apple", "google", "TW"}, []string{row.Surface, row.Method, *row.Source, row.Country})

	// The same Apple Account opens the same PostMovo account from then on.
	again, err := signIn(models.OIDCIntentLogin, signups.Origin{Reported: true, Referrer: "bing.com"})
	require.NoError(t, err)
	require.False(t, again.NewUser)
	require.Equal(t, made.User.ID, again.User.ID)
	require.NoError(t, db.NewSelect().Model(&row).Where("user_id = ?", made.User.ID).Scan(ctx))
	require.Equal(t, "google", *row.Source, "a later visit changes nothing")
}
