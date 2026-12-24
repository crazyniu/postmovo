package publisher

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/platform"
	"github.com/openpost/backend/internal/services/postmovoplans"
)

func TestAPostOnXCountsOnceItIsSent(t *testing.T) {
	for name, test := range map[string]struct {
		adapter *fakePublisherAdapter
		body    string
		calls   int
		used    int64
		failure string
	}{
		"sent":        {adapter: &fakePublisherAdapter{externalID: "sent"}, body: "Launch update", calls: 1, used: 1},
		"not taken":   {adapter: &fakePublisherAdapter{publishErr: &platform.HTTPError{StatusCode: 422}}, body: "Launch update", calls: 1},
		"with a link": {adapter: &fakePublisherAdapter{externalID: "sent"}, body: "Read example.com/news", failure: "X charges extra for posts with a link, and this one has example.com/news."},
	} {
		t.Run(name, func(t *testing.T) {
			srv := newPublisherLifecycleTestServer(t, test.adapter)
			plans := postmovoplans.NewService(srv.db)
			plans.Sell(time.Time{})
			require.NoError(t, plans.ApplySubscription(t.Context(), "org-1", postmovoplans.Subscription{
				Store: postmovoplans.StorePaddle, ID: "sub", Status: postmovoplans.StatusTrialing, UpdatedAt: time.Now(), RenewsAt: time.Now().AddDate(0, 0, 14),
			}, postmovoplans.Essentials, "monthly"))
			srv.service.SetEntitlement(plans)
			_, err := srv.db.NewUpdate().Model((*models.Rendition)(nil)).Set("body = ?", test.body).Where("id = 'rendition-1'").Exec(t.Context())
			require.NoError(t, err)

			require.NoError(t, srv.publishPublication(t))
			require.Equal(t, test.calls, test.adapter.publishCalls)
			standing, err := plans.Standing(t.Context(), "org-1")
			require.NoError(t, err)
			posts, err := plans.XPosts(t.Context(), standing)
			require.NoError(t, err)
			require.Equal(t, test.used, posts.Used)
			if test.failure != "" {
				var rendition models.Rendition
				require.NoError(t, srv.db.NewSelect().Model(&rendition).Where("id = 'rendition-1'").Scan(t.Context()))
				require.Equal(t, models.RenditionStatusFailed, rendition.Status)
				require.Equal(t, FailureBillingRequired, rendition.ErrorKind)
				require.Contains(t, rendition.ErrorMessage, test.failure)
			}
		})
	}
}
