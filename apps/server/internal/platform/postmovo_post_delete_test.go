package platform

import (
	"encoding/json"
	"errors"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

type deleteCall struct{ method, path, query, auth string }

func stubDeleteTransport(t *testing.T, respond func(req *http.Request) (int, string)) *[]deleteCall {
	t.Helper()
	originalClient := httpClient
	t.Cleanup(func() { httpClient = originalClient })
	calls := &[]deleteCall{}
	httpClient = &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		*calls = append(*calls, deleteCall{req.Method, req.URL.Host + req.URL.Path, req.URL.RawQuery, req.Header.Get("Authorization")})
		status, body := respond(req)
		response := jsonResponse(req, body)
		response.StatusCode = status
		return response, nil
	})}
	return calls
}

const metaObjectGone = `{"error":{"message":"Unsupported delete request.","type":"GraphMethodException","code":100,"error_subcode":33,"fbtrace_id":"A1"}}`

func TestFacebookDeletesThePostAtItsGraphObject(t *testing.T) {
	calls := stubDeleteTransport(t, func(*http.Request) (int, string) { return http.StatusOK, `{"success":true}` })

	err := NewFacebookAdapter("id", "secret", "https://app.example.com/cb").DeletePublishedPost(t.Context(), "page-token", "1405", "1405_99")

	require.NoError(t, err)
	require.Len(t, *calls, 1)
	require.Equal(t, http.MethodDelete, (*calls)[0].method)
	require.Equal(t, "graph.facebook.com/v25.0/1405_99", (*calls)[0].path)
	require.Equal(t, "Bearer page-token", (*calls)[0].auth)
	require.Empty(t, (*calls)[0].query, "the token travels in the header, not the URL")
}

// Recorded from Graph v25 for a Page post deleted earlier: the delete
// answers 100/33 and a read answers #10, the codes Graph also uses for a
// missing permission. The Page itself still reads, so the post is gone.
const metaReadOfDeletedPost = `{"error":{"message":"(#10) Object does not exist, cannot be loaded due to missing permission or reviewable feature, or does not support this operation.","code":10,"type":"OAuthException","fbtrace_id":"A2"}}`

func TestFacebookDeleteOfAPostAlreadyGoneSucceeds(t *testing.T) {
	calls := stubDeleteTransport(t, func(req *http.Request) (int, string) {
		switch {
		case req.Method == http.MethodDelete:
			return http.StatusBadRequest, metaObjectGone
		case req.URL.Path == "/v25.0/1405_99":
			return http.StatusBadRequest, metaReadOfDeletedPost
		default:
			return http.StatusOK, `{"data":[{"id":"1405_98"}]}`
		}
	})

	require.NoError(t, NewFacebookAdapter("id", "secret", "https://app.example.com/cb").DeletePublishedPost(t.Context(), "page-token", "1405", "1405_99"))
	require.Len(t, *calls, 3)
	require.Equal(t, "graph.facebook.com/v25.0/1405/feed", (*calls)[2].path, "the Page's posts are read to confirm the token still reads posts")
}

func TestFacebookDeleteThatGraphRefusesIsNotReportedAsDone(t *testing.T) {
	adapter := NewFacebookAdapter("id", "secret", "https://app.example.com/cb")

	stubDeleteTransport(t, func(req *http.Request) (int, string) {
		if req.Method == http.MethodGet {
			return http.StatusOK, `{"id":"1405_99"}`
		}
		return http.StatusBadRequest, metaObjectGone
	})
	require.ErrorIs(t, adapter.DeletePublishedPost(t.Context(), "page-token", "1405", "1405_99"), ErrPostDeletePermission, "the post still reads, so the token cannot delete it")

	stubDeleteTransport(t, func(req *http.Request) (int, string) {
		if req.Method == http.MethodDelete {
			return http.StatusBadRequest, metaObjectGone
		}
		return http.StatusBadRequest, metaReadOfDeletedPost
	})
	require.Error(t, adapter.DeletePublishedPost(t.Context(), "page-token", "1405", "1405_99"), "nothing reads, so the post may still exist")
}

