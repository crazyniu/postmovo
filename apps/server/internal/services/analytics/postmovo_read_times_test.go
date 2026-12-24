package analytics

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/platform"
	"github.com/stretchr/testify/require"
)

func TestContentCadenceSlowsDownAndEndsPerNetwork(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		rendition models.Rendition
		age, want time.Duration
	}{
		"new post":                     {models.Rendition{Platform: "bluesky"}, time.Hour, time.Hour},
		"first day":                    {models.Rendition{Platform: "bluesky"}, 10 * time.Hour, 3 * time.Hour},
		"first days":                   {models.Rendition{Platform: "bluesky"}, 2 * day, 12 * time.Hour},
		"first week":                   {models.Rendition{Platform: "bluesky"}, 5 * day, day},
		"first month":                  {models.Rendition{Platform: "bluesky"}, 20 * day, 3 * day},
		"first year":                   {models.Rendition{Platform: "bluesky"}, 100 * day, 14 * day},
		"last read of the first year":  {models.Rendition{Platform: "bluesky"}, 352 * day, 0},
		"X on its first day":           {models.Rendition{Platform: "x"}, 3 * time.Hour, day},
		"X on its second day":          {models.Rendition{Platform: "x"}, 27 * time.Hour, 3 * day},
		"X ends after the third time":  {models.Rendition{Platform: "x"}, 99 * time.Hour, 0},
		"YouTube never ends":           {models.Rendition{Platform: "youtube"}, 800 * day, 14 * day},
		"Pinterest within its 90 days": {models.Rendition{Platform: "pinterest"}, 60 * day, 14 * day},
		"Pinterest ends with them":     {models.Rendition{Platform: "pinterest"}, 80 * day, 0},
		"a story in its day":           {models.Rendition{Platform: "instagram", Profile: "story"}, 10 * time.Hour, 3 * time.Hour},
		"a story ends with its day":    {models.Rendition{Platform: "facebook", OutputProfile: "facebook.story"}, 21 * time.Hour, 0},
	} {
		t.Run(name, func(t *testing.T) {
			require.Equal(t, test.want, contentCadence(test.rendition, test.age))
		})
	}
}

// noXPlan is a workspace whose plan has no posts on X.
type noXPlan struct{}

func (noXPlan) ReadsX(context.Context, string) (bool, error) { return false, nil }

type noXGate struct{ alwaysEnabledGate }

func (noXGate) Plans() any { return noXPlan{} }

func TestNumbersOnXAreReadAsRarelyAsTheyArePaidFor(t *testing.T) {
	t.Parallel()
	db := newAnalyticsTestDB(t)
	account := seedAnalyticsAccount(t, db, "")
	now := time.Date(2026, 9, 1, 12, 0, 0, 0, time.UTC)
	service := NewService(db, staticTokenSource{})
	service.now = func() time.Time { return now }
	for _, network := range []string{"x", "test"} {
		service.SetProvider(network, &fakeAnalyticsAdapter{support: platform.AnalyticsSupport{Account: true, Content: true}})
	}
	queued := func(gate FeatureGate, network string, age time.Duration, force bool) (post, channel bool) {
		t.Helper()
		service.SetFeatureGate(gate)
		_, err := db.NewDelete().Model((*models.Job)(nil)).Where("TRUE").Exec(t.Context())
		require.NoError(t, err)
		account.Platform = network
		rendition := models.Rendition{ID: "post", Platform: network, SocialAccountID: account.ID, PublishedAt: now.Add(-age)}
		post, err = service.enqueueRenditionJob(t.Context(), rendition, account, force, now)
		require.NoError(t, err)
		channel, err = service.enqueueAccountJob(t.Context(), account, force, now)
		require.NoError(t, err)
		return post, channel
	}
	for name, test := range map[string]struct {
		gate          FeatureGate
		network       string
		age           time.Duration
		force         bool
		post, channel bool
	}{
		"a new post elsewhere":            {alwaysEnabledGate{}, "test", time.Hour, false, true, true},
		"a new post on X waits":           {alwaysEnabledGate{}, "x", time.Hour, false, false, true},
		"unless somebody asks for it":     {alwaysEnabledGate{}, "x", time.Hour, true, true, true},
		"three hours later it is read":    {alwaysEnabledGate{}, "x", 3 * time.Hour, false, true, true},
		"a plan without X reads nothing":  {noXGate{}, "x", 3 * time.Hour, false, false, false},
		"also not when somebody asks":     {noXGate{}, "x", 3 * time.Hour, true, false, false},
		"but it reads the other networks": {noXGate{}, "test", 3 * time.Hour, false, true, true},
	} {
		post, channel := queued(test.gate, test.network, test.age, test.force)
		require.Equal(t, test.post, post, name)
		require.Equal(t, test.channel, channel, name)
	}
	require.Equal(t, 3*day, channelCadence("x"))
	require.Equal(t, day, channelCadence("test"))
}

