package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/openpost/backend/internal/jobregistry"
	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/entitlements"
	"github.com/openpost/backend/internal/services/postmovofeeds"
)

// fakeFeeds serves fixed feed documents by address; unknown addresses fail
// the way the workflow source reader words it.
type fakeFeeds struct {
	mu    sync.Mutex
	feeds map[string]postmovofeeds.FeedDocument
}

func (f *fakeFeeds) ReadFeed(_ context.Context, address string) (postmovofeeds.FeedDocument, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	document, ok := f.feeds[address]
	if !ok {
		return postmovofeeds.FeedDocument{}, errors.New("this address did not return a readable RSS or Atom feed")
	}
	return document, nil
}

func (f *fakeFeeds) set(address string, document postmovofeeds.FeedDocument) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.feeds[address] = document
}

func TestFeeds(t *testing.T) {
	t.Parallel()
	authenticator := workspaceTestAuthenticator{
		"web-token":    {UserID: "user-1", Email: "user@example.com"},
		"viewer-token": {UserID: "viewer-1", Email: "viewer@example.com"},
	}
	srv := newWorkspaceTestServerWithAuthenticator(t, entitlements.NewSelfHostedService(), authenticator)
	seedWorkspaceUserAndMember(t, srv.db, "user-1", "user@example.com", models.WorkspaceRoleAdmin)
	ctx := t.Context()
	_, err := srv.db.NewInsert().Model(&models.User{ID: "viewer-1", Email: "viewer@example.com", PasswordHash: "hash", CreatedAt: time.Now().UTC()}).Exec(ctx)
	require.NoError(t, err)
	_, err = srv.db.NewInsert().Model(&models.WorkspaceMember{WorkspaceID: "ws-1", UserID: "viewer-1", Role: models.WorkspaceRoleViewer}).Exec(ctx)
	require.NoError(t, err)
	_, err = srv.db.NewInsert().Model(&models.Workspace{ID: "ws-2", OrganizationID: "org-1", Name: "Second"}).Exec(ctx)
	require.NoError(t, err)
	_, err = srv.db.NewInsert().Model(&models.WorkspaceMember{WorkspaceID: "ws-2", UserID: "user-1", Role: models.WorkspaceRoleAdmin}).Exec(ctx)
	require.NoError(t, err)

	older := time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)
	newer := older.Add(24 * time.Hour)
	reader := &fakeFeeds{feeds: map[string]postmovofeeds.FeedDocument{
		"https://devs.example/feed": {Title: "Dev news", SiteURL: "https://devs.example", Items: []postmovofeeds.FeedEntry{
			{GUID: "b", Title: "Newer story", Excerpt: "Second", URL: "https://devs.example/b", PublishedAt: &newer},
			{GUID: "a", Title: "Older story", Excerpt: "First", URL: "https://devs.example/a", PublishedAt: &older},
		}},
	}}
	NewFeedsHandler(srv.db, authenticator, reader).RegisterRoutes(srv.api)

	add := func(workspace, address, token string) *httptest.ResponseRecorder {
		return srv.postJSON(t, "/api/v1/feeds", map[string]any{"workspace_id": workspace, "url": address}, token)
	}
	items := func(query string) []models.ContentFeedItem {
		t.Helper()
		rec := srv.getJSON(t, "/api/v1/feeds/items?workspace_id=ws-1"+query, "viewer-token")
		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		var out struct{ Items []models.ContentFeedItem }
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &out))
		return out.Items
	}

	rec := add("ws-1", "  https://devs.example/feed ", "web-token")
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	var feed models.ContentFeed
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &feed))
	require.Equal(t, "Dev news", feed.Title)
	require.NotNil(t, feed.FetchedAt)

	require.Equal(t, http.StatusConflict, add("ws-1", "https://devs.example/feed", "web-token").Code)
	require.Equal(t, http.StatusForbidden, add("ws-1", "https://other.example/feed", "viewer-token").Code)
	require.Equal(t, http.StatusBadRequest, add("ws-1", "file:///etc/passwd", "web-token").Code)
	bad := add("ws-1", "https://not-a-feed.example/", "web-token")
	require.Equal(t, http.StatusBadRequest, bad.Code)
	require.Contains(t, bad.Body.String(), "readable RSS or Atom feed", "the reason reaches the person")

	list := srv.getJSON(t, "/api/v1/feeds?workspace_id=ws-1", "viewer-token")
	require.Equal(t, http.StatusOK, list.Code, list.Body.String())
	var feeds struct{ Feeds []FeedSummary }
	require.NoError(t, json.Unmarshal(list.Body.Bytes(), &feeds))
	require.Len(t, feeds.Feeds, 1, "a feed that could not be read is not kept")
	require.Equal(t, 2, feeds.Feeds[0].ItemCount)

	got := items("")
	require.Len(t, got, 2)
	require.Equal(t, []string{"Newer story", "Older story"}, []string{got[0].Title, got[1].Title}, "newest first")

	jobs, err := srv.db.NewSelect().Model((*models.Job)(nil)).Where("type = ? AND status = 'pending'", jobregistry.TypePostmovoFeedRefresh).Count(ctx)
	require.NoError(t, err)
	require.EqualValues(t, 1, jobs, "adding a feed queues its hourly read")

	// A refresh stores new items and edits, and queues no second chain.
	third := newer.Add(time.Hour)
	reader.set("https://devs.example/feed", postmovofeeds.FeedDocument{Title: "Dev news", Items: []postmovofeeds.FeedEntry{
		{GUID: "c", Title: "Newest story", URL: "https://devs.example/c", PublishedAt: &third},
		{GUID: "b", Title: "Newer story, edited", URL: "https://devs.example/b", PublishedAt: &newer},
	}})
	refresh := srv.postJSON(t, "/api/v1/feeds/"+feed.ID+"/refresh", map[string]any{"workspace_id": "ws-1"}, "web-token")
	require.Equal(t, http.StatusOK, refresh.Code, refresh.Body.String())
	got = items("&feed_id=" + feed.ID)
	require.Equal(t, []string{"Newest story", "Newer story, edited", "Older story"}, []string{got[0].Title, got[1].Title, got[2].Title})
	jobs, err = srv.db.NewSelect().Model((*models.Job)(nil)).Where("type = ? AND status = 'pending'", jobregistry.TypePostmovoFeedRefresh).Count(ctx)
	require.NoError(t, err)
	require.EqualValues(t, 1, jobs)

	// A read that cannot be stored fails its job, and the next one is still queued.
	service := postmovofeeds.New(srv.db, reader)
	_, err = srv.db.NewDelete().Model((*models.Job)(nil)).Where("type = ?", jobregistry.TypePostmovoFeedRefresh).Exec(ctx)
	require.NoError(t, err)
	reader.set("https://devs.example/feed", postmovofeeds.FeedDocument{Title: "Dev\x00news"})
	require.Error(t, service.HandleJob(ctx, `{"feed_id":"`+feed.ID+`"}`))
	jobs, err = srv.db.NewSelect().Model((*models.Job)(nil)).Where("type = ? AND status = 'pending'", jobregistry.TypePostmovoFeedRefresh).Count(ctx)
	require.NoError(t, err)
	require.EqualValues(t, 1, jobs)

	require.Equal(t, http.StatusNotFound, srv.postJSON(t, "/api/v1/feeds/"+feed.ID+"/refresh", map[string]any{"workspace_id": "ws-2"}, "web-token").Code)
	require.Equal(t, http.StatusNotFound, srv.deleteJSON(t, "/api/v1/feeds/"+feed.ID+"?workspace_id=ws-2", "web-token").Code)
	require.Equal(t, http.StatusNoContent, srv.deleteJSON(t, "/api/v1/feeds/"+feed.ID+"?workspace_id=ws-1", "web-token").Code)
	require.Empty(t, items(""), "removing a feed drops its items")

	// The queued read of a removed feed ends its chain instead of failing.
	var job models.Job
	require.NoError(t, srv.db.NewSelect().Model(&job).Where("type = ? AND status = 'pending'", jobregistry.TypePostmovoFeedRefresh).Limit(1).Scan(ctx))
	require.NoError(t, service.HandleJob(ctx, job.Payload))
	jobs, err = srv.db.NewSelect().Model((*models.Job)(nil)).Where("type = ?", jobregistry.TypePostmovoFeedRefresh).Count(ctx)
	require.NoError(t, err)
	require.EqualValues(t, 1, jobs, "no next read is queued for a removed feed")
}
