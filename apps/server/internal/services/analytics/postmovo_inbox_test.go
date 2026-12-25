package analytics

import (
	"testing"
	"time"

	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/testdb"
	"github.com/stretchr/testify/require"
)

func TestInboxCountsCommentsAndTheirReplies(t *testing.T) {
	t.Parallel()
	db := testdb.New(t)
	now := time.Date(2026, 10, 14, 12, 0, 0, 0, time.UTC)
	insert := func(row any) {
		_, err := db.NewInsert().Model(row).Exec(t.Context())
		require.NoError(t, err)
	}
	insert(&models.Organization{ID: "organization", Name: "Inbox"})
	insert(&models.Workspace{ID: "workspace", OrganizationID: "organization", Name: "Inbox", Timezone: "Asia/Taipei"})
	for _, network := range []string{"instagram", "youtube"} {
		insert(&models.SocialAccount{ID: network, WorkspaceID: "workspace", Platform: network, AccountUsername: "person", IsActive: true, AccessTokenEnc: []byte("fixture-token")})
	}
	comment := func(id, network string, at time.Time, change func(*models.EngagementItem)) {
		item := &models.EngagementItem{ID: id, WorkspaceID: "workspace", Kind: "comment", SocialAccountID: network, Platform: network, RemoteID: id, RemoteCreatedAt: at, LastSeenAt: now}
		if change != nil {
			change(item)
		}
		insert(item)
	}
	replied := func(after time.Duration) func(*models.EngagementItem) {
		return func(item *models.EngagementItem) {
			item.RepliedAt = item.RemoteCreatedAt.Add(after)
			item.ReadAt = item.RepliedAt
		}
	}
	// 17:00 on Monday in UTC is one o'clock on Tuesday in Taipei.
	late := time.Date(2026, 10, 5, 17, 0, 0, 0, time.UTC)
	comment("fast", "instagram", late, replied(30*time.Minute))
	comment("slow", "instagram", late.Add(time.Hour), replied(5*24*time.Hour))
	comment("marked", "instagram", late.Add(2*time.Hour), func(item *models.EngagementItem) { item.ReadAt = now })
	comment("waiting", "youtube", now.Add(-time.Hour), nil)
	comment("next-day", "youtube", now.AddDate(0, 0, -3), replied(6*time.Hour))
	comment("before", "youtube", now.AddDate(0, 0, -40), replied(time.Hour))
	// Not comments of other people.
	comment("ours", "youtube", late, func(item *models.EngagementItem) { item.IsOurs = true })
	comment("mention", "youtube", late, func(item *models.EngagementItem) { item.Kind = "mention" })
	comment("deleted", "youtube", late, func(item *models.EngagementItem) { item.DeletedAt = now })
	service := NewService(db, nil)
	service.now = func() time.Time { return now }

	inbox, err := service.Inbox(t.Context(), "workspace", InboxOptions{Days: 30})
	require.NoError(t, err)
	minutes := func(value int) *int { return &value }
	require.Equal(t, InboxNumbers{Received: 5, Replied: 3, Answered: 4, MedianResponseMinutes: minutes(360)}, inbox.Total)
	require.Equal(t, &InboxNumbers{Received: 1, Replied: 1, Answered: 1, MedianResponseMinutes: minutes(60)}, inbox.Previous)
	require.Equal(t, []InboxDay{
		{"2026-10-06", InboxNumbers{Received: 3, Replied: 2, Answered: 3, MedianResponseMinutes: minutes(3615)}},
		{"2026-10-11", InboxNumbers{Received: 1, Replied: 1, Answered: 1, MedianResponseMinutes: minutes(360)}},
		{"2026-10-14", InboxNumbers{Received: 1}},
	}, inbox.Days)
	require.Equal(t, []InboxPlatform{
		{"instagram", InboxNumbers{Received: 3, Replied: 2, Answered: 3, MedianResponseMinutes: minutes(3615)}},
		{"youtube", InboxNumbers{Received: 2, Replied: 1, Answered: 1, MedianResponseMinutes: minutes(360)}},
	}, inbox.Platforms)
	require.Equal(t, []InboxChannel{
		{"instagram", InboxNumbers{Received: 3, Replied: 2, Answered: 3, MedianResponseMinutes: minutes(3615)}},
		{"youtube", InboxNumbers{Received: 2, Replied: 1, Answered: 1, MedianResponseMinutes: minutes(360)}},
	}, inbox.Channels)
	require.Equal(t, []InboxHour{{0, 20, 1}, {2, 1, 1}, {2, 2, 1}, {2, 3, 1}, {3, 19, 1}}, inbox.Hours)
	require.Equal(t, []InboxResponseTime{{1, 1}, {4, 0}, {24, 1}, {72, 0}, {0, 1}}, inbox.ResponseTimes)

	one, err := service.Inbox(t.Context(), "workspace", InboxOptions{Days: 0, AccountIDs: []string{"instagram"}})
	require.NoError(t, err)
	require.Nil(t, one.Previous)

	_, err = service.Inbox(t.Context(), "workspace", InboxOptions{Days: 12})
	require.ErrorIs(t, err, ErrInvalidRange)
}
