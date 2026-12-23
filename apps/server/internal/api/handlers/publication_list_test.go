package handlers

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/testdb"
	"github.com/stretchr/testify/require"
)

func TestPublicationListSearchIsWorkspaceScopedAndCursorPaged(t *testing.T) {
	t.Parallel()
	db := testdb.New(t)
	createdAt := time.Date(2026, time.August, 9, 12, 0, 0, 0, time.UTC)
	seedFKWorkspace(t, db, "workspace-1", "", "user-1")
	seedFKWorkspace(t, db, "workspace-2", "", "user-1")
	publications := make([]models.Publication, 0, 221)
	for index := range 220 {
		id := fmt.Sprintf("matching-%03d", index)
		publications = append(publications, models.Publication{
			ID: id, WorkspaceID: "workspace-1", CreatedByID: "user-1", Title: "Launch note " + id,
			ContentProfile: models.ContentProfileShortText, SourceText: "Release", SourceContent: "Release",
			Status: models.PublicationStatusDraft, CreatedAt: createdAt, UpdatedAt: createdAt,
		})
	}
	publications = append(publications, models.Publication{
		ID: "other-workspace", WorkspaceID: "workspace-2", CreatedByID: "user-1", Title: "Launch note hidden",
		ContentProfile: models.ContentProfileShortText, SourceText: "Release", SourceContent: "Release",
		Status: models.PublicationStatusDraft, CreatedAt: createdAt, UpdatedAt: createdAt,
	})
	_, err := db.NewInsert().Model(&publications).Exec(context.Background())
	require.NoError(t, err)
	handler := &PublicationHandler{db: db}

	seen := map[string]struct{}{}
	cursor := ""
	for {
		page, err := handler.listPublicationsPage(context.Background(), &ListPublicationsInput{
			WorkspaceID: "workspace-1", Search: "launch NOTE", Limit: 43, Cursor: cursor,
		}, "")
		require.NoError(t, err)
		for _, publication := range page.Body {
			require.NotContains(t, seen, publication.ID)
			seen[publication.ID] = struct{}{}
		}
		cursor = page.NextCursor
		if cursor == "" {
			break
		}
	}
	require.Len(t, seen, 220)
	require.NotContains(t, seen, "other-workspace")
}

func TestCalendarIncludesOnlyDatedDraftsWithinRangeAndReviewScope(t *testing.T) {
	t.Parallel()
	db := testdb.New(t)
	seedFKWorkspace(t, db, "studio", "", "author")
	day := time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC)
	for id, at := range map[string]time.Time{"planned": day, "tomorrow": day.AddDate(0, 0, 1), "undated": {}} {
		_, err := db.NewInsert().Model(&models.Publication{ID: id, WorkspaceID: "studio", CreatedByID: "author", ContentProfile: models.ContentProfileShortText, Status: models.PublicationStatusDraft, ScheduledAt: at, CreatedAt: day, UpdatedAt: day}).Exec(t.Context())
		require.NoError(t, err)
	}
	// PostMovo fork: failed posts stay on the calendar until dismissed.
	for id, dismissed := range map[string]time.Time{"failed": {}, "dismissed": day} {
		_, err := db.NewInsert().Model(&models.Publication{ID: id, WorkspaceID: "studio", CreatedByID: "author", ContentProfile: models.ContentProfileShortText, Status: models.PublicationStatusFailed, ScheduledAt: day.Add(time.Hour), FailureDismissedAt: dismissed, CreatedAt: day, UpdatedAt: day}).Exec(t.Context())
		require.NoError(t, err)
	}
	h := &PublicationHandler{db: db}
	input := &ListPublicationsInput{WorkspaceID: "studio", CalendarFrom: day.Format(time.RFC3339), CalendarBefore: day.AddDate(0, 0, 1).Format(time.RFC3339)}
	posts, err := h.listPublicationsPage(t.Context(), input, "")
	require.NoError(t, err)
	statuses := map[string]string{}
	for _, post := range posts.Body {
		statuses[post.ID] = post.Status
	}
	require.Equal(t, map[string]string{"planned": models.PublicationStatusDraft, "failed": models.PublicationStatusFailed}, statuses)
	review, err := h.listPublicationsPage(t.Context(), input, "reviewer")
	require.NoError(t, err)
	require.Empty(t, review.Body)
	input.ActivityBucket = "scheduled"
	queue, err := h.listPublicationsPage(t.Context(), input, "")
	require.NoError(t, err)
	require.Empty(t, queue.Body)
}

