package zernio

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/openpost/backend/internal/platform"
	"github.com/stretchr/testify/require"
)

func mockAccount(t *testing.T, network string, steps ...exchange) *Features {
	t.Helper()
	state := AccountState{ProfileID: "p1", FeatureAccess: FeatureAccess{Analytics: read, Messages: write, Comments: write}}
	return mock(t, steps...).Features(network, "dest", "user", state, func(context.Context) (string, error) { return "secret", nil }, func(context.Context, string) { t.Fatal("unexpected key revocation") })
}

func expectWrite(t *testing.T, body string) func(*http.Request) {
	return func(r *http.Request) {
		t.Helper()
		require.Equal(t, "pw_stable", r.Header.Get("Idempotency-Key"))
		data, err := io.ReadAll(r.Body)
		require.NoError(t, err)
		require.JSONEq(t, body, string(data))
	}
}

func TestFeaturePermissions(t *testing.T) {
	for _, test := range []struct {
		network                  string
		stats, comments, reviews bool
	}{
		{"instagram", true, true, false}, {"facebook", true, true, true},
		{"x", true, true, false}, {"bluesky", true, true, false}, {"tiktok", true, true, false},
		{"linkedin", true, true, false}, {"threads", true, true, false}, {"youtube", true, true, false},
		{"pinterest", true, false, false}, {"googlebusiness", false, false, true},
		{"telegram", false, false, false}, {"slack", false, false, false}, {"whatsapp", false, false, false}, {"snapchat", true, false, false}, {"discord", false, false, false},
	} {
		t.Run(test.network, func(t *testing.T) {
			f := mockAccount(t, test.network)
			require.Equal(t, test.stats, f.AnalyticsSupport().Content)
			require.Equal(t, test.comments, f.EngagementSupport().Enabled)
			require.Equal(t, test.reviews, len(f.AccountActivitySupport()) > 0)
		})
	}
	f := mockAccount(t, "instagram")
	a := access{DisabledResourceGroups: []string{"analytics"}}
	f.state.FeatureAccess = a.features(map[string]string{"comments": "missing", "comments_read": "granted"}, true, true)
	require.False(t, f.AnalyticsSupport().Account)
	require.True(t, f.EngagementSupport().Enabled)
	require.False(t, f.EngagementSupport().CanReply)
	_, err := f.ReplyToComment(t.Context(), "", "user", "dest:post:comment", "answer")
	require.ErrorIs(t, err, ErrForbidden)
}

func TestMetricsSelectExactScopeAndExcludeUnavailableValues(t *testing.T) {
	f := mockAccount(t, "x",
		exchange{request: "GET /v2/metrics/accounts?accountId=dest", status: 200, body: `{"data":[{"accountId":"dest","profileId":"p1","platform":"twitter","metrics":{"followers":37,"following":null,"postCount":100}}]}`},
		exchange{request: "GET /v2/metrics/posts?platformPostId=123", status: 200, body: `{"data":[
   {"accountId":"other","profileId":"p1","platform":"twitter","platformPostId":"123","syncStatus":"synced","metrics":{"likes":500}},
   {"accountId":"dest","profileId":"p2","platform":"twitter","platformPostId":"123","syncStatus":"synced","metrics":{"likes":999}},
   {"accountId":"dest","profileId":"p1","platform":"twitter","platformPostId":"123","syncStatus":"synced","metrics":{"likes":6,"comments":0,"shares":null,"engagement":8,"engagementRate":5.2}}]}`},
		exchange{request: "GET /v2/metrics/posts?platformPostId=123", status: 200, body: `{"data":[{"accountId":"dest","profileId":"p1","platform":"twitter","platformPostId":"123","syncStatus":"pending","metrics":{"likes":0}}]}`},
	)
	got, err := f.FetchAccountAnalytics(t.Context(), "", platform.AccountAnalyticsRequest{AccountID: "user"})
	require.NoError(t, err)
	require.Equal(t, platform.AnalyticsValues{"followers": 37}, got)
	input := platform.ContentAnalyticsRequest{AccountID: "user", ExternalIDs: []string{"123"}}
	got, err = f.FetchContentAnalytics(t.Context(), "", input)
	require.NoError(t, err)
	require.Equal(t, platform.AnalyticsValues{"likes": 6, "comments": 0, "engagements": 8}, got)
	_, err = f.FetchContentAnalytics(t.Context(), "", input)
	var unavailable *platform.AnalyticsError
	require.ErrorAs(t, err, &unavailable)
	require.Equal(t, platform.AnalyticsStatusPending, unavailable.Status)
}