// Insights leaves out a post deleted outside PostMovo, but a token that
// lost access keeps its own failure.
func TestFacebookAnalyticsOfADeletedPostIsNotFound(t *testing.T) {
	adapter := NewFacebookAdapter("id", "secret", "https://app.example.com/cb")
	request := ContentAnalyticsRequest{AccountID: "1405", ExternalIDs: []string{"1405_99"}}

	stubDeleteTransport(t, func(req *http.Request) (int, string) {
		if req.URL.Path == "/v25.0/1405/feed" {
			return http.StatusOK, `{"data":[{"id":"1405_98"}]}`
		}
		return http.StatusBadRequest, metaReadOfDeletedPost
	})
	_, err := adapter.FetchContentAnalytics(t.Context(), "page-token", request)
	var analyticsErr *AnalyticsError
	require.ErrorAs(t, err, &analyticsErr)
	require.Equal(t, AnalyticsStatusNotFound, analyticsErr.Status)

	stubDeleteTransport(t, func(*http.Request) (int, string) { return http.StatusBadRequest, metaReadOfDeletedPost })
	_, err = adapter.FetchContentAnalytics(t.Context(), "page-token", request)
	require.Error(t, err)
	require.False(t, errors.As(err, &analyticsErr), "when the Page does not read either, the post is not reported gone")
}

func TestInstagramDeleteWithoutThePermissionAsksToReconnect(t *testing.T) {
	stubDeleteTransport(t, func(*http.Request) (int, string) {
		return http.StatusForbidden, `{"error":{"message":"(#10) Application does not have permission for this action","type":"OAuthException","code":10}}`
	})

	err := NewInstagramAdapter("id", "secret", "https://app.example.com/cb").DeletePublishedPost(t.Context(), "page-token", "1784", "1790")

	require.ErrorIs(t, err, ErrPostDeletePermission)
}

func TestInstagramLoginConnectionsCannotDeletePosts(t *testing.T) {
	calls := stubDeleteTransport(t, func(*http.Request) (int, string) { return http.StatusOK, `{"success":true}` })

	err := NewInstagramLoginAdapter("id", "secret", "https://app.example.com/cb").DeletePublishedPost(t.Context(), "token", "1784", "1790")

	require.ErrorIs(t, err, ErrPostDeleteUnsupported)
	require.Empty(t, *calls)
}

func TestYouTubeDeletesTheVideo(t *testing.T) {
	adapter := NewYouTubeAdapter("id", "secret", "https://app.example.com/cb")

	calls := stubDeleteTransport(t, func(*http.Request) (int, string) { return http.StatusNoContent, `` })
	require.NoError(t, adapter.DeletePublishedPost(t.Context(), "yt-token", "UC1", "vid123"))
	require.Equal(t, []deleteCall{{http.MethodDelete, "www.googleapis.com/youtube/v3/videos", "id=vid123", "Bearer yt-token"}}, *calls)

	stubDeleteTransport(t, func(*http.Request) (int, string) {
		return http.StatusNotFound, `{"error":{"code":404,"errors":[{"reason":"videoNotFound"}]}}`
	})
	require.NoError(t, adapter.DeletePublishedPost(t.Context(), "yt-token", "UC1", "vid123"), "a video already gone counts as deleted")

	stubDeleteTransport(t, func(*http.Request) (int, string) {
		return http.StatusForbidden, `{"error":{"code":403,"errors":[{"reason":"insufficientPermissions"}]}}`
	})
	require.ErrorIs(t, adapter.DeletePublishedPost(t.Context(), "yt-token", "UC1", "vid123"), ErrPostDeletePermission)

	stubDeleteTransport(t, func(*http.Request) (int, string) {
		return http.StatusForbidden, `{"error":{"code":403,"errors":[{"reason":"quotaExceeded"}]}}`
	})
	err := adapter.DeletePublishedPost(t.Context(), "yt-token", "UC1", "vid123")
	require.Error(t, err)
	require.NotErrorIs(t, err, ErrPostDeletePermission, "running out of quota is not fixed by reconnecting")
}