// PostMovo fork: a post's channels are listed by what happened to each one.
func TestActivityBucketsFollowEachDestination(t *testing.T) {
	t.Parallel()
	db := testdb.New(t)
	seedFKWorkspace(t, db, "studio", "", "author")
	day := time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC)
	for _, id := range []string{"a", "b"} {
		_, err := db.NewInsert().Model(&models.SocialAccount{ID: id, WorkspaceID: "studio", Platform: "bluesky", AccountID: id, Slug: id, AccessTokenEnc: []byte("token"), IsActive: true}).Exec(t.Context())
		require.NoError(t, err)
	}
	for id, statuses := range map[string][3]string{
		"waiting":       {models.PublicationStatusScheduled, models.RenditionStatusScheduled, models.RenditionStatusScheduled},
		"half-sent":     {models.PublicationStatusScheduled, models.RenditionStatusPublished, models.RenditionStatusScheduled},
		"half-failed":   {models.PublicationStatusFailed, models.RenditionStatusFailed, models.RenditionStatusScheduled},
		"sent":          {models.PublicationStatusPublished, models.RenditionStatusPublished, models.RenditionStatusPublished},
		"failed":        {models.PublicationStatusFailed, models.RenditionStatusFailed, models.RenditionStatusPublished},
		"dismissed":     {models.PublicationStatusFailed, models.RenditionStatusFailed, models.RenditionStatusPublished},
		"all-dismissed": {models.PublicationStatusFailed, models.RenditionStatusFailed, models.RenditionStatusFailed},
		"draft-as-ever": {models.PublicationStatusDraft, models.RenditionStatusDraft, models.RenditionStatusDraft},
	} {
		var dismissed time.Time
		if strings.HasSuffix(id, "dismissed") {
			dismissed = day
		}
		_, err := db.NewInsert().Model(&models.Publication{ID: id, WorkspaceID: "studio", CreatedByID: "author", ContentProfile: models.ContentProfileShortText, Status: statuses[0], ScheduledAt: day, FailureDismissedAt: dismissed, CreatedAt: day, UpdatedAt: day}).Exec(t.Context())
		require.NoError(t, err)
		for index, account := range []string{"a", "b"} {
			_, err := db.NewInsert().Model(&models.Rendition{ID: id + account, PublicationID: id, SocialAccountID: account, TargetKey: account, Platform: "bluesky", Profile: "post", Status: statuses[index+1]}).Exec(t.Context())
			require.NoError(t, err)
		}
	}
	h := &PublicationHandler{db: db}
	for bucket, want := range map[string][]string{
		"scheduled": {"waiting", "half-sent", "half-failed"},
		"published": {"half-sent", "sent", "failed", "dismissed"},
		"failed":    {"half-failed", "failed"},
		"draft":     {"draft-as-ever"},
	} {
		list, err := h.listPublicationsPage(t.Context(), &ListPublicationsInput{WorkspaceID: "studio", ActivityBucket: bucket}, "")
		require.NoError(t, err)
		ids := make([]string, 0, len(list.Body))
		for _, post := range list.Body {
			ids = append(ids, post.ID)
		}
		require.ElementsMatch(t, want, ids, bucket)
		require.Equal(t, len(want), list.TotalCount, bucket)
	}
	// Dismissing a failure takes only a post with nothing else to show off the calendar.
	calendar, err := h.listPublicationsPage(t.Context(), &ListPublicationsInput{WorkspaceID: "studio", CalendarFrom: day.Format(time.RFC3339), CalendarBefore: day.AddDate(0, 0, 1).Format(time.RFC3339)}, "")
	require.NoError(t, err)
	shown := make([]string, 0, len(calendar.Body))
	for _, post := range calendar.Body {
		shown = append(shown, post.ID)
	}
	require.ElementsMatch(t, []string{"waiting", "half-sent", "half-failed", "sent", "failed", "dismissed", "draft-as-ever"}, shown)
}

