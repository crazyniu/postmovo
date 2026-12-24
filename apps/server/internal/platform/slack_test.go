package platform

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/openpost/backend/internal/providerlimits"
	"github.com/stretchr/testify/require"
)

const slackTestToken = "xoxb-unit-token"

// slackServer answers Slack requests by path. Every API call has to carry the
// token in its header and never in its address.
func slackServer(t *testing.T, answer func(r *http.Request, body string) string) {
	t.Helper()
	old := httpClient
	t.Cleanup(func() { httpClient = old })
	httpClient = &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		require.NotContains(t, r.URL.String(), slackTestToken)
		if r.URL.Host == "slack.com" && r.URL.Path != "/api/oauth.v2.access" {
			require.Equal(t, "Bearer "+slackTestToken, r.Header.Get("Authorization"))
		}
		body := ""
		if r.Body != nil {
			data, err := io.ReadAll(r.Body)
			require.NoError(t, err)
			body = string(data)
		}
		reply := answer(r, body)
		if reply == "" {
			return nil, context.DeadlineExceeded
		}
		return jsonResponse(r, reply), nil
	})}
}

func TestSlackConnectsTheChannelsItMayPostTo(t *testing.T) {
	slack := NewSlackAdapter("1.2", "app-secret", "https://app.example/callback")
	address, _ := slack.GenerateAuthURL("one-time")
	parsed, err := url.Parse(address)
	require.NoError(t, err)
	require.Equal(t, "slack.com/oauth/v2/authorize", parsed.Host+parsed.Path)
	require.Equal(t, "chat:write,chat:write.public,channels:read,groups:read,files:write", parsed.Query().Get("scope"))
	require.Equal(t, "one-time", parsed.Query().Get("state"))

	channels := map[string]string{
		"C0000001": `{"id":"C0000001","name":"news","is_channel":true,"is_member":false}`,
		"C0000002": `{"id":"C0000002","name":"alpha","is_channel":true,"is_member":true}`,
		"C0000003": `{"id":"C0000003","name":"old","is_channel":true,"is_archived":true}`,
		"C0000004": `{"id":"C0000004","name":"secret","is_channel":true,"is_private":true,"is_member":false}`,
		"G0000005": `{"id":"G0000005","name":"team","is_group":true,"is_private":true,"is_member":true}`,
	}
	slackServer(t, func(r *http.Request, body string) string {
		switch r.URL.Path {
		case "/api/oauth.v2.access":
			form, err := url.ParseQuery(body)
			require.NoError(t, err)
			require.Equal(t, url.Values{"client_id": {"1.2"}, "client_secret": {"app-secret"}, "code": {"granted"}, "redirect_uri": {"https://app.example/callback"}}, form)
			return `{"ok":true,"access_token":"` + slackTestToken + `","token_type":"bot","scope":"chat:write,files:write","bot_user_id":"U123","team":{"id":"T123","name":"Orchard"}}`
		case "/api/auth.test":
			return `{"ok":true,"team_id":"T123","user_id":"U123","user":"postmovo"}`
		case "/api/conversations.list":
			require.Equal(t, "public_channel,private_channel", r.URL.Query().Get("types"))
			if r.URL.Query().Get("cursor") == "" {
				return `{"ok":true,"channels":[` + channels["C0000001"] + `,` + channels["C0000003"] + `,` + channels["C0000004"] + `],"response_metadata":{"next_cursor":"next="}}`
			}
			require.Equal(t, "next=", r.URL.Query().Get("cursor"))
			return `{"ok":true,"channels":[` + channels["C0000002"] + `,` + channels["G0000005"] + `],"response_metadata":{"next_cursor":""}}`
		case "/api/conversations.info":
			return `{"ok":true,"channel":` + channels[r.URL.Query().Get("channel")] + `}`
		}
		t.Fatalf("unexpected method %s", r.URL.Path)
		return ""
	})

	token, err := slack.ExchangeCode(t.Context(), "granted", nil)
	require.NoError(t, err)
	require.Equal(t, slackTestToken, token.AccessToken)
	require.Zero(t, token.ExpiresIn)
	require.False(t, slack.RefreshCapability().Supported, "a bot token does not expire")
	require.Equal(t, map[string]string{"scope": "chat:write files:write", "_grant_subject": "T123:U123", "slack_team": "Orchard"}, token.Extra)

	options, err := slack.ListAccountSelections(t.Context(), token)
	require.NoError(t, err)
	require.Equal(t, []AccountSelectionOption{
		{ID: "C0000002", DisplayName: "#alpha", Username: "Orchard"},
		{ID: "C0000001", DisplayName: "#news", Username: "Orchard"},
		{ID: "G0000005", DisplayName: "#team", Username: "Orchard"},
	}, options)

	for _, id := range []string{"C0000001", "G0000005"} {
		selected, err := slack.SelectAccount(t.Context(), token, id)
		require.NoError(t, err)
		require.Equal(t, id, selected.AccountID)
		require.Equal(t, map[string]string{"slack_bot": "T123:U123", "slack_team": "Orchard"}, selected.CapabilityState)
	}
	for _, id := range []string{"C0000003", "C0000004", "../C0000001"} {
		_, err := slack.SelectAccount(t.Context(), token, id)
		require.Error(t, err, id)
	}
}

