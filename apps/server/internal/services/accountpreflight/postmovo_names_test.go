package accountpreflight

import (
	"context"
	"testing"
	"time"

	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/platform"
	"github.com/openpost/backend/internal/services/notifications"
	"github.com/stretchr/testify/require"
)

type namedAdapter struct {
	platform.Adapter
	profile platform.UserProfile
	calls   int
}

func (a *namedAdapter) GetProfile(context.Context, string) (*platform.UserProfile, error) {
	a.calls++
	return &a.profile, nil
}

func TestAccountsConnectedBeforeGetTheirDisplayNameOnce(t *testing.T) {
	db := preflightTestDB(t)
	ctx := t.Context()
	now := time.Date(2026, 12, 24, 12, 0, 0, 0, time.UTC)
	seedPreflightCandidate(t, db, now.Add(72*time.Hour))
	accounts := []models.SocialAccount{
		{ID: "person", WorkspaceID: "workspace-1", Slug: "person", Platform: "threads", AccountID: "42", AccountUsername: "littlejoy", CapabilityState: "{}", AccessTokenEnc: []byte("t"), IsActive: true, CreatedAt: now},
		{ID: "page", WorkspaceID: "workspace-1", Slug: "page", Platform: "facebook", AccountID: "page-9", AccountUsername: "Bakery", CapabilityState: "{}", AccessTokenEnc: []byte("t"), IsActive: true, CreatedAt: now},
	}
	_, err := db.NewInsert().Model(&accounts).Exec(ctx)
	require.NoError(t, err)
	person := &namedAdapter{profile: platform.UserProfile{ID: "42", Username: "littlejoy", DisplayName: "Little Joy"}}
	manager := &namedAdapter{profile: platform.UserProfile{ID: "7", DisplayName: "The Manager"}}
	service := NewService(db, preflightTokens{}, notifications.NewService(db))
	service.now = func() time.Time { return now }
	service.SetProvider("threads", person)
	service.SetProvider("facebook", manager)

	require.NoError(t, service.HandleJob(ctx, JobType))
	require.NoError(t, service.HandleJob(ctx, JobType))

	names := map[string]string{}
	var stored []models.SocialAccount
	require.NoError(t, db.NewSelect().Model(&stored).Scan(ctx))
	for _, account := range stored {
		names[account.ID] = account.DisplayName
	}
	require.Equal(t, "Little Joy", names["person"])
	require.Equal(t, "Bakery", names["page"], "the person who manages a Page doesn't name it")
	require.Equal(t, 1, person.calls)
	require.Equal(t, 1, manager.calls, "an account is asked once, whatever it answers")
}