func TestCalendarListsEachDestinationWindow(t *testing.T) {
	t.Parallel()
	db := testdb.New(t)
	seedFKWorkspace(t, db, "studio", "", "author")
	day := time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC)
	later := day.AddDate(0, 0, 2)
	accounts := []models.SocialAccount{
		{ID: "account-a", WorkspaceID: "studio", Platform: "linkedin", AccountID: "a", Slug: "a", AccessTokenEnc: []byte("token"), IsActive: true},
		{ID: "account-b", WorkspaceID: "studio", Platform: "bluesky", AccountID: "b", Slug: "b", AccessTokenEnc: []byte("token"), IsActive: true},
	}
	_, err := db.NewInsert().Model(&accounts).Exec(t.Context())
	require.NoError(t, err)
	for _, status := range []string{models.PublicationStatusScheduled, models.PublicationStatusPublished} {
		_, err := db.NewInsert().Model(&models.Publication{ID: status, WorkspaceID: "studio", CreatedByID: "author", ContentProfile: models.ContentProfileShortText, Status: status, ScheduledAt: day.Add(time.Hour), ActualRunAt: day.Add(time.Hour), CreatedAt: day, UpdatedAt: day}).Exec(t.Context())
		require.NoError(t, err)
		variants := []models.Rendition{
			{ID: status + "-a", PublicationID: status, SocialAccountID: "account-a", TargetKey: "a", Platform: "linkedin", Profile: "post", Status: status},
			{ID: status + "-b", PublicationID: status, SocialAccountID: "account-b", TargetKey: "b", Platform: "bluesky", Profile: "post", Status: status, ScheduleOverride: later.Add(time.Hour)},
		}
		_, err = db.NewInsert().Model(&variants).Exec(t.Context())
		require.NoError(t, err)
	}
	// One channel went out on its day while the other still waits: the post's
	// own run time has moved on, the sent channel keeps its day.
	_, err = db.NewInsert().Model(&models.Publication{ID: "staggered", WorkspaceID: "studio", CreatedByID: "author", ContentProfile: models.ContentProfileShortText, Status: models.PublicationStatusScheduled, ScheduledAt: later.AddDate(0, 0, 5), ActualRunAt: later.AddDate(0, 0, 5), CreatedAt: day, UpdatedAt: day}).Exec(t.Context())
	require.NoError(t, err)
	staggered := []models.Rendition{
		{ID: "staggered-a", PublicationID: "staggered", SocialAccountID: "account-a", TargetKey: "a", Platform: "linkedin", Profile: "post", Status: models.RenditionStatusPublished, PublishedAt: day.Add(2 * time.Hour)},
		{ID: "staggered-b", PublicationID: "staggered", SocialAccountID: "account-b", TargetKey: "b", Platform: "bluesky", Profile: "post", Status: models.RenditionStatusScheduled},
	}
	_, err = db.NewInsert().Model(&staggered).Exec(t.Context())
	require.NoError(t, err)
	h := &PublicationHandler{db: db}
	first, err := h.listPublicationsPage(t.Context(), &ListPublicationsInput{WorkspaceID: "studio", CalendarFrom: day.Format(time.RFC3339), CalendarBefore: day.AddDate(0, 0, 1).Format(time.RFC3339)}, "")
	require.NoError(t, err)
	require.Equal(t, 3, first.TotalCount)
	input := &ListPublicationsInput{WorkspaceID: "studio", CalendarFrom: later.Format(time.RFC3339), CalendarBefore: later.AddDate(0, 0, 1).Format(time.RFC3339)}
	posts, err := h.listPublicationsPage(t.Context(), input, "")
	require.NoError(t, err)
	require.Equal(t, 2, posts.TotalCount)
	input.Platform = "linkedin"
	posts, err = h.listPublicationsPage(t.Context(), input, "")
	require.NoError(t, err)
	require.Empty(t, posts.Body)
	input.Platform = "bluesky"
	posts, err = h.listPublicationsPage(t.Context(), input, "")
	require.NoError(t, err)
	require.Equal(t, 2, posts.TotalCount)
}
