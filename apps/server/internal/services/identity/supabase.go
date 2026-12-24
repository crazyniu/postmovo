package identity

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/openpost/backend/internal/models"
	"golang.org/x/oauth2"
)

// SupabaseConfig sends first-party sign-in with Google and Apple through a
// Supabase project. Supabase runs the exchange; PostMovo keeps its own users, sessions
// and workspace permissions, and drops the Supabase tokens after reading the
// identity.
type SupabaseConfig struct {
	URL            string
	PublishableKey string
}

const maxSupabaseResponseBytes = 1 << 20

// appleRelaySuffix ends the address Apple makes for someone who hides theirs.
const appleRelaySuffix = "@privaterelay.appleid.com"

func (s *Service) usesSupabase(provider models.IdentityProvider) bool {
	return (provider.ID == GoogleProviderID || provider.ID == AppleProviderID) &&
		provider.Source == "first_party" && s.config.Supabase.URL != ""
}

func (s *Service) supabaseAuthURL(path string) string {
	return s.config.Supabase.URL + "/auth/v1/" + path
}

// supabaseAuthorizationURL starts Supabase's PKCE flow. Supabase owns the
// OAuth state it exchanges with the provider, so PostMovo's state travels in the
// redirect URL, which Supabase returns with the code added.
//
// Confirming a sensitive action takes the same round trip. Supabase does not
// report when the person last signed in to Google or Apple, so the proof is that this
// browser can choose the linked account again: a stolen PostMovo session
// alone cannot. Refusing it instead left accounts without a password no way to
// change their email, add a passkey or delete themselves.
func (s *Service) supabaseAuthorizationURL(providerID, state, verifier string) string {
	query := url.Values{
		"provider":              {providerID},
		"redirect_to":           {s.callbackURL(providerID) + "?" + url.Values{"state": {state}}.Encode()},
		"code_challenge":        {oauth2.S256ChallengeFromVerifier(verifier)},
		"code_challenge_method": {"s256"},
	}
	// Supabase passes this on. Apple always asks and does not know it.
	if providerID == GoogleProviderID {
		query.Set("prompt", "select_account")
	}
	return s.supabaseAuthURL("authorize") + "?" + query.Encode()
}

type supabaseTokenResponse struct {
	User struct {
		Identities []struct {
			Provider     string `json:"provider"`
			IdentityData struct {
				Subject       string `json:"sub"`
				Email         string `json:"email"`
				EmailVerified bool   `json:"email_verified"`
				FullName      string `json:"full_name"`
				Name          string `json:"name"`
				AvatarURL     string `json:"avatar_url"`
			} `json:"identity_data"`
		} `json:"identities"`
	} `json:"user"`
}

func (s *Service) verifySupabaseCode(
	ctx context.Context,
	provider models.IdentityProvider,
	request *models.OIDCAuthRequest,
	code string,
) (VerifiedIdentity, error) {
	verifier, err := s.encryptor.Decrypt(request.PKCEVerifierEnc)
	if err != nil || verifier == "" {
		return VerifiedIdentity{}, ErrInvalidAuthRequest
	}
	response, err := s.exchangeSupabaseCode(ctx, provider.ID, strings.TrimSpace(code), verifier)
	if err != nil {
		return VerifiedIdentity{}, err
	}
	// Read the provider's identity, never the Supabase user: its subject is the
	// account ID the provider gives, the one direct Google sign-in stored and
	// the phone app gets from Apple, and the user's own email can come from
	// another sign-in method.
	for _, linked := range response.User.Identities {
		if linked.Provider != provider.ID {
			continue
		}
		data := linked.IdentityData
		verified := VerifiedIdentity{
			Subject:       strings.TrimSpace(data.Subject),
			Email:         strings.ToLower(strings.TrimSpace(data.Email)),
			EmailVerified: data.EmailVerified,
			Name:          data.FullName,
			Picture:       data.AvatarURL,
		}
		if verified.Name == "" {
			verified.Name = data.Name
		}
		if verified.Subject == "" {
			return VerifiedIdentity{}, errors.New("supabase identity subject is missing")
		}
		if verified.Email == "" || !verified.EmailVerified {
			return VerifiedIdentity{}, ErrVerifiedEmailRequired
		}
		return verified, nil
	}
	return VerifiedIdentity{}, fmt.Errorf("supabase returned no %s identity", provider.ID)
}

func (s *Service) exchangeSupabaseCode(ctx context.Context, providerID, code, verifier string) (*supabaseTokenResponse, error) {
	body, err := json.Marshal(map[string]string{"auth_code": code, "code_verifier": verifier})
	if err != nil {
		return nil, err
	}
	request, err := http.NewRequestWithContext(
		ctx, http.MethodPost, s.supabaseAuthURL("token")+"?grant_type=pkce", bytes.NewReader(body),
	)
	if err != nil {
		return nil, err
	}
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("apikey", s.config.Supabase.PublishableKey)
	response, err := s.supabaseHTTPClient(providerID).Do(request)
	if err != nil {
		return nil, fmt.Errorf("supabase code exchange failed: %w", err)
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusOK {
		// The body is left out: it can repeat request values.
		return nil, fmt.Errorf("supabase code exchange failed with status %d", response.StatusCode)
	}
	var decoded supabaseTokenResponse
	if err := json.NewDecoder(io.LimitReader(response.Body, maxSupabaseResponseBytes)).Decode(&decoded); err != nil {
		return nil, fmt.Errorf("decode supabase token response: %w", err)
	}
	return &decoded, nil
}

func (s *Service) supabaseHTTPClient(providerID string) *http.Client {
	s.mu.Lock()
	defer s.mu.Unlock()
	if client := s.httpClients[providerID]; client != nil {
		return client
	}
	return &http.Client{Timeout: 10 * time.Second}
}
