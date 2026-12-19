package analytics

import (
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/platform"
)

// A Facebook or Instagram post deleted outside PostMovo answers Graph's
// 100/33; Sent then says it is no longer on the network and Insights leaves
// it out instead of retrying every hour.
func TestMetaPostThatNoLongerExistsIsMarkedNotFound(t *testing.T) {
	t.Parallel()
	db := newAnalyticsTestDB(t)
	account := seedAnalyticsAccount(t, db, "")
	account.Platform = "facebook"
	_, err := db.NewUpdate().Model(&account).Column("platform").WherePK().Exec(t.Context())
	require.NoError(t, err)
	now := time.Date(2026, time.December, 20, 9, 0, 0, 0, time.UTC)
	publication := seedAnalyticsPublication(t, db, account.WorkspaceID, "fb-publication", now)
	rendition := &models.Rendition{ID: "fb-rendition", PublicationID: publication.ID, SocialAccountID: account.ID, Platform: "facebook", TargetKey: "facebook", Status: models.RenditionStatusPublished, ExternalID: "1405_99", CreatedAt: now, UpdatedAt: now}
	_, err = db.NewInsert().Model(rendition).Exec(t.Context())
	require.NoError(t, err)
	gone := platform.NewHTTPError(http.StatusBadRequest, nil, []byte(`{"error":{"message":"Object does not exist","type":"GraphMethodException","code":100,"error_subcode":33}}`))
	adapter := &fakeAnalyticsAdapter{support: platform.AnalyticsSupport{Account: true, Content: true}, contentErr: gone}
	service := NewService(db, staticTokenSource{})
	service.SetProvider("facebook", adapter)
	service.SetFeatureGate(alwaysEnabledGate{})
	service.now = func() time.Time { return now }

	require.NoError(t, service.syncRendition(t.Context(), rendition.ID))

	state, err := service.loadState(t.Context(), subjectRendition, rendition.ID)
	require.NoError(t, err)
	require.Equal(t, string(platform.AnalyticsStatusNotFound), state.Status)
	require.True(t, state.NextSyncAt.IsZero())

	require.NoError(t, service.recordFailure(t.Context(), subjectAccount, account.ID, account, adapter, gone))
	accountState, err := service.loadState(t.Context(), subjectAccount, account.ID)
	require.NoError(t, err)
	require.Equal(t, string(platform.AnalyticsStatusFailed), accountState.Status, "only posts read as gone; the account keeps retrying")
}
