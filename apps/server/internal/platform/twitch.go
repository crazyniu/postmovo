package platform

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"unicode/utf8"

	"github.com/openpost/backend/internal/providerlimits"
)

// TwitchAdapter posts messages and announcements to the streamer's own chat.
type TwitchAdapter struct {
	oauthNetworkApp
	apiURL string
}

const (
	twitchScopeChat         = "user:write:chat"
	twitchScopeAnnounce     = "moderator:manage:announcements"
	twitchScopeDelete       = "moderator:manage:chat_messages"
	twitchAnnouncementState = "send_announcement"
)

func NewTwitchAdapter(clientID, clientSecret, redirectURI string) *TwitchAdapter {
	return &TwitchAdapter{
		oauthNetworkApp: oauthNetworkApp{
			name: providerTwitch, clientID: clientID, clientSecret: clientSecret, redirectURI: redirectURI,
			authorizeURL: "https://id.twitch.tv/oauth2/authorize", tokenURL: "https://id.twitch.tv/oauth2/token",
			scopes: []string{twitchScopeChat, twitchScopeAnnounce, twitchScopeDelete},
		},
		apiURL: "https://api.twitch.tv/helix",
	}
}

// RevokeAuthorization ends the grant at Twitch.
func (t *TwitchAdapter) RevokeAuthorization(ctx context.Context, accessToken string) error {
	_, err := DoFormURLEncoded(ctx, http.MethodPost, "https://id.twitch.tv/oauth2/revoke", map[string]string{
		oauthParamClientID: t.clientID, "token": accessToken,
	}, nil)
	// Twitch answers 400 when the token is already invalid: nothing is left to revoke.
	var providerErr *HTTPError
	if errors.As(err, &providerErr) && providerErr.StatusCode == http.StatusBadRequest {
		return nil
	}
	return err
}

func (t *TwitchAdapter) call(ctx context.Context, token, method, path string, payload, out any) error {
	headers := bearerHeaders(token)
	headers["Client-Id"] = t.clientID
	var body io.Reader
	if payload != nil {
		encoded, err := json.Marshal(payload)
		if err != nil {
			return err
		}
		body = bytes.NewReader(encoded)
		headers[headerContentType] = contentTypeJSON
	}
	response, err := DoRequest(ctx, method, t.apiURL+path, body, headers)
	if err != nil || out == nil {
		return err
	}
	return json.Unmarshal(response, out)
}

func (t *TwitchAdapter) GetProfile(ctx context.Context, token string) (*UserProfile, error) {
	var response struct {
		Data []struct {
			ID              string `json:"id"`
			Login           string `json:"login"`
			DisplayName     string `json:"display_name"`
			ProfileImageURL string `json:"profile_image_url"`
		} `json:"data"`
	}
	if err := t.call(ctx, token, http.MethodGet, "/users", nil, &response); err != nil {
		return nil, fmt.Errorf("twitch profile: %w", err)
	}
	if len(response.Data) == 0 {
		return nil, errors.New("twitch returned no profile")
	}
	user := response.Data[0]
	return oauthProfile(user.ID, user.Login, user.DisplayName, user.ProfileImageURL)
}

func (t *TwitchAdapter) RefreshAccountMetadata(ctx context.Context, token string, _ AccountMetadataRequest) (*UserProfile, error) {
	return t.GetProfile(ctx, token)
}

func (t *TwitchAdapter) Publish(ctx context.Context, token, accountID string, req *PublishRequest) (PublishResult, error) {
	text, err := chatText("Twitch", req)
	if err != nil {
		return PublishResult{}, err
	}
	if utf8.RuneCountInString(text) > providerlimits.TwitchTextLimit {
		return PublishResult{}, fmt.Errorf("a Twitch chat message has at most %d characters", providerlimits.TwitchTextLimit)
	}
	if settingString(req.Settings, "message_type") == "announcement" {
		return t.announce(ctx, token, accountID, text, req)
	}
	return executePublishWrite(req, "send_chat_message", func() (string, error) {
		var response struct {
			Data []struct {
				MessageID  string `json:"message_id"`
				IsSent     bool   `json:"is_sent"`
				DropReason *struct {
					Code string `json:"code"`
				} `json:"drop_reason"`
			} `json:"data"`
		}
		payload := map[string]string{"broadcaster_id": accountID, "sender_id": accountID, "message": text}
		if err := t.call(ctx, token, http.MethodPost, "/chat/messages", payload, &response); err != nil {
			return "", fmt.Errorf("twitch chat message: %w", err)
		}
		if len(response.Data) == 0 {
			return "", errors.New("twitch returned no chat message")
		}
		// Twitch answers 200 when its filters drop a message.
		sent := response.Data[0]
		if !sent.IsSent || sent.MessageID == "" {
			reason := "message_dropped"
			if sent.DropReason != nil && sent.DropReason.Code != "" {
				reason = sent.DropReason.Code
			}
			return "", fmt.Errorf("twitch did not show the message in chat: %w", &HTTPError{StatusCode: http.StatusUnprocessableEntity, Code: "twitch:" + reason})
		}
		return sent.MessageID, nil
	})
}

// announce posts a highlighted announcement. Twitch returns no ID for it, so
// the post records the operation instead and can't be deleted from here.
func (t *TwitchAdapter) announce(ctx context.Context, token, accountID, text string, req *PublishRequest) (PublishResult, error) {
	return executePublishWrite(req, twitchAnnouncementState, func() (string, error) {
		query := url.Values{"broadcaster_id": {accountID}, "moderator_id": {accountID}}
		payload := map[string]string{"message": text}
		if color := settingString(req.Settings, "announcement_color"); color != "" {
			payload["color"] = color
		}
		if err := t.call(ctx, token, http.MethodPost, "/chat/announcements?"+query.Encode(), payload, nil); err != nil {
			return "", fmt.Errorf("twitch announcement: %w", err)
		}
		return twitchAnnouncementPrefix + req.OperationID, nil
	})
}

const twitchAnnouncementPrefix = "announcement:"

// DeletePublishedPost removes a chat message. Twitch allows it for six hours.
func (t *TwitchAdapter) DeletePublishedPost(ctx context.Context, token, accountID, externalID string) error {
	if len(externalID) >= len(twitchAnnouncementPrefix) && externalID[:len(twitchAnnouncementPrefix)] == twitchAnnouncementPrefix {
		return fmt.Errorf("twitch announcement: %w", ErrPostDeleteUnsupported)
	}
	query := url.Values{"broadcaster_id": {accountID}, "moderator_id": {accountID}, "message_id": {externalID}}
	return deletedOrGone(providerTwitch, t.call(ctx, token, http.MethodDelete, "/moderation/chat?"+query.Encode(), nil, nil))
}