func TestNumbersThatStayTheSameAreStillReadInTime(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		network     string
		pause, want time.Duration
		streak      int
	}{
		"changed":                      {"youtube", 12 * time.Hour, 12 * time.Hour, 0},
		"nobody saw a new video yet":   {"youtube", time.Hour, 2 * time.Hour, 5},
		"a video of two days":          {"youtube", 12 * time.Hour, day, 5},
		"a post in its first week":     {"threads", day, day, 5},
		"a post in its first month":    {"threads", 3 * day, 6 * day, 5},
		"an old video within the rule": {"youtube", 14 * day, longestPause, 5},
		"X, where every read is paid":  {"x", day, 8 * day, 5},
	} {
		t.Run(name, func(t *testing.T) {
			require.Equal(t, test.want, restingPause(test.network, test.pause, test.streak))
		})
	}
}

func TestLaterPostsAreReadWhenTheirTurnComes(t *testing.T) {
	t.Parallel()
	db := newAnalyticsTestDB(t)
	now := time.Date(2026, 11, 20, 12, 0, 0, 0, time.UTC)
	seeded := map[string]models.SocialAccount{}
	for _, network := range []string{"test", "x", "youtube", "unreadable"} {
		account := models.SocialAccount{ID: network + "-account", WorkspaceID: "workspace-1", Slug: network, Platform: network, AccountID: network, AccessTokenEnc: []byte("encrypted"), IsActive: true}
		_, err := db.NewInsert().Model(&account).Exec(t.Context())
		require.NoError(t, err)
		seeded[network] = account
	}
	for _, post := range []struct {
		id, network, delivery, profile string
		age                            time.Duration
		next                           time.Time
		unread                         bool
	}{
		{id: "due", network: "test", age: 40 * day, next: now.Add(-time.Hour)},
		{id: "waits-longest", network: "test", age: 40 * day, next: now.Add(-day)},
		{id: "never-read", network: "test", age: 9 * day, unread: true},
		{id: "not-yet", network: "test", age: 40 * day, next: now.Add(time.Hour)},
		{id: "finished", network: "test", age: 40 * day},
		{id: "older-than-a-year", network: "test", age: 400 * day, next: now.Add(-time.Hour)},
		{id: "first-week", network: "test", age: 2 * day, next: now.Add(-time.Hour)},
		{id: "by-a-person", network: "test", delivery: models.DeliveryReminder, age: 40 * day, unread: true},
		{id: "a-story", network: "test", profile: "story", age: 40 * day, unread: true},
		{id: "paid-reads", network: "x", age: 9 * day, next: now.Add(-time.Hour)},
		{id: "old-video", network: "youtube", age: 700 * day, next: now.Add(-2 * day)},
		{id: "no-numbers-here", network: "unreadable", age: 40 * day, unread: true},
	} {
		account := seeded[post.network]
		publication := models.Publication{ID: post.id, WorkspaceID: "workspace-1", CreatedByID: "user-1", Status: models.PublicationStatusPublished, ActualRunAt: now.Add(-post.age)}
		rendition := models.Rendition{ID: post.id, PublicationID: post.id, SocialAccountID: account.ID, Platform: account.Platform, Profile: post.profile, DeliveryMode: post.delivery, Status: models.RenditionStatusPublished, PublishedAt: now.Add(-post.age)}
		rows := []any{&publication, &rendition}
		if !post.unread {
			rows = append(rows, &models.AnalyticsSyncState{ID: stateID(subjectRendition, post.id), WorkspaceID: "workspace-1", SubjectType: subjectRendition, SubjectID: post.id, SocialAccountID: account.ID, Platform: account.Platform, Status: string(platform.AnalyticsStatusOK), NextSyncAt: post.next})
		}
		for _, row := range rows {
			_, err := db.NewInsert().Model(row).Exec(t.Context())
			require.NoError(t, err)
		}
	}
	service := NewService(db, staticTokenSource{})
	service.SetFeatureGate(alwaysEnabledGate{})
	readable := &fakeAnalyticsAdapter{support: platform.AnalyticsSupport{Content: true}}
	for _, network := range []string{"test", "x", "youtube"} {
		service.SetProvider(network, readable)
	}
	service.SetProvider("unreadable", &fakeAnalyticsAdapter{support: platform.AnalyticsSupport{Account: true}})

	accounts := make([]models.SocialAccount, 0, len(seeded))
	for _, account := range seeded {
		accounts = append(accounts, account)
	}
	later, err := service.listLaterRenditions(t.Context(), "workspace-1", accounts, now)
	require.NoError(t, err)
	ids := make([]string, 0, len(later))
	for _, rendition := range later {
		ids = append(ids, rendition.ID)
	}
	require.Equal(t, []string{"never-read", "old-video", "waits-longest", "due"}, ids)
}

