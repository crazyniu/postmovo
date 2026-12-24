package publisher

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/openpost/backend/internal/models"
)

// The calendar and the lists show a post when it went out. Trying one account
// again later must not move the others there.
func TestAnotherTryKeepsWhenThePostWentOut(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		reason string
		kept   bool
	}{
		"first try":   {"", false},
		"another try": {"X did not answer.", true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			srv := newPublisherLifecycleTestServer(t, &fakePublisherAdapter{externalID: "post"})
			planned := time.Now().UTC().Add(-3 * time.Hour).Truncate(time.Second)
			_, err := srv.db.NewUpdate().Model((*models.Publication)(nil)).
				Set("status = ?, actual_run_at = ?", models.PublicationStatusScheduled, planned).Where("id = ?", "publication-1").Exec(t.Context())
			require.NoError(t, err)
			_, err = srv.db.NewUpdate().Model((*models.Rendition)(nil)).
				Set("status = ?, error_message = ?", models.RenditionStatusScheduled, test.reason).Where("id = ?", "rendition-1").Exec(t.Context())
			require.NoError(t, err)

			require.NoError(t, srv.publishPublication(t))

			var post models.Publication
			require.NoError(t, srv.db.NewSelect().Model(&post).Where("id = ?", "publication-1").Scan(t.Context()))
			require.Equal(t, models.PublicationStatusPublished, post.Status)
			require.Equal(t, test.kept, post.ActualRunAt.Equal(planned), post.ActualRunAt)
		})
	}
}
