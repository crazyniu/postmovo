package platform

import (
	"net/http"
	"net/url"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMastodonAnswerMentionsTheExactAuthor(t *testing.T) {
	for _, tc := range []struct{ name, author, message, want string }{
		{"different domain suffix", "alice@remote.example", "@alice@remote.example.org thanks", "@alice@remote.example @alice@remote.example.org thanks"},
		{"different hyphenated username", "alice", "@alice-team thanks", "@alice @alice-team thanks"},
		{"different dotted username", "alice", "@alice.team thanks", "@alice @alice.team thanks"},
		{"sentence punctuation", "alice@remote.example", "Thanks @Alice@remote.example.", "Thanks @Alice@remote.example."},
		{"second mention", "alice@remote.example", "@bob @alice@remote.example thanks", "@bob @alice@remote.example thanks"},
		{"email is not mention", "alice", "mail@example.test and user@alice", "@alice mail@example.test and user@alice"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var sent url.Values
			stubGoogleBusinessClient(t, func(request *http.Request) (*http.Response, error) {
				if request.Method == http.MethodGet {
					return jsonResponse(request, `{"id":"80","visibility":"private","account":{"id":"alice-id","acct":"`+tc.author+`"}}`), nil
				}
				require.Equal(t, "/api/v1/statuses", request.URL.Path)
				require.NoError(t, request.ParseForm())
				sent = request.PostForm
				return jsonResponse(request, `{"id":"81","url":"https://social.example/@founder/81"}`), nil
			})
			adapter := NewMastodonAdapter("", "", "", "https://social.example")
			_, err := adapter.ReplyToComment(t.Context(), "credential", "founder", "80", tc.message)
			require.NoError(t, err)
			require.Equal(t, tc.want, sent.Get("status"))
			require.Equal(t, "private", sent.Get("visibility"))
		})
	}
}
