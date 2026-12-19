package platform

import (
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

// Graph answers 100/33 both for a post that is gone and for one the token
// cannot delete; reading it back tells them apart.
func TestFacebookDeleteOfAMissingPostSucceedsButAnUndeletableOneAsksForPermission(t *testing.T) {
	adapter := NewFacebookAdapter("id", "secret", "https://app.example.com/cb")

	calls := stubDeleteTransport(t, func(*http.Request) (int, string) { return http.StatusBadRequest, metaObjectGone })
	require.NoError(t, adapter.DeletePublishedPost(t.Context(), "page-token", "1405", "1405_99"))
	require.Len(t, *calls, 2)
	require.Equal(t, http.MethodGet, (*calls)[1].method)

	stubDeleteTransport(t, func(req *http.Request) (int, string) {
		if req.Method == http.MethodGet {
			return http.StatusOK, `{"id":"1405_99"}`
		}
		return http.StatusBadRequest, metaObjectGone
	})
	err := adapter.DeletePublishedPost(t.Context(), "page-token", "1405", "1405_99")
	require.ErrorIs(t, err, ErrPostDeletePermission)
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
