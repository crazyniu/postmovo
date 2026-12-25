package platform

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/openpost/backend/internal/providerlimits"
)

// SlackAdapter posts to channels of a customer's Slack workspace. Approving
// PostMovo's Slack app gives one bot token per workspace, and every connected
// channel is an account of its own. Messages cannot override the channel or
// impersonate a sender.
type SlackAdapter struct{ oauthNetworkApp }

const (
	slackAPI          = "https://slack.com/api/"
	slackScopeWrite   = "chat:write"
	slackMessageState = "slack_message"
	// slackChannelPages bounds the channel list to 10,000 channels.
	slackChannelPages = 10
	slackImageAltText = "Image"
	slackAltTextLimit = 2000
)

var (
	slackChannelID = regexp.MustCompile(`^[CG][A-Z0-9]{5,31}$`)
	slackFileID    = regexp.MustCompile(`^F[A-Z0-9]{5,31}$`)
	slackTS        = regexp.MustCompile(`^[0-9]{1,16}\.[0-9]{6}$`)
	errSlack       = errors.New("could not verify the Slack response")

	slackFileWait = time.Second

	slackEscape = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;")
)

// slackRefusals are the answers that mean Slack took nothing, with the HTTP
// status each stands for. Slack can also report ok:false after a partial write
// (internal_error or fatal_error), so every other code leaves a write unknown.
var slackRefusals = map[string]int{
	"invalid_auth": http.StatusUnauthorized, "not_authed": http.StatusUnauthorized, "account_inactive": http.StatusUnauthorized,
	"token_revoked": http.StatusUnauthorized, "token_expired": http.StatusUnauthorized,
	"missing_scope": http.StatusForbidden, "no_permission": http.StatusForbidden, "ekm_access_denied": http.StatusForbidden,
	"not_in_channel": http.StatusForbidden, "channel_not_found": http.StatusForbidden, "is_archived": http.StatusForbidden,
	"restricted_action": http.StatusForbidden, "restricted_action_read_only_channel": http.StatusForbidden,
	"restricted_action_thread_only_channel": http.StatusForbidden, "cant_delete_message": http.StatusForbidden,
	"message_not_found": http.StatusNotFound,
	"no_text":           http.StatusBadRequest, "invalid_arguments": http.StatusBadRequest, "invalid_blocks": http.StatusBadRequest,
	"msg_too_long": http.StatusBadRequest, "msg_blocks_too_long": http.StatusBadRequest,
	"ratelimited": http.StatusTooManyRequests, "rate_limited": http.StatusTooManyRequests,
}

func NewSlackAdapter(clientID, clientSecret, redirectURI string) *SlackAdapter {
	return &SlackAdapter{oauthNetworkApp{
		name: providerSlack, clientID: clientID, clientSecret: clientSecret, redirectURI: redirectURI,
		authorizeURL: "https://slack.com/oauth/v2/authorize", tokenURL: slackAPI + "oauth.v2.access",
		scopes: []string{slackScopeWrite, "chat:write.public", "channels:read", "groups:read", "files:write"},
	}}
}

// GenerateAuthURL separates the permissions with commas, as Slack documents.
func (s *SlackAdapter) GenerateAuthURL(state string) (string, map[string]string) {
	return s.authorizationURL(state, url.Values{"scope": {strings.Join(s.scopes, ",")}}), nil
}

