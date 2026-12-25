package publisher

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/openpost/backend/internal/models"
)

// A destination with a text of its own is named after that text. A title
// somebody wrote stays.
func TestATitleFromTheTextFollowsTheTextThatIsSent(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct{ title, own, want string }{
		"shared text":         {"Launch update", "", "Launch update"},
		"own text":            {"Launch update", "Fresh **beans**\nCome by", "Fresh beans"},
		"nobody wrote one":    {"", "Fresh beans\nCome by", "Fresh beans"},
		"a title was written": {"We are live", "Fresh beans\nCome by", "We are live"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			adapter := &fakePublisherAdapter{externalID: "post"}
			srv := newPublisherLifecycleTestServer(t, adapter)
			_, err := srv.db.NewUpdate().Model((*models.Publication)(nil)).Set("title = ?", test.title).Where("id = ?", "publication-1").Exec(t.Context())
			require.NoError(t, err)
			_, err = srv.db.NewInsert().Model(&models.PublicationSegment{ID: "source", PublicationID: "publication-1", Body: "Launch update"}).Exec(t.Context())
			require.NoError(t, err)
			segment := models.RenditionSegment{ID: "output", RenditionID: "rendition-1", PublicationSegmentID: "source", Body: "Launch update", Status: models.RenditionStatusReady}
			if test.own != "" {
				segment.Body, segment.BodyOverride = test.own, &test.own
			}
			_, err = srv.db.NewInsert().Model(&segment).Exec(t.Context())
			require.NoError(t, err)
			require.NoError(t, srv.publishPublication(t))
			require.Equal(t, 1, adapter.publishCalls)
			require.Equal(t, test.want, adapter.lastRequest.Title)
		})
	}
}