func TestCommentPagesAndScopedWrites(t *testing.T) {
	ctx := platform.WithWriteKey(t.Context(), "pw_stable")
	f := mockAccount(t, "facebook",
		exchange{request: "GET /v2/comments?accountId=dest&limit=100&postId=post", status: 200, body: `{"pagination":{"hasMore":false},"data":[{"platform":"facebook","id":"dest:post:1","message":"Hello","canReply":true,"canHide":true,"canLike":true,"repliesHasMore":true,"replies":[{"platform":"facebook","id":"dest:post:2","message":"Thanks"}]}]}`},
		exchange{request: "GET /v2/comments?accountId=dest&limit=100&parentCommentId=dest%3Apost%3A1&postId=post", status: 200, body: `{"pagination":{"hasMore":false},"data":[{"platform":"facebook","id":"dest:post:2"},{"platform":"facebook","id":"dest:post:3","message":"Me too"}]}`},
		exchange{request: "POST /v2/comments/dest:post:1/replies", status: 201, check: expectWrite(t, `{"text":"Hi!"}`), body: `{"platform":"facebook","id":"dest:post:4","isReply":true}`},
		exchange{request: "PATCH /v2/comments/dest:post:1", status: 200, body: `{"platform":"facebook","id":"dest:post:1","hidden":true}`},
		exchange{request: "PATCH /v2/comments/dest:post:1", status: 200, body: `{"platform":"facebook","id":"dest:post:1","liked":false}`},
		exchange{request: "DELETE /v2/comments/dest:post:1", status: 200, body: `{"platform":"facebook","id":"dest:post:1"}`},
	)
	comments, err := f.ListComments(ctx, "", "user", "post")
	require.NoError(t, err)
	require.Len(t, comments, 3)
	require.True(t, comments[0].CanReply)
	require.False(t, comments[1].CanReply)
	require.Equal(t, comments[0].ID, comments[2].ParentID)
	_, err = f.ReplyToComment(ctx, "", "user", "other:post:1", "Hi!")
	require.ErrorIs(t, err, ErrForbidden)
	id, err := f.ReplyToComment(ctx, "", "user", "dest:post:1", "Hi!")
	require.NoError(t, err)
	require.Equal(t, "dest:post:4", id)
	require.NoError(t, f.HideComment(ctx, "", "user", "dest:post:1"))
	require.Error(t, f.LikeComment(ctx, "", "user", "dest:post:1"))
	require.NoError(t, f.DeleteComment(ctx, "", "user", "dest:post:1"))
}

