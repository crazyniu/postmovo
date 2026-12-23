package accountfeatures

import (
	"context"
	"testing"

	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/platform"
	"github.com/openpost/backend/internal/testdb"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/bun"
)

type planDecision bool

func (d planDecision) Allowed(context.Context, string, string) (bool, error) { return bool(d), nil }

const youtubeScopes = "https://www.googleapis.com/auth/youtube https://www.googleapis.com/auth/youtube.readonly https://www.googleapis.com/auth/youtube.upload"

func seedYouTubeAccount(t *testing.T) *bun.DB {
	t.Helper()
	db := testdb.New(t)
	for _, row := range []any{
		&models.User{ID: "user-1", Email: "user@example.com"},
		&models.Organization{ID: "org-1", Name: "Org", CreatedByID: "user-1"},
		&models.Workspace{ID: "ws-1", OrganizationID: "org-1", Name: "Workspace"},
		&models.SocialAccount{
			ID: "account-1", WorkspaceID: "ws-1", Slug: "channel", Platform: "youtube", AccountID: "channel-1",
			AccessTokenEnc: []byte("token"), GrantedScopes: youtubeScopes, IsActive: true,
		},
	} {
		_, err := db.NewInsert().Model(row).Exec(t.Context())
		require.NoError(t, err)
	}
	return db
}

func TestCommentsNeedThePermissionTheStoredChoiceAndThePlan(t *testing.T) {
	t.Parallel()
	db := seedYouTubeAccount(t)
	providers := map[string]platform.Adapter{"youtube": platform.NewYouTubeAdapter("client", "secret", "https://example.com/callback")}
	service := NewService(db, providers, planDecision(true))
	enabled := func(service *Service) bool {
		t.Helper()
		on, err := service.IsEffectiveEnabled(t.Context(), "account-1", FeatureEngagement)
		require.NoError(t, err)
		return on
	}

	require.False(t, enabled(service), "the account did not grant the comment permission")
	_, err := db.NewUpdate().Model((*models.SocialAccount)(nil)).
		Set("granted_scopes = ?", youtubeScopes+" https://www.googleapis.com/auth/youtube.force-ssl").
		Where("id = ?", "account-1").Exec(t.Context())
	require.NoError(t, err)
	require.True(t, enabled(service), "comments are on until someone turns them off")
	require.False(t, enabled(NewService(db, providers, planDecision(false))), "the plan excludes comments")
	require.False(t, enabled(NewService(db, nil, nil)), "the network is not configured")

	choice := models.AccountFeature{SocialAccountID: "account-1", WorkspaceID: "ws-1", Feature: FeatureEngagement}
	_, err = db.NewInsert().Model(&choice).Exec(t.Context())
	require.NoError(t, err)
	require.False(t, enabled(service), "a stored choice turns comments off")
	choice.Enabled = true
	_, err = db.NewUpdate().Model(&choice).WherePK().Exec(t.Context())
	require.NoError(t, err)
	require.True(t, enabled(service))
}