func (s *SlackAdapter) ExchangeCode(ctx context.Context, code string, _ map[string]string) (*TokenResult, error) {
	if strings.TrimSpace(code) == "" {
		return nil, errors.New("slack token exchange requires an authorization code")
	}
	body, err := DoFormURLEncoded(ctx, http.MethodPost, s.tokenURL, map[string]string{
		oauthParamClientID: s.clientID, oauthParamClientSecret: s.clientSecret,
		oauthParamCode: code, oauthParamRedirectURI: s.redirectURI,
	}, nil)
	if err != nil {
		return nil, fmt.Errorf("slack token exchange: %w", err)
	}
	var response struct {
		OK          bool   `json:"ok"`
		AccessToken string `json:"access_token"`
		Scope       string `json:"scope"`
		BotUserID   string `json:"bot_user_id"`
		Team        struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		} `json:"team"`
	}
	if json.Unmarshal(body, &response) != nil || !response.OK || !validSlackToken(response.AccessToken) || response.Team.ID == "" || response.BotUserID == "" {
		return nil, errors.New("slack token exchange returned no workspace token")
	}
	return &TokenResult{
		AccessToken: response.AccessToken,
		TokenType:   tokenTypeBearer,
		Extra: map[string]string{
			"scope":          strings.ReplaceAll(response.Scope, ",", " "),
			"_grant_subject": response.Team.ID + ":" + response.BotUserID,
			"slack_team":     response.Team.Name,
		},
	}, nil
}

// RefreshCapability: Slack's bot tokens don't expire.
func (*SlackAdapter) RefreshCapability() RefreshCapability { return BaseAdapter{}.RefreshCapability() }

func (*SlackAdapter) RefreshToken(ctx context.Context, input RefreshTokenInput) (*TokenResult, error) {
	return BaseAdapter{}.RefreshToken(ctx, input)
}

// slackAnswer is what every Slack method returns beside its own fields.
type slackAnswer struct {
	OK    bool   `json:"ok"`
	Error string `json:"error"`
}

// err names only codes from slackRefusals, so an answer that repeats a
// credential never reaches a log or a customer.
func (a slackAnswer) err() error {
	if a.OK {
		return nil
	}
	if status, known := slackRefusals[a.Error]; known {
		return &HTTPError{StatusCode: status, Code: "slack:" + a.Error}
	}
	return errSlack
}

func validSlackToken(token string) bool {
	return strings.HasPrefix(token, "xoxb-") && !strings.ContainsAny(token, " \r\n\t")
}

func slackRequest(ctx context.Context, token, method, path string, payload any, out interface{ err() error }) error {
	if !validSlackToken(token) {
		return errSlack
	}
	headers := bearerHeaders(token)
	var body io.Reader
	if payload != nil {
		encoded, err := json.Marshal(payload)
		if err != nil {
			return errSlack
		}
		body = bytes.NewReader(encoded)
		headers[headerContentType] = contentTypeJSON + "; charset=utf-8"
	}
	data, err := DoRequestNoRedirect(ctx, method, slackAPI+path, body, headers)
	if err != nil {
		var httpErr *HTTPError
		if errors.As(err, &httpErr) {
			return &HTTPError{StatusCode: httpErr.StatusCode, RetryAfter: httpErr.RetryAfter}
		}
		return errSlack
	}
	if bytes.Contains(data, []byte(token)) || json.Unmarshal(data, out) != nil {
		return errSlack
	}
	return out.err()
}

func (*SlackAdapter) GetProfile(ctx context.Context, token string) (*UserProfile, error) {
	var result struct {
		slackAnswer
		TeamID string `json:"team_id"`
		UserID string `json:"user_id"`
		User   string `json:"user"`
	}
	if err := slackRequest(ctx, token, http.MethodPost, "auth.test", nil, &result); err != nil {
		return nil, err
	}
	if result.TeamID == "" || result.UserID == "" {
		return nil, errSlack
	}
	return &UserProfile{ID: result.TeamID + ":" + result.UserID, Username: result.User}, nil
}

type slackChannel struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	IsMember   bool   `json:"is_member"`
	IsArchived bool   `json:"is_archived"`
	IsChannel  bool   `json:"is_channel"`
	IsGroup    bool   `json:"is_group"`
	IsMPIM     bool   `json:"is_mpim"`
	IsPrivate  bool   `json:"is_private"`
}

