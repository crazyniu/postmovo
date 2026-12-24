package publisher

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/postmovoplans"
)

func TestAnOrganizationWithoutAPlanPostsNothing(t *testing.T) {
	adapter := &fakePublisherAdapter{externalID: "sent"}
	srv := newPublisherLifecycleTestServer(t, adapter)
	plans := postmovoplans.NewService(srv.db)
	plans.Sell(time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC))
	srv.service.SetEntitlement(plans)

	require.NoError(t, srv.publishPublication(t), "the post failed for good, so the job is done")
	require.Zero(t, adapter.publishCalls)
	var rendition models.Rendition
	require.NoError(t, srv.db.NewSelect().Model(&rendition).Where("id = 'rendition-1'").Scan(t.Context()))
	require.Equal(t, models.RenditionStatusFailed, rendition.Status)
	require.Equal(t, FailureBillingRequired, rendition.ErrorKind)
}
