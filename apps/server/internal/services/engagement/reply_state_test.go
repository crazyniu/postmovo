package engagement

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/platform"
	"github.com/openpost/backend/internal/services/notifications"
	"github.com/stretchr/testify/require"
)

type expiredTokens struct{}

func (expiredTokens) GetValidAccessToken(context.Context, string) (string, error) {
	return "", errors.New("the channel needs to be reconnected")
}

func repliedComment(t *testing.T, s *Service) models.EngagementItem {
	t.Helper()
	var item models.EngagementItem
	require.NoError(t, s.db.NewSelect().Model(&item).Where("id = 'c'").Scan(t.Context()))
	return item
}

func runReply(t *testing.T, s *Service, message, operation string) error {
	t.Helper()
	jobID, err := s.QueueEngagementActionReceipt(t.Context(), Actor{UserID: "u"}, "c", "reply", message, operation)
	require.NoError(t, err)
	require.False(t, repliedComment(t, s).ReadAt.IsZero(), "a queued reply answers the comment")
	var job models.Job
	require.NoError(t, s.db.NewSelect().Model(&job).Where("id = ?", jobID).Scan(t.Context()))
	return s.HandleJob(t.Context(), job.Type, job.Payload)
}

func TestReplyThatCannotBeSentWaitsForAnAnswerAgain(t *testing.T) {
	t.Parallel()
	s := admissionTestService(t)
	s.notifications = notifications.NewService(s.db)
	s.SetProvider("bluesky", &mentionReplyProvider{})
	failures := func() int64 {
		count, err := s.db.NewSelect().Model((*models.UserNotification)(nil)).
			Where("user_id = 'u' AND type = ?", notifications.TypeReplyFailed).Count(t.Context())
		require.NoError(t, err)
		return count
	}

	s.tokenSource = expiredTokens{}
	for attempt, operation := range []string{"first", "second"} {
		require.ErrorContains(t, runReply(t, s, "Thanks", operation), "reconnected")
		item := repliedComment(t, s)
		require.True(t, item.ReadAt.IsZero(), "nobody answered this comment")
		require.True(t, item.RepliedAt.IsZero())
		require.Empty(t, item.ReplyBody)
		require.Equal(t, int64(attempt+1), failures(), "each failed reply is reported")
	}
	var report models.UserNotification
	require.NoError(t, s.db.NewSelect().Model(&report).
		Where("user_id = 'u' AND type = ?", notifications.TypeReplyFailed).Limit(1).Scan(t.Context()))
	var facts map[string]any
	require.NoError(t, json.Unmarshal([]byte(report.PayloadJSON), &facts))
	require.Equal(t, "p", facts["publication_id"], "the report opens the comment's post")

	s.tokenSource = moderationTokens{}
	require.NoError(t, runReply(t, s, "Thanks again", "third"))
	item := repliedComment(t, s)
	require.False(t, item.ReadAt.IsZero())
	require.False(t, item.RepliedAt.IsZero())
	require.Equal(t, "Thanks again", item.ReplyBody)
	require.Equal(t, int64(2), failures())
}

func TestAnswerWrittenOnTheNetworkIsShownAndDatedOnce(t *testing.T) {
	t.Parallel()
	s := admissionTestService(t)
	now := time.Now().UTC().Truncate(time.Second)
	answered := now.Add(-3 * time.Hour)
	var account models.SocialAccount
	require.NoError(t, s.db.NewSelect().Model(&account).Where("id = 'a'").Scan(t.Context()))
	var rendition models.Rendition
	require.NoError(t, s.db.NewSelect().Model(&rendition).Where("id = 'r'").Scan(t.Context()))
	var publication models.Publication
	require.NoError(t, s.db.NewSelect().Model(&publication).Where("id = 'p'").Scan(t.Context()))
	comments := []platform.Comment{
		{ID: "comment", AuthorID: "fan", Text: "question", CanReply: true},
		{ID: "ours", ParentID: "comment", Text: "Answered in the network's app", IsOurs: true, CreatedAt: answered.Format(time.RFC3339)},
	}

	require.NoError(t, s.persistEngagementComments(t.Context(), rendition, account, publication, comments, now))
	item := repliedComment(t, s)
	require.Equal(t, "Answered in the network's app", item.ReplyBody)
	require.WithinDuration(t, answered, item.RepliedAt, 0)
	require.False(t, item.ReadAt.IsZero(), "an answered comment stops waiting")

	// Someone brings it back; the next collection must not undo that or move the reply.
	unread := false
	require.NoError(t, s.SetEngagementState(t.Context(), Actor{UserID: "u"}, "w", []string{"c"}, StateChange{Read: &unread}))
	require.NoError(t, s.persistEngagementComments(t.Context(), rendition, account, publication, comments, now.Add(time.Hour)))
	item = repliedComment(t, s)
	require.True(t, item.ReadAt.IsZero())
	require.WithinDuration(t, answered, item.RepliedAt, 0)
	require.Equal(t, "Answered in the network's app", item.ReplyBody)
}

func TestInboxCountsAndFiltersMatchWhatCommunityLists(t *testing.T) {
	t.Parallel()
	s := admissionTestService(t)
	actor, now := Actor{UserID: "u"}, time.Now().UTC()
	for _, item := range []models.EngagementItem{
		{ID: "mention", Kind: "mention", RemoteID: "mention"},
		{ID: "review", Kind: "review", RemoteID: "review"},
		{ID: "answered", Kind: "comment", RemoteID: "answered", ReadAt: now},
	} {
		item.WorkspaceID, item.SocialAccountID, item.Platform, item.LastSeenAt = "w", "a", "bluesky", now
		_, err := s.db.NewInsert().Model(&item).Exec(t.Context())
		require.NoError(t, err)
	}

	summary, err := s.InboxSummary(t.Context(), actor, "w")
	require.NoError(t, err)
	require.Equal(t, 2, summary.UnreadComments, "one comment and one mention; Community has no reviews")

	page, err := s.ListEngagement(t.Context(), actor, Query{WorkspaceID: "w", AnsweredOnly: true})
	require.NoError(t, err)
	require.Equal(t, 1, page.Total)
	require.Equal(t, "answered", page.Items[0].ID)
}