func TestReviewReplyIsBoundToLocation(t *testing.T) {
	ctx := platform.WithWriteKey(t.Context(), "pw_stable")
	const reviewBody = `{"accountId":"dest","id":"dest:123","platform":"googlebusiness","reviewer":{"name":"Sam"},"text":"Great","rating":5,"createdAt":"2026-11-11T12:00:00Z","hasReply":false}`
	f := mockAccount(t, "googlebusiness",
		exchange{request: "GET /v2/reviews?accountId=dest&limit=50", status: 200, body: `{"data":[` + reviewBody + `],"pagination":{"hasMore":false}}`},
		exchange{request: "POST /v2/reviews/dest:123/replies", status: 200, body: strings.Replace(reviewBody, `"hasReply":false`, `"hasReply":true,"reply":{"text":"Thank you"}`, 1)},
		exchange{request: "DELETE /v2/reviews/dest:123/replies", status: 200, body: reviewBody},
	)
	page, err := f.ListAccountActivity(ctx, "", "user", platform.AccountActivityRequest{Feed: "reviews"})
	require.NoError(t, err)
	require.Equal(t, 5, *page.Items[0].Subject.Review.Stars)
	_, err = f.SetReviewReply(ctx, "", "user", "foreign:123", "Thank you")
	require.ErrorIs(t, err, ErrForbidden)
	reply, err := f.SetReviewReply(ctx, "", "user", "dest:123", "Thank you")
	require.NoError(t, err)
	require.Equal(t, "Thank you", reply.Text)
	require.NoError(t, f.DeleteReviewReply(ctx, "", "user", "dest:123"))
}

func TestCommentAccountMismatchAndSecretEchoFailClosed(t *testing.T) {
	for _, body := range []string{
		`{"id":"another:p:1","platform":"instagram"}`,
		`{"id":"dest:p:1","platform":"instagram","message":"s\u0065cret"}`,
	} {
		f := mockAccount(t, "instagram", exchange{request: "GET /v2/comments?accountId=dest&limit=100&postId=p", status: 200, body: `{"data":[` + body + `],"pagination":{"hasMore":false}}`})
		rows, err := f.ListComments(t.Context(), "", "user", "p")
		require.ErrorIs(t, err, errResponse)
		require.Empty(t, rows)
	}
}

func TestGoogleBusinessLocationInsights(t *testing.T) {
	start := time.Date(2026, 11, 2, 10, 0, 0, 0, time.UTC)
	input := platform.AccountAnalyticsRequest{AccountID: "user", ReportingPeriodStart: start, ReportingPeriodEnd: start.AddDate(0, 0, 3)}
	body := `{"meta":{"entity":"insights","accountId":"dest","platform":"googlebusiness","groupBy":"none","granularity":"total","fromDate":"2026-11-02","toDate":"2026-11-04"},"data":[{"metrics":{"websiteClicks":12,"calls":null,"directions":0}}]}`
	for _, scoped := range []bool{true, false} {
		response := body
		if !scoped {
			response = strings.Replace(body, "dest", "another", 1)
		}
		f := mockAccount(t, "googlebusiness", exchange{request: "GET /v2/metrics/insights?accountId=dest&fromDate=2026-11-02&granularity=total&toDate=2026-11-04", status: 200, body: response}).ForAccount()
		require.True(t, f.AnalyticsSupport().Account)
		require.False(t, f.AnalyticsSupport().Content)
		vals, err := f.FetchAccountAnalytics(t.Context(), "", input)
		if !scoped {
			require.Error(t, err)
			require.Empty(t, vals)
			continue
		}
		require.NoError(t, err)
		require.Equal(t, platform.AnalyticsValues{"websiteClicks": 12, "directions": 0}, vals)
	}
}

func TestReviewWriteDistinguishesDenialFromAmbiguousTimeout(t *testing.T) {
	ctx := platform.WithWriteKey(t.Context(), "pw_stable")
	f := mockAccount(t, "googlebusiness",
		exchange{request: "POST /v2/reviews/dest:123/replies", status: 403},
		exchange{request: "DELETE /v2/reviews/dest:123/replies", status: 0})
	_, err := f.SetReviewReply(ctx, "", "user", "dest:123", "Thanks")
	var failure *platform.HTTPError
	require.ErrorAs(t, err, &failure)
	require.Equal(t, http.StatusForbidden, failure.StatusCode)
	require.ErrorIs(t, err, ErrForbidden)
	err = f.DeleteReviewReply(ctx, "", "user", "dest:123")
	require.ErrorIs(t, err, errRequest)
	require.NotErrorAs(t, err, &failure)
}
