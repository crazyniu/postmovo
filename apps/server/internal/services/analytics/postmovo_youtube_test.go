package analytics

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/uptrace/bun"

	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/youtubepolicy"
)

func TestProgramsGetTheNumbersOfTheOtherNetworksOnly(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 11, 20, 12, 0, 0, 0, time.UTC)
	service, db := seedPostOnThreeChannels(t, now)
	person := t.Context()
	for _, change := range []struct {
		model  any
		column string
	}{
		{(*models.SocialAccount)(nil), "id"},
		{(*models.Rendition)(nil), "social_account_id"},
		{(*models.AnalyticsRenditionSnapshot)(nil), "social_account_id"},
		{(*models.AnalyticsSyncState)(nil), "social_account_id"},
	} {
		_, err := db.NewUpdate().Model(change.model).Set("platform = 'youtube'").Where("? = 'late-account'", bun.Ident(change.column)).Exec(person)
		require.NoError(t, err)
	}
	program := youtubepolicy.WithOutside(person)

	mine, err := service.Overview(person, "workspace-1", 7)
	require.NoError(t, err)
	require.Equal(t, 2, mine.Summary.Published)
	theirs, err := service.Overview(program, "workspace-1", 7)
	require.NoError(t, err)
	require.Equal(t, 1, theirs.Summary.Published)
	for _, item := range theirs.Content {
		require.NotEqual(t, "youtube", item.Platform)
	}
	for _, account := range theirs.Accounts {
		require.NotEqual(t, "youtube", account.Platform)
	}
	for _, day := range theirs.Trends.Views {
		for _, item := range day.Items {
			require.NotEqual(t, "youtube", item.Platform)
		}
	}
	// Asking for the channel by name does not help, and does not fall back to every channel.
	asked, err := service.OverviewWithOptions(program, "workspace-1", 7, OverviewOptions{AccountID: "late-account"})
	require.NoError(t, err)
	require.Zero(t, asked.Summary.Published)
	require.Empty(t, asked.Content)

	numbers, err := service.PostNumbers(program, "workspace-1", "post")
	require.NoError(t, err)
	require.Len(t, numbers.Renditions, 1)
	require.Equal(t, "early", numbers.Renditions[0].RenditionID)
	queued, err := service.RefreshPost(program, "workspace-1", "post")
	require.NoError(t, err)
	require.LessOrEqual(t, queued, 1, "a program does not make PostMovo read YouTube")
}
