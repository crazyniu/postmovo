package engagement

import (
	"context"
	"testing"

	"github.com/openpost/backend/internal/models"
	"github.com/stretchr/testify/require"
)

type closedGate struct{}

func (closedGate) IsEffectiveEnabled(context.Context, string, string) (bool, error) {
	return false, nil
}

// The Community page offers to turn comments on for every channel listed as
// "disabled". A network without comments and a disconnected channel cannot.
func TestSyncStatesLeaveOutChannelsWithoutComments(t *testing.T) {
	t.Parallel()
	s := admissionTestService(t)
	s.SetProvider("bluesky", &moderationProvider{})
	s.SetFeatureGate(closedGate{})
	for _, row := range []any{
		&models.SocialAccount{ID: "blog", WorkspaceID: "w", Platform: "wordpress", AccountID: "blog", Slug: "blog", AccessTokenEnc: []byte("token"), IsActive: true},
		&models.Rendition{ID: "article", PublicationID: "p", SocialAccountID: "blog", Platform: "wordpress", TargetKey: "wordpress", Status: models.RenditionStatusPublished, ExternalID: "remote-article"},
		// Stored by an earlier version.
		&models.EngagementSyncState{ID: "old", RenditionID: "article", WorkspaceID: "w", SocialAccountID: "blog", Platform: "wordpress", Status: "disabled", ErrorCode: "feature_disabled"},
	} {
		_, err := s.db.NewInsert().Model(row).Exec(t.Context())
		require.NoError(t, err)
	}
	_, err := s.db.NewUpdate().Model((*models.Rendition)(nil)).Set("external_id='remote-post'").Where("id='r'").Exec(t.Context())
	require.NoError(t, err)
	actor := Actor{UserID: "u"}
	platforms := func() []string {
		states, err := s.ListEngagementSyncStates(t.Context(), actor, "w")
		require.NoError(t, err)
		names := make([]string, 0, len(states))
		for _, state := range states {
			names = append(names, state.Platform+":"+state.Status)
		}
		return names
	}

	_, err = s.RefreshWorkspace(t.Context(), actor, "w", true)
	require.NoError(t, err)
	require.Equal(t, []string{"bluesky:disabled"}, platforms())

	_, err = s.db.NewUpdate().Model((*models.SocialAccount)(nil)).Set("is_active = FALSE").Where("id='a'").Exec(t.Context())
	require.NoError(t, err)
	require.Empty(t, platforms())
}