// usable reports a channel PostMovo may post to: every public one, and a
// private one only after its members invited the bot.
func (c slackChannel) usable() bool {
	return slackChannelID.MatchString(c.ID) && c.Name != "" && !c.IsArchived && !c.IsMPIM &&
		(c.IsMember && (c.IsChannel || c.IsGroup) || c.IsChannel && !c.IsPrivate)
}

// Channel reads one channel and confirms that PostMovo may post to it.
func (s *SlackAdapter) Channel(ctx context.Context, token, channel string) (*UserProfile, error) {
	if !slackChannelID.MatchString(channel) {
		return nil, errSlack
	}
	bot, err := s.GetProfile(ctx, token)
	if err != nil {
		return nil, err
	}
	var response struct {
		slackAnswer
		Channel slackChannel `json:"channel"`
	}
	if err := slackRequest(ctx, token, http.MethodGet, "conversations.info?channel="+channel, nil, &response); err != nil {
		return nil, err
	}
	if response.Channel.ID != channel || !response.Channel.usable() {
		return nil, errSlack
	}
	return &UserProfile{ID: channel, Username: "#" + response.Channel.Name, CapabilityState: map[string]string{"slack_bot": bot.ID}}, nil
}

func (s *SlackAdapter) RefreshAccountMetadata(ctx context.Context, token string, input AccountMetadataRequest) (*UserProfile, error) {
	return s.Channel(ctx, token, input.AccountID)
}

// ListAccountSelections offers the workspace's public channels and the private
// ones the bot was invited to.
func (*SlackAdapter) ListAccountSelections(ctx context.Context, token *TokenResult) ([]AccountSelectionOption, error) {
	if token == nil {
		return nil, errSlack
	}
	var options []AccountSelectionOption
	query := url.Values{"types": {"public_channel,private_channel"}, "exclude_archived": {"true"}, "limit": {"1000"}}
	for range slackChannelPages {
		var page struct {
			slackAnswer
			Channels []slackChannel `json:"channels"`
			Metadata struct {
				NextCursor string `json:"next_cursor"`
			} `json:"response_metadata"`
		}
		if err := slackRequest(ctx, token.AccessToken, http.MethodGet, "conversations.list?"+query.Encode(), nil, &page); err != nil {
			return nil, fmt.Errorf("listing slack channels: %w", err)
		}
		for _, channel := range page.Channels {
			if channel.usable() {
				options = append(options, AccountSelectionOption{ID: channel.ID, DisplayName: "#" + channel.Name, Username: token.Extra["slack_team"]})
			}
		}
		if page.Metadata.NextCursor == "" {
			break
		}
		query.Set("cursor", page.Metadata.NextCursor)
	}
	slices.SortFunc(options, func(a, b AccountSelectionOption) int { return strings.Compare(a.DisplayName, b.DisplayName) })
	return options, nil
}

func (s *SlackAdapter) SelectAccount(ctx context.Context, token *TokenResult, selectionID string) (*SelectedAccount, error) {
	if token == nil {
		return nil, errSlack
	}
	channel, err := s.Channel(ctx, token.AccessToken, selectionID)
	if err != nil {
		return nil, fmt.Errorf("reading the slack channel: %w", err)
	}
	if team := token.Extra["slack_team"]; team != "" {
		channel.CapabilityState["slack_team"] = team
	}
	return &SelectedAccount{AccountID: channel.ID, AccountUsername: channel.Username, DisplayName: channel.Username, Token: token, CapabilityState: channel.CapabilityState}, nil
}

func (s *SlackAdapter) Publish(ctx context.Context, token, channel string, req *PublishRequest) (PublishResult, error) {
	return s.PublishWithMedia(ctx, token, channel, req, nil)
}

