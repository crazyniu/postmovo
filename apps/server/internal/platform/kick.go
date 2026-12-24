package platform

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"

	"github.com/openpost/backend/internal/providerlimits"
)

// KickAdapter posts messages to the streamer's own Kick chat.
type KickAdapter struct {
	oauthNetworkApp
	apiURL string
}

func NewKickAdapter(clientID, clientSecret, redirectURI string) *KickAdapter {
	return &KickAdapter{
		oauthNetworkApp: oauthNetworkApp{
			name: providerKick, clientID: clientID, clientSecret: clientSecret, redirectURI: redirectURI,
			authorizeURL: "https://id.kick.com/oauth/authorize", tokenURL: "https://id.kick.com/oauth/token",
			scopes: []string{"user:read", "chat:write", "moderation:chat_message:manage"},
		},
		apiURL: "https://api.kick.com/public/v1",
	}
}

// GenerateAuthURL is empty because Kick refuses a sign-in without PKCE.
func (*KickAdapter) GenerateAuthURL(string) (string, map[string]string) { return "", nil }

func (k *KickAdapter) PKCEAuthorizationURL(state, codeVerifier string) string {
	challenge := sha256.Sum256([]byte(codeVerifier))
	return k.authorizationURL(state, url.Values{
		"code_challenge":        {base64.RawURLEncoding.EncodeToString(challenge[:])},
		"code_challenge_method": {"S256"},
	})
}

func (k *KickAdapter) ExchangeCode(ctx context.Context, code string, extra map[string]string) (*TokenResult, error) {
	if extra["code_verifier"] == "" {
		return nil, errors.New("kick token exchange requires a PKCE verifier")
	}
	return k.oauthNetworkApp.ExchangeCode(ctx, code, extra)
}

func (k *KickAdapter) GetProfile(ctx context.Context, token string) (*UserProfile, error) {
	body, err := DoRequest(ctx, http.MethodGet, k.apiURL+"/users", nil, bearerHeaders(token))
	if err != nil {
		return nil, fmt.Errorf("kick profile: %w", err)
	}
	var response struct {
		Data []struct {
			UserID         int64  `json:"user_id"`
			Name           string `json:"name"`
			ProfilePicture string `json:"profile_picture"`
		} `json:"data"`
	}
	if json.Unmarshal(body, &response) != nil || len(response.Data) == 0 || response.Data[0].UserID <= 0 {
		return nil, errors.New("kick returned no profile")
	}
	user := response.Data[0]
	return oauthProfile(strconv.FormatInt(user.UserID, 10), user.Name, user.Name, user.ProfilePicture)
}

func (k *KickAdapter) RefreshAccountMetadata(ctx context.Context, token string, _ AccountMetadataRequest) (*UserProfile, error) {
	return k.GetProfile(ctx, token)
}

func (k *KickAdapter) Publish(ctx context.Context, token, accountID string, req *PublishRequest) (PublishResult, error) {
	text, err := chatText("Kick", req)
	if err != nil {
		return PublishResult{}, err
	}
	if len(text) > providerlimits.KickTextBytes {
		return PublishResult{}, fmt.Errorf("a Kick chat message has at most %d bytes", providerlimits.KickTextBytes)
	}
	channel, err := strconv.ParseInt(accountID, 10, 64)
	if err != nil {
		return PublishResult{}, errors.New("this Kick channel is invalid; connect it again")
	}
	return executePublishWrite(req, "send_chat_message", func() (string, error) {
		body, err := DoJSON(ctx, http.MethodPost, k.apiURL+"/chat", map[string]any{
			"type": "user", "broadcaster_user_id": channel, "content": text,
		}, bearerHeaders(token))
		if err != nil {
			return "", fmt.Errorf("kick chat message: %w", err)
		}
		var response struct {
			Data struct {
				IsSent    *bool  `json:"is_sent"`
				MessageID string `json:"message_id"`
			} `json:"data"`
		}
		if json.Unmarshal(body, &response) != nil || response.Data.IsSent == nil {
			return "", errors.New("kick returned no chat message")
		}
		if !*response.Data.IsSent {
			return "", fmt.Errorf("kick did not show the message in chat: %w", &HTTPError{StatusCode: http.StatusUnprocessableEntity, Code: "kick:message_dropped"})
		}
		if response.Data.MessageID == "" {
			return "", errors.New("kick returned no chat message")
		}
		return response.Data.MessageID, nil
	})
}

func (k *KickAdapter) DeletePublishedPost(ctx context.Context, token, _ string, externalID string) error {
	_, err := DoRequest(ctx, http.MethodDelete, k.apiURL+"/chat/"+url.PathEscape(externalID), nil, bearerHeaders(token))
	return deletedOrGone(providerKick, err)
}