func TestSlackRefusesASignInWithoutAWorkspaceToken(t *testing.T) {
	for _, answer := range []string{
		`{"ok":false,"error":"invalid_code"}`,
		`{"ok":true,"access_token":"xoxp-user","bot_user_id":"U123","team":{"id":"T123"}}`,
		`{"ok":true,"access_token":"` + slackTestToken + `","bot_user_id":"U123","team":null,"is_enterprise_install":true}`,
	} {
		slackServer(t, func(*http.Request, string) string { return answer })
		_, err := NewSlackAdapter("1.2", "app-secret", "https://app.example/callback").ExchangeCode(t.Context(), "granted", nil)
		require.Error(t, err)
		require.NotContains(t, err.Error(), "xox")
	}
}

func TestSlackSendsPostsAsWritten(t *testing.T) {
	var wrote, accepted bool
	slackServer(t, func(r *http.Request, body string) string {
		switch r.URL.Path {
		case "/api/chat.postMessage":
			require.True(t, wrote)
			require.JSONEq(t, `{
				"channel":"C1234567","text":"Tom &amp; &lt;!channel&gt; *new*: https://example.com/a_(b).",
				"unfurl_links":true,"unfurl_media":true,
				"blocks":[{"type":"rich_text","elements":[{"type":"rich_text_section","elements":[
					{"type":"text","text":"Tom & <!channel> *new*: "},
					{"type":"link","url":"https://example.com/a_(b)"},
					{"type":"text","text":"."}
				]}]}]
			}`, body)
			return `{"ok":true,"channel":"C1234567","ts":"1720000000.123456"}`
		case "/api/chat.getPermalink":
			require.True(t, accepted)
			require.Equal(t, "1720000000.123456", r.URL.Query().Get("message_ts"))
			return `{"ok":true,"channel":"C1234567","permalink":"https://demo.slack.com/archives/C1234567/p1720000000123456"}`
		}
		t.Fatalf("unexpected method %s", r.URL.Path)
		return ""
	})
	req := &PublishRequest{Content: "Tom & <!channel> *new*: https://example.com/a_(b).\n"}
	req.SetWriteFence(func(r PublishResult) error {
		require.Equal(t, PublishRetryNever, r.RetrySafety)
		wrote = true
		return nil
	}, func(r PublishResult) error {
		require.Equal(t, "1720000000.123456", r.ExternalID)
		accepted = true
		return nil
	})
	result, err := (&SlackAdapter{}).Publish(t.Context(), slackTestToken, "C1234567", req)
	require.NoError(t, err)
	require.Equal(t, PublishSubmissionAccepted, result.SubmissionState)
	require.Equal(t, "https://demo.slack.com/archives/C1234567/p1720000000123456", result.ExternalURL)
}

func TestSlackSendsPicturesWithTheMessage(t *testing.T) {
	wait := slackFileWait
	slackFileWait = time.Millisecond
	t.Cleanup(func() { slackFileWait = wait })
	var steps []string
	posts := 0
	slackServer(t, func(r *http.Request, body string) string {
		steps = append(steps, r.URL.Path)
		switch r.URL.Path {
		case "/api/files.getUploadURLExternal":
			require.Equal(t, "7", r.URL.Query().Get("length"))
			require.Equal(t, "harvest.png", r.URL.Query().Get("filename"))
			return `{"ok":true,"upload_url":"https://files.slack.com/upload/v1/abc","file_id":"F1234567"}`
		case "/upload/v1/abc":
			require.Equal(t, "files.slack.com", r.URL.Host)
			require.Empty(t, r.Header.Get("Authorization"))
			require.Equal(t, "picture", body)
			return `OK - 7`
		case "/api/files.completeUploadExternal":
			require.JSONEq(t, `{"files":[{"id":"F1234567"}]}`, body, "no channel: the file stays unseen until the message")
			return `{"ok":true,"files":[{"id":"F1234567"}]}`
		case "/api/chat.postMessage":
			posts++
			if posts < 3 {
				return `{"ok":false,"error":"invalid_blocks"}`
			}
			var payload struct {
				Blocks      []json.RawMessage `json:"blocks"`
				UnfurlLinks bool              `json:"unfurl_links"`
			}
			require.NoError(t, json.Unmarshal([]byte(body), &payload))
			require.False(t, payload.UnfurlLinks)
			require.Len(t, payload.Blocks, 2)
			require.JSONEq(t, `{"type":"image","slack_file":{"id":"F1234567"},"alt_text":"Apples in a crate"}`, string(payload.Blocks[1]))
			return `{"ok":true,"channel":"C1234567","ts":"1720000000.123456"}`
		case "/api/chat.getPermalink":
			return `{"ok":false,"error":"message_not_found"}`
		}
		t.Fatalf("unexpected method %s", r.URL.Path)
		return ""
	})
	req := &PublishRequest{Content: "Harvest", Media: []MediaItem{{MimeType: "image/png"}}, MediaAltTexts: []string{"Apples in a crate"}}
	result, err := (&SlackAdapter{}).PublishWithMedia(t.Context(), slackTestToken, "C1234567", req, []UploadMediaRequest{{Filename: "harvest.png", MimeType: "image/png", Reader: strings.NewReader("picture")}})
	require.NoError(t, err)
	require.Equal(t, "1720000000.123456", result.ExternalID)
	require.Empty(t, result.ExternalURL)
	require.Equal(t, []string{"/api/files.getUploadURLExternal", "/upload/v1/abc", "/api/files.completeUploadExternal", "/api/chat.postMessage", "/api/chat.postMessage", "/api/chat.postMessage", "/api/chat.getPermalink"}, steps)
}