func TestARestingPostKeepsWithinTheRetentionOfItsNumbers(t *testing.T) {
	t.Parallel()
	db := newAnalyticsTestDB(t)
	account := seedAnalyticsAccount(t, db, "")
	service := NewService(db, staticTokenSource{})
	now := time.Date(2026, 9, 1, 12, 0, 0, 0, time.UTC)
	service.now = func() time.Time { return now }
	for range 4 {
		require.NoError(t, service.recordSuccess(t.Context(), subjectAccount, account.ID, account, "", "", platform.AnalyticsValues{platform.MetricViews: 7}, nil, 14*day))
		now = now.Add(longestPause)
	}
	state, err := service.loadState(t.Context(), subjectAccount, account.ID)
	require.NoError(t, err)
	require.Equal(t, 3, state.UnchangedStreak)
	require.Equal(t, now, state.NextSyncAt)
}

func TestNetworksAreNotAskedAfterTheirWindow(t *testing.T) {
	t.Parallel()
	db := newAnalyticsTestDB(t)
	account := seedAnalyticsAccount(t, db, "")
	now := time.Date(2026, 9, 1, 12, 0, 0, 0, time.UTC)
	post := seedAnalyticsPublication(t, db, account.WorkspaceID, "story", now.Add(-day))
	_, err := db.NewInsert().Model(&models.Rendition{ID: "story", PublicationID: post.ID, SocialAccountID: account.ID, Platform: account.Platform, Profile: "story", Status: models.RenditionStatusPublished, ExternalID: "1"}).Exec(t.Context())
	require.NoError(t, err)
	adapter := &fakeAnalyticsAdapter{support: platform.AnalyticsSupport{Content: true}, content: platform.AnalyticsValues{platform.MetricViews: 3}}
	service := NewService(db, staticTokenSource{})
	service.now = func() time.Time { return now }
	service.SetFeatureGate(alwaysEnabledGate{})
	service.SetProvider("test", adapter)

	require.NoError(t, service.syncRendition(t.Context(), "story"))
	require.Zero(t, adapter.contentCalls, "a story's numbers are gone after a day")
	queued, err := service.RefreshPost(t.Context(), account.WorkspaceID, post.ID)
	require.NoError(t, err)
	require.Zero(t, queued)
}

func TestNumbersThatWereNeverReadHaveNoTime(t *testing.T) {
	t.Parallel()
	answer, err := json.Marshal(ContentOverview{Status: "pending", PublishedAt: time.Date(2026, 12, 24, 10, 0, 0, 0, time.UTC)})
	require.NoError(t, err)
	require.NotContains(t, string(answer), "0001-01-01")
	require.NotContains(t, string(answer), "collected_at")
}
