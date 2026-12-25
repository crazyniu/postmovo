package platform

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func requireRefused(t *testing.T, err error, reason string) {
	t.Helper()
	var refused *RefusedError
	require.ErrorAs(t, err, &refused)
	require.Contains(t, refused.Message, reason)
}

func TestMastodonAndWordPressPinAPost(t *testing.T) {
	status, present := http.StatusOK, `{}`
	var sent []string
	calls := stubDeleteTransport(t, func(req *http.Request) (int, string) {
		if req.Method == http.MethodGet {
			return http.StatusOK, present
		}
		body := ""
		if req.Body != nil {
			raw, err := io.ReadAll(req.Body)
			require.NoError(t, err)
			body = strings.TrimSpace(string(raw))
		}
		sent = append(sent, req.URL.Path+" "+body)
		return status, `{}`
	})
	mastodon := NewMastodonAdapter("", "", "", "https://social.example")
	require.NoError(t, mastodon.PinPublishedPost(t.Context(), "token", PublishedPost{ExternalID: "11"}, true))
	require.NoError(t, mastodon.PinPublishedPost(t.Context(), "token", PublishedPost{ExternalID: "11"}, false))
	require.Equal(t, "Bearer token", (*calls)[0].auth)
	wordpress := NewWordPressAdapter("https://blog.example")
	require.NoError(t, wordpress.PinPublishedPost(t.Context(), "token", PublishedPost{ExternalID: "7"}, true))
	require.Equal(t, []string{"/api/v1/statuses/11/pin ", "/api/v1/statuses/11/unpin "}, sent[:2])
	require.Contains(t, sent[2], `/posts/7 {"sticky":true}`)

	status = http.StatusUnprocessableEntity
	requireRefused(t, mastodon.PinPublishedPost(t.Context(), "token", PublishedPost{ExternalID: "11"}, true), "Unpin another one")
	present = `{"id":"11","pinned":true}`
	require.NoError(t, mastodon.PinPublishedPost(t.Context(), "token", PublishedPost{ExternalID: "11"}, true), "Mastodon refuses to pin a pinned post")

	status, present, sent = http.StatusOK, `{"status":"trash"}`, nil
	requireRefused(t, wordpress.PinPublishedPost(t.Context(), "token", PublishedPost{ExternalID: "7"}, true), "no longer on the network")
	require.Empty(t, sent, "a post in the trash gets no pin")
	require.NoError(t, wordpress.PinPublishedPost(t.Context(), "token", PublishedPost{ExternalID: "7"}, false))
}

func TestDiscordPinsOnlyInTheServerOfTheChannel(t *testing.T) {
	status := http.StatusNoContent
	calls := stubDeleteTransport(t, func(*http.Request) (int, string) { return status, `{"code":50013}` })
	adapter := NewDiscordBotAdapter("app", "secret", "bot-token", "https://app.example/callback")
	const server, channel, message = "100000000000000001", "200000000000000002", "300000000000000003"
	post := PublishedPost{AccountID: server, ExternalID: message, ExternalURL: "https://discord.com/channels/" + server + "/" + channel + "/" + message}

	require.NoError(t, adapter.PinPublishedPost(t.Context(), "discord-guild:"+server, post, true))
	require.NoError(t, adapter.PinPublishedPost(t.Context(), "discord-guild:"+server, post, false))
	want := "discord.com/api/v10/channels/" + channel + "/messages/pins/" + message
	require.Equal(t, []deleteCall{{http.MethodPut, want, "", "Bot bot-token"}, {http.MethodDelete, want, "", "Bot bot-token"}}, *calls)

	require.Error(t, adapter.PinPublishedPost(t.Context(), "discord-guild:900000000000000009", post, true), "one bot serves every customer")
	requireRefused(t, adapter.PinPublishedPost(t.Context(), "https://discord.com/api/webhooks/1/secret", post, true), "webhook")
	require.Len(t, *calls, 2)

	status = http.StatusForbidden
	requireRefused(t, adapter.PinPublishedPost(t.Context(), "discord-guild:"+server, post, true), "Pin Messages")
}

func TestBlueskyPinsInTheProfileAndKeepsTheRestOfIt(t *testing.T) {
	const did = "did:plc:maker"
	const uri = "at://" + did + "/app.bsky.feed.post/abc"
	profile := `{"$type":"app.bsky.actor.profile","displayName":"Maker","avatar":{"ref":{"$link":"b1"}}}`
	putStatus, putAnswer := http.StatusOK, `{}`
	var changes []map[string]any
	stubDeleteTransport(t, func(req *http.Request) (int, string) {
		switch {
		case strings.HasSuffix(req.URL.Path, "com.atproto.repo.putRecord"):
			var change map[string]any
			require.NoError(t, json.NewDecoder(req.Body).Decode(&change))
			changes = append(changes, change)
			return putStatus, putAnswer
		case req.URL.Query().Get("collection") == "app.bsky.actor.profile":
			if profile == "" {
				return http.StatusBadRequest, `{"error":"RecordNotFound","message":"Could not locate record"}`
			}
			return http.StatusOK, `{"uri":"at://p","cid":"profile-1","value":` + profile + `}`
		default:
			require.Equal(t, "abc", req.URL.Query().Get("rkey"))
			return http.StatusOK, `{"uri":"` + uri + `","cid":"post-1","value":{}}`
		}
	})
	adapter := NewBlueskyAdapter("https://pds.example")
	post := PublishedPost{AccountID: did, ExternalID: `{"uri":"` + uri + `","cid":"post-1"}`}

	require.NoError(t, adapter.PinPublishedPost(t.Context(), "token", post, true))
	require.Len(t, changes, 1)
	require.Equal(t, "profile-1", changes[0]["swapRecord"], "a profile edited meanwhile is not overwritten")
	require.Equal(t, map[string]any{
		"$type": "app.bsky.actor.profile", "displayName": "Maker", "avatar": map[string]any{"ref": map[string]any{"$link": "b1"}},
		"pinnedPost": map[string]any{"uri": uri, "cid": "post-1"},
	}, changes[0]["record"])

	require.NoError(t, adapter.PinPublishedPost(t.Context(), "token", post, false))
	profile = `{"displayName":"Maker","pinnedPost":{"uri":"at://did:plc:maker/app.bsky.feed.post/other","cid":"x"}}`
	require.NoError(t, adapter.PinPublishedPost(t.Context(), "token", post, false))
	require.Len(t, changes, 1, "another post stays pinned")

	profile = `{"displayName":"Maker","pinnedPost":{"uri":"` + uri + `","cid":"post-1"}}`
	require.NoError(t, adapter.PinPublishedPost(t.Context(), "token", post, true))
	require.Len(t, changes, 1, "it is pinned already")
	require.NoError(t, adapter.PinPublishedPost(t.Context(), "token", post, false))
	require.NotContains(t, changes[1]["record"], "pinnedPost")

	profile = ""
	require.NoError(t, adapter.PinPublishedPost(t.Context(), "token", post, true))
	require.Contains(t, changes[2], "swapRecord")
	require.Nil(t, changes[2]["swapRecord"], "a first profile must not replace one made meanwhile")

	putStatus, putAnswer = http.StatusBadRequest, `{"error":"InvalidSwap"}`
	requireRefused(t, adapter.PinPublishedPost(t.Context(), "token", post, true), "Try again")
	require.Error(t, adapter.PinPublishedPost(t.Context(), "token", PublishedPost{AccountID: "did:plc:other", ExternalID: post.ExternalID}, true))
}