func (*SlackAdapter) PublishWithMedia(ctx context.Context, token, channel string, req *PublishRequest, media []UploadMediaRequest) (PublishResult, error) {
	if err := validateSlackMessage(channel, req, media); err != nil {
		return PublishResult{}, err
	}
	// Uploaded files stay invisible until a message shows them.
	images := make([]map[string]any, 0, len(media))
	for index, item := range media {
		file, err := slackUpload(ctx, token, index, item)
		if err != nil {
			return PublishResult{}, fmt.Errorf("uploading picture %d to slack: %w", index+1, err)
		}
		images = append(images, map[string]any{"type": "image", "slack_file": map[string]string{"id": file}, "alt_text": slackAltText(req, index)})
	}
	content := strings.TrimSpace(req.Content)
	blocks := make([]map[string]any, 0, len(images)+1)
	if content != "" {
		blocks = append(blocks, slackTextBlock(content))
	}
	previews := len(media) == 0 && settingBoolDefault(req.Settings, "unfurl_links", true)
	payload := map[string]any{
		"channel": channel,
		"blocks":  append(blocks, images...),
		// Notifications show this text; the blocks hold the message.
		"text":         slackEscape.Replace(cmp.Or(content, slackImageAltText)),
		"unfurl_links": previews, "unfurl_media": previews,
	}
	prepared := PublishResult{SubmissionState: PublishSubmissionUnknown, RetrySafety: PublishRetryNever, ProviderState: slackMessageState}
	result, err := executePreparedPublishWrite(req, prepared, func() (string, error) {
		return sendSlackMessage(ctx, token, channel, payload, len(media) > 0)
	})
	if err != nil {
		var refusal *HTTPError
		if errors.As(err, &refusal) && refusal.StatusCode < http.StatusInternalServerError {
			result.SubmissionState = PublishSubmissionRejected
		}
		return result, err
	}
	result.ExternalURL = slackPermalink(ctx, token, channel, result.ExternalID)
	return result, nil
}

func validateSlackMessage(channel string, req *PublishRequest, media []UploadMediaRequest) error {
	switch {
	case !slackChannelID.MatchString(channel) || req == nil:
		return errors.New("slack requires a connected channel")
	case req.ReplyToID != "":
		return errors.New("slack channel posts can't be replies")
	case len(req.PlatformMediaIDs) > 0 || len(req.Media) != len(media) || len(media) > providerlimits.SlackMaxImages:
		return fmt.Errorf("a Slack message takes up to %d pictures", providerlimits.SlackMaxImages)
	case strings.TrimSpace(req.Content) == "" && len(media) == 0:
		return errors.New("a Slack message needs text or a picture")
	case utf8.RuneCountInString(req.Content) > providerlimits.SlackTextLimit:
		return fmt.Errorf("a Slack message has at most %d characters", providerlimits.SlackTextLimit)
	}
	return nil
}

// slackTextBlock keeps shared post copy as it was written: text elements hold
// no markup, so nothing in a post can notify a Slack user or channel.
func slackTextBlock(content string) map[string]any {
	var elements []map[string]any
	text := func(part string) {
		if part != "" {
			elements = append(elements, map[string]any{"type": "text", "text": part})
		}
	}
	rest := 0
	for _, span := range linkURLPattern.FindAllStringIndex(content, -1) {
		address := trimAddress(content[span[0]:span[1]])
		if parsed, err := url.Parse(address); err != nil || parsed.Host == "" {
			continue
		}
		text(content[rest:span[0]])
		elements = append(elements, map[string]any{"type": "link", "url": address})
		rest = span[0] + len(address)
	}
	text(content[rest:])
	return map[string]any{"type": "rich_text", "elements": []map[string]any{{"type": "rich_text_section", "elements": elements}}}
}

func slackAltText(req *PublishRequest, index int) string {
	if index < len(req.MediaAltTexts) {
		if alt := []rune(strings.TrimSpace(req.MediaAltTexts[index])); len(alt) > 0 {
			return string(alt[:min(len(alt), slackAltTextLimit)])
		}
	}
	return slackImageAltText
}