func TestSlackNeverUploadsToAForeignAddress(t *testing.T) {
	calls := 0
	slackServer(t, func(*http.Request, string) string {
		calls++
		return `{"ok":true,"upload_url":"https://files.slack.com.example/upload","file_id":"F1234567"}`
	})
	req := &PublishRequest{Media: []MediaItem{{MimeType: "image/png"}}}
	_, err := (&SlackAdapter{}).PublishWithMedia(t.Context(), slackTestToken, "C1234567", req, []UploadMediaRequest{{Reader: strings.NewReader("picture")}})
	require.Error(t, err)
	require.Equal(t, 1, calls)
}

func TestSlackRejectsWhatAMessageCannotHold(t *testing.T) {
	slackServer(t, func(r *http.Request, _ string) string {
		t.Fatalf("unexpected request %s", r.URL.Path)
		return ""
	})
	for name, req := range map[string]*PublishRequest{
		"nothing to say": {Content: " \n"},
		"too long":       {Content: strings.Repeat("a", providerlimits.SlackTextLimit+1)},
		"a reply":        {Content: "Hello", ReplyToID: "1720000000.123456"},
		"unsent files":   {Content: "Hello", Media: []MediaItem{{MimeType: "image/png"}}},
	} {
		_, err := (&SlackAdapter{}).Publish(t.Context(), slackTestToken, "C1234567", req)
		require.Error(t, err, name)
	}
}

func TestSlackDoesNotRepeatAmbiguousWrites(t *testing.T) {
	for _, tc := range []struct {
		body   string
		status int
	}{
		{"", 0}, {`{"ok":true,"channel":"C9876543","ts":"1720000000.123456"}`, 0},
		{`{"ok":false,"error":"internal_error"}`, 0},
		{`{"ok":false,"error":"fatal_error"}`, 0},
		{`{"ok":false,"error":"xoxb-unit-token"}`, 0},
		{`{"ok":false,"error":"not_in_channel"}`, http.StatusForbidden},
		{`{"ok":false,"error":"restricted_action_read_only_channel"}`, http.StatusForbidden},
		{`{"ok":false,"error":"restricted_action_thread_only_channel"}`, http.StatusForbidden},
		{`{"ok":false,"error":"ekm_access_denied"}`, http.StatusForbidden},
		{`{"ok":false,"error":"invalid_auth"}`, http.StatusUnauthorized},
		{`{"ok":false,"error":"invalid_blocks"}`, http.StatusBadRequest},
		{`{"ok":false,"error":"ratelimited"}`, http.StatusTooManyRequests},
	} {
		calls := 0
		slackServer(t, func(*http.Request, string) string {
			calls++
			return tc.body
		})
		result, err := (&SlackAdapter{}).Publish(t.Context(), slackTestToken, "C1234567", &PublishRequest{Content: "Hello"})
		require.Error(t, err)
		require.NotContains(t, err.Error(), slackTestToken)
		require.Equal(t, 1, calls)
		require.Equal(t, PublishRetryNever, result.RetrySafety)
		if tc.status == 0 {
			require.Equal(t, PublishSubmissionUnknown, result.SubmissionState, tc.body)
			continue
		}
		var refusal *HTTPError
		require.ErrorAs(t, err, &refusal)
		require.Equal(t, tc.status, refusal.StatusCode, tc.body)
		require.Equal(t, PublishSubmissionRejected, result.SubmissionState)
	}
}

func TestSlackDeletesAMessage(t *testing.T) {
	answer := `{"ok":true,"channel":"C1234567","ts":"1720000000.123456"}`
	slackServer(t, func(r *http.Request, body string) string {
		require.Equal(t, "/api/chat.delete", r.URL.Path)
		require.JSONEq(t, `{"channel":"C1234567","ts":"1720000000.123456"}`, body)
		return answer
	})
	remove := func() error {
		return (&SlackAdapter{}).DeletePublishedPost(t.Context(), slackTestToken, "C1234567", "1720000000.123456")
	}
	require.NoError(t, remove())
	answer = `{"ok":false,"error":"message_not_found"}`
	require.NoError(t, remove(), "someone deleted it in Slack already")
	answer = `{"ok":false,"error":"cant_delete_message"}`
	require.ErrorIs(t, remove(), ErrPostDeletePermission)
	answer = `{"ok":false,"error":"internal_error"}`
	err := remove()
	require.Error(t, err)
	require.NotErrorIs(t, err, ErrPostDeletePermission)
}