func TestPostDeleteSupportFollowsNetworkConnectionAndGrant(t *testing.T) {
	cases := []struct {
		name, provider, state, connection, scopes string
		want                                      PostDeleteSupport
	}{
		{"facebook page", "facebook", "{}", "", "pages_show_list pages_manage_posts", PostDeleteSupport{Supported: true}},
		{"grant without listed scopes", "youtube", "{}", "", "", PostDeleteSupport{Supported: true}},
		{"instagram before the delete permission", "instagram", "{}", "", "instagram_basic instagram_content_publish", PostDeleteSupport{Supported: true, ReconnectRequired: true}},
		{"instagram with it", "instagram", "{}", "", "instagram_basic,instagram_manage_contents", PostDeleteSupport{Supported: true}},
		{"instagram login", "instagram", `{"connection_type":"instagram_login"}`, "", "instagram_business_basic", PostDeleteSupport{Reason: "Instagram only lets apps delete posts for accounts connected through Facebook. Delete it in the Instagram app."}},
		{"bluesky app password", "bluesky", "{}", "", "", PostDeleteSupport{Supported: true}},
		{"mastodon", "mastodon", "{}", "", "read write", PostDeleteSupport{Supported: true}},
		{"telegram bot", "telegram", `{"connection_mode":"bot"}`, "", "", PostDeleteSupport{Supported: true}},
		{"tiktok", "tiktok", "{}", "", "video.publish", PostDeleteSupport{Reason: "TikTok doesn't let apps delete posts. Delete it in the TikTok app."}},
		{"external publishing connection", "facebook", "{}", "conn-1", "", PostDeleteSupport{Reason: "PostMovo can't delete posts on this connection. Delete it in the Facebook app."}},
		{"network without delete yet", "x", "{}", "", "tweet.write", PostDeleteSupport{Reason: "PostMovo can't delete X posts yet. Delete it in the X app."}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, PostDeleteSupportFor(tc.provider, tc.state, tc.connection, tc.scopes))
		})
	}
}

func TestBlueskyDeletesThePostRecord(t *testing.T) {
	const did = "did:plc:alice"
	var body map[string]any
	status, answer := http.StatusOK, `{}`
	calls := stubDeleteTransport(t, func(req *http.Request) (int, string) {
		body = nil
		_ = json.NewDecoder(req.Body).Decode(&body)
		return status, answer
	})
	adapter := NewBlueskyAdapter("https://pds.example.com")
	externalID := `{"uri":"at://did:plc:alice/app.bsky.feed.post/3abc","cid":"c1"}`
	require.NoError(t, adapter.DeletePublishedPost(t.Context(), "jwt", did, externalID))
	require.Equal(t, []deleteCall{{http.MethodPost, "pds.example.com/xrpc/com.atproto.repo.deleteRecord", "", "Bearer jwt"}}, *calls)
	require.Equal(t, map[string]any{"repo": did, "collection": "app.bsky.feed.post", "rkey": "3abc"}, body)

	status, answer = http.StatusBadRequest, `{"error":"RecordNotFound","message":"gone"}`
	require.NoError(t, adapter.DeletePublishedPost(t.Context(), "jwt", did, externalID), "a post already gone counts as deleted")
	status, answer = http.StatusBadRequest, `{"error":"InvalidRequest","message":"no"}`
	require.Error(t, adapter.DeletePublishedPost(t.Context(), "jwt", did, externalID))

	before := len(*calls)
	require.Error(t, adapter.DeletePublishedPost(t.Context(), "jwt", did, "at://did:plc:bob/app.bsky.feed.post/3abc"), "another account's post")
	require.Error(t, adapter.DeletePublishedPost(t.Context(), "jwt", did, ""))
	require.Len(t, *calls, before)
}

func TestMastodonAndPixelfedDeleteTheStatus(t *testing.T) {
	status := http.StatusOK
	calls := stubDeleteTransport(t, func(*http.Request) (int, string) { return status, `{"id":"42"}` })
	for _, adapter := range []PublishedPostDeleter{
		NewMastodonAdapter("id", "secret", "https://app.example.com/cb", "https://social.example"),
		NewPixelfedAdapter("id", "secret", "https://app.example.com/cb", "https://social.example"),
	} {
		*calls = nil
		status = http.StatusOK
		require.NoError(t, adapter.DeletePublishedPost(t.Context(), "token", "7", "42"))
		require.Equal(t, []deleteCall{{http.MethodDelete, "social.example/api/v1/statuses/42", "", "Bearer token"}}, *calls)
		status = http.StatusNotFound
		require.NoError(t, adapter.DeletePublishedPost(t.Context(), "token", "7", "42"), "a post already gone counts as deleted")
		status = http.StatusForbidden
		require.ErrorIs(t, adapter.DeletePublishedPost(t.Context(), "token", "7", "42"), ErrPostDeletePermission)
		require.Error(t, adapter.DeletePublishedPost(t.Context(), "token", "7", " "))
	}
}