// slackUpload stores one picture in the workspace without showing it anywhere.
func slackUpload(ctx context.Context, token string, index int, item UploadMediaRequest) (string, error) {
	if err := checkUploadWrite(ctx, item); err != nil {
		return "", err
	}
	// Slack needs the length up front, and a picture is small enough to hold.
	data, err := io.ReadAll(io.LimitReader(item.Reader, providerlimits.SlackImageMaxBytes+1))
	if err != nil {
		return "", fmt.Errorf("reading the picture: %w", err)
	}
	if len(data) == 0 || len(data) > providerlimits.SlackImageMaxBytes {
		return "", fmt.Errorf("a Slack picture has at most %d MB", providerlimits.SlackImageMaxBytes>>20)
	}
	var ticket struct {
		slackAnswer
		UploadURL string `json:"upload_url"`
		FileID    string `json:"file_id"`
	}
	query := url.Values{"filename": {discordFilename(item.Filename, index)}, "length": {strconv.Itoa(len(data))}}
	if err := slackRequest(ctx, token, http.MethodGet, "files.getUploadURLExternal?"+query.Encode(), nil, &ticket); err != nil {
		return "", err
	}
	target, err := url.Parse(ticket.UploadURL)
	if err != nil || target.Scheme != "https" || target.Host != "files.slack.com" || !slackFileID.MatchString(ticket.FileID) {
		return "", errSlack
	}
	// The address itself is the credential, so no error may repeat it.
	if _, err := doUploadNoRedirect(ctx, http.MethodPost, ticket.UploadURL, bytes.NewReader(data), map[string]string{headerContentType: "application/octet-stream"}); err != nil {
		return "", errSlack
	}
	var done slackAnswer
	if err := slackRequest(ctx, token, http.MethodPost, "files.completeUploadExternal", map[string]any{"files": []map[string]string{{"id": ticket.FileID}}}, &done); err != nil {
		return "", err
	}
	return ticket.FileID, nil
}

// sendSlackMessage posts one message and returns its timestamp, which is its
// ID in the channel. Slack refuses a new file with invalid_blocks until it has
// processed it, so a message with pictures is offered a few times.
func sendSlackMessage(ctx context.Context, token, channel string, payload map[string]any, pictures bool) (string, error) {
	for attempt := 1; ; attempt++ {
		var sent struct {
			slackAnswer
			Channel string `json:"channel"`
			TS      string `json:"ts"`
		}
		err := slackRequest(ctx, token, http.MethodPost, "chat.postMessage", payload, &sent)
		if err == nil && (sent.Channel != channel || !slackTS.MatchString(sent.TS)) {
			err = errSlack
		}
		if err == nil {
			return sent.TS, nil
		}
		if !pictures || sent.Error != "invalid_blocks" || attempt == 6 {
			return "", err
		}
		select {
		case <-ctx.Done():
			return "", err
		case <-time.After(time.Duration(attempt) * slackFileWait):
		}
	}
}

func slackPermalink(ctx context.Context, token, channel, ts string) string {
	var result struct {
		slackAnswer
		Channel   string `json:"channel"`
		Permalink string `json:"permalink"`
	}
	if err := slackRequest(ctx, token, http.MethodGet, "chat.getPermalink?channel="+channel+"&message_ts="+ts, nil, &result); err != nil || result.Channel != channel {
		return ""
	}
	u, err := url.Parse(result.Permalink)
	if err != nil || u.Scheme != "https" || u.User != nil || !strings.HasSuffix(u.Hostname(), ".slack.com") || u.Path != "/archives/"+channel+"/p"+strings.ReplaceAll(ts, ".", "") {
		return ""
	}
	return "https://" + u.Hostname() + u.Path
}

// DeletePublishedPost removes a message PostMovo sent.
func (*SlackAdapter) DeletePublishedPost(ctx context.Context, token, channel, ts string) error {
	if !slackChannelID.MatchString(channel) || !slackTS.MatchString(ts) {
		return errSlack
	}
	var gone slackAnswer
	return deletedOrGone(providerSlack, slackRequest(ctx, token, http.MethodPost, "chat.delete", map[string]string{"channel": channel, "ts": ts}, &gone))
}
