package platform

// PostMovo fork: what Tumblr, Twitch, Kick and Dribbble share. All four sign
// in through an ordinary OAuth 2.0 redirect to one registered app.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/openpost/backend/internal/textutil"
)

// PKCEAuthorizer is an adapter whose sign-in needs a PKCE verifier. The
// caller keeps the verifier encrypted in the one-time OAuth state and hands it
// back to ExchangeCode as extra["code_verifier"].
type PKCEAuthorizer interface {
	Adapter
	PKCEAuthorizationURL(state, codeVerifier string) string
}

// oauthNetworkApp is one registered app and its two OAuth endpoints. Embedding
// it gives an adapter the whole sign-in.
type oauthNetworkApp struct {
	name         string
	clientID     string
	clientSecret string
	redirectURI  string
	authorizeURL string
	tokenURL     string
	scopes       []string
}

func (a oauthNetworkApp) AuthorizationGrantDescriptor() AuthorizationGrantDescriptor {
	return AuthorizationGrantDescriptor{
		ProjectID:     a.clientID,
		ExecutionMode: "oauth2",
		Evidence:      map[string]string{"protocol": "oauth2", "exchange": "authorization_code"},
	}
}

func (a oauthNetworkApp) authorizationURL(state string, extra url.Values) string {
	query := url.Values{
		oauthParamClientID:    {a.clientID},
		oauthParamRedirectURI: {a.redirectURI},
		"response_type":       {oauthResponseType},
		"scope":               {strings.Join(a.scopes, " ")},
		"state":               {state},
	}
	for key, values := range extra {
		query[key] = values
	}
	return a.authorizeURL + "?" + query.Encode()
}

func (a oauthNetworkApp) GenerateAuthURL(state string) (string, map[string]string) {
	return a.authorizationURL(state, nil), nil
}

func (a oauthNetworkApp) ExchangeCode(ctx context.Context, code string, extra map[string]string) (*TokenResult, error) {
	if strings.TrimSpace(code) == "" {
		return nil, fmt.Errorf("%s token exchange requires an authorization code", a.name)
	}
	values := map[string]string{
		grantType:             oauthGrantAuthCode,
		oauthParamCode:        code,
		oauthParamRedirectURI: a.redirectURI,
	}
	if verifier := extra["code_verifier"]; verifier != "" {
		values["code_verifier"] = verifier
	}
	return a.token(ctx, values, "token exchange")
}

func (oauthNetworkApp) RefreshCapability() RefreshCapability {
	return RefreshCapability{Supported: true, CredentialSource: RefreshCredentialRefreshToken}
}

func (a oauthNetworkApp) RefreshToken(ctx context.Context, input RefreshTokenInput) (*TokenResult, error) {
	if strings.TrimSpace(input.RefreshToken) == "" {
		return nil, fmt.Errorf("%s refresh requires a refresh token", a.name)
	}
	return a.token(ctx, map[string]string{
		grantType:                             oauthGrantRefresh,
		string(RefreshCredentialRefreshToken): input.RefreshToken,
	}, "token refresh")
}

func (a oauthNetworkApp) token(ctx context.Context, values map[string]string, step string) (*TokenResult, error) {
	values[oauthParamClientID] = a.clientID
	values[oauthParamClientSecret] = a.clientSecret
	body, err := DoFormURLEncoded(ctx, http.MethodPost, a.tokenURL, values, nil)
	if err != nil {
		return nil, fmt.Errorf("%s %s: %w", a.name, step, err)
	}
	var response struct {
		AccessToken  string      `json:"access_token"`
		RefreshToken string      `json:"refresh_token"`
		ExpiresIn    json.Number `json:"expires_in"`
		TokenType    string      `json:"token_type"`
		// Twitch lists scopes as an array, the others as one string.
		Scope json.RawMessage `json:"scope"`
	}
	if json.Unmarshal(body, &response) != nil || strings.TrimSpace(response.AccessToken) == "" {
		return nil, fmt.Errorf("%s %s returned no access token", a.name, step)
	}
	expires, _ := response.ExpiresIn.Int64()
	return &TokenResult{
		AccessToken:  response.AccessToken,
		RefreshToken: response.RefreshToken,
		ExpiresIn:    int(expires),
		TokenType:    tokenTypeBearer,
		Extra:        map[string]string{"scope": oauthScopeText(response.Scope)},
	}, nil
}

func requireOAuthApp(app AppConfig) error {
	if strings.TrimSpace(app.ClientID) == "" || strings.TrimSpace(app.ClientSecret) == "" || strings.TrimSpace(app.RedirectURI) == "" {
		return fmt.Errorf("%s provider app requires client_id, client_secret, and redirect_uri", app.Provider)
	}
	return nil
}

// UploadMedia is refused: these networks take files with the post or not at all.
func (a oauthNetworkApp) UploadMedia(context.Context, string, string, string, io.Reader) (string, error) {
	return "", fmt.Errorf("%s has no separate media upload", a.name)
}

func oauthScopeText(raw json.RawMessage) string {
	var list []string
	if json.Unmarshal(raw, &list) == nil {
		return strings.Join(list, " ")
	}
	var text string
	_ = json.Unmarshal(raw, &text)
	return text
}

// chatText is the message a chat network sends: the text alone, since neither
// Twitch nor Kick takes files from apps.
func chatText(network string, req *PublishRequest) (string, error) {
	if len(req.Media) > 0 || len(req.PlatformMediaIDs) > 0 {
		return "", fmt.Errorf("%s chat takes text only", network)
	}
	// Chat has one line; line breaks would be dropped and join words.
	text := strings.Join(strings.Fields(req.Content), " ")
	if text == "" {
		return "", fmt.Errorf("a %s chat message needs text", network)
	}
	return text, nil
}

// deletedOrGone treats a post the network no longer has as deleted and names
// a missing permission.
func deletedOrGone(network string, err error) error {
	var httpErr *HTTPError
	if errors.As(err, &httpErr) {
		switch httpErr.StatusCode {
		case http.StatusNotFound, http.StatusGone:
			return nil
		case http.StatusUnauthorized, http.StatusForbidden:
			return fmt.Errorf("%s delete post: %w", network, ErrPostDeletePermission)
		}
	}
	if err != nil {
		return fmt.Errorf("%s delete post: %w", network, err)
	}
	return nil
}

func oauthProfile(id, username, displayName, avatar string) (*UserProfile, error) {
	if id == "" || username == "" {
		return nil, errors.New("the network returned no profile")
	}
	return &UserProfile{ID: id, Username: username, DisplayName: textutil.FirstNonEmpty(displayName, username), AvatarURL: avatar}, nil
}
