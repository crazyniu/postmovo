package engagement

import (
	"context"
	"testing"
	"time"

	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/platform"
	"github.com/stretchr/testify/require"
)

const (
	sentAnswer   = `{"uri":"at://remote/app.bsky.feed.post/1","cid":"one"}`
	listedAnswer = `{"_root":{"cid":"root","uri":"at://root"},"cid":"one","uri":"at://remote/app.bsky.feed.post/1"}`
)

// commentProvider remembers what it was asked to write.
type commentProvider struct {
	moderationProvider
	wrote []string
}

func (p *commentProvider) ReplyToComment(_ context.Context, _, _, target, message string) (string, error) {
	p.wrote = append(p.wrote, target+": "+message)
	return sentAnswer, nil
}

func (p *commentProvider) UnhideComment(_ context.Context, _, _, commentID string) error {
	p.wrote = append(p.wrote, "unhide "+commentID)
	return nil
}

func commentActions(t *testing.T) (*Service, *commentProvider, func(itemID, action, message string)) {
	t.Helper()
	s := admissionTestService(t)
	s.tokenSource = moderationTokens{}
	provider := &commentProvider{}
	s.SetProvider("bluesky", provider)
	s.SetProvider("x", provider)
	_, err := s.db.NewUpdate().Model((*models.Rendition)(nil)).Set("external_id = 'remote-post'").Where("id = 'r'").Exec(t.Context())
	require.NoError(t, err)
	return s, provider, func(itemID, action, message string) {
		t.Helper()
		jobID, err := s.QueueEngagementActionReceipt(t.Context(), Actor{UserID: "u"}, itemID, action, message, "")
		require.NoError(t, err)
		var job models.Job
		require.NoError(t, s.db.NewSelect().Model(&job).Where("id = ?", jobID).Scan(t.Context()))
		require.NoError(t, s.HandleJob(t.Context(), job.Type, job.Payload))
	}
}

func openPost(t *testing.T, s *Service) []models.EngagementItem {
	t.Helper()
	page, err := s.ListEngagement(t.Context(), Actor{UserID: "u"}, Query{WorkspaceID: "w", PublicationID: "p", IncludeOwn: true, OldestFirst: true})
	require.NoError(t, err)
	return page.Items
}

func TestAnAnswerIsListedUnderItsPostAndCanBeDeleted(t *testing.T) {
	t.Parallel()
	s, _, act := commentActions(t)
	act("c", "reply", "Thank you")

	items := openPost(t, s)
	require.Len(t, items, 2)
	answer := items[1]
	require.True(t, answer.IsOurs)
	require.True(t, answer.CanDelete)
	require.Equal(t, "comment", answer.ParentRemoteID)
	require.Equal(t, "Thank you", answer.Body)
	require.False(t, answer.ReadAt.IsZero())
	inbox, err := s.ListEngagement(t.Context(), Actor{UserID: "u"}, Query{WorkspaceID: "w"})
	require.NoError(t, err)
	require.Len(t, inbox.Items, 1, "the inbox holds what others wrote")

	// The network lists the same answer under a longer name.
	var account models.SocialAccount
	require.NoError(t, s.db.NewSelect().Model(&account).Where("id = 'a'").Scan(t.Context()))
	rendition := models.Rendition{ID: "r", PublicationID: "p"}
	listed := []platform.Comment{{ID: listedAnswer, ParentID: "comment", AuthorID: "remote", Text: "Thank you", IsOurs: true, CanDelete: true, CanHide: true}}
	require.NoError(t, s.persistEngagementComments(t.Context(), rendition, account, models.Publication{ID: "p"}, listed, time.Now().UTC()))
	items = openPost(t, s)
	require.Len(t, items, 2)
	require.Equal(t, answer.ID, items[1].ID)
	require.Equal(t, listedAnswer, items[1].RemoteID, "answers to it name it this way")
	require.False(t, items[1].CanHide)

	act(answer.ID, "delete", "")
	require.Empty(t, storedComment(t, s).ReplyBody, "the comment no longer shows an answer that is gone")
	require.True(t, storedComment(t, s).RepliedAt.IsZero())
	require.NoError(t, s.persistEngagementComments(t.Context(), rendition, account, models.Publication{ID: "p"}, listed, time.Now().UTC()))
	require.True(t, storedComment(t, s).RepliedAt.IsZero(), "a list read before the deletion does not bring it back")
	require.False(t, openPost(t, s)[1].DeletedAt.IsZero())
}

func TestAnAnswerListedBeforeItsCommentStillAnswersIt(t *testing.T) {
	t.Parallel()
	now := time.Now().UTC().Truncate(time.Second)
	answer := platform.Comment{ID: "answer", ParentID: "question", Text: "At ten", IsOurs: true, CreatedAt: now.Add(-time.Minute).Format(time.RFC3339)}
	question := platform.Comment{ID: "question", Text: "When?", AuthorID: "someone", CreatedAt: now.Add(-time.Hour).Format(time.RFC3339)}
	for name, collections := range map[string][][]platform.Comment{
		"in one collection":  {{answer, question}},
		"in two collections": {{answer}, {question}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			s := admissionTestService(t)
			account := models.SocialAccount{ID: "a", WorkspaceID: "w", Platform: "x", AccountID: "remote"}
			for _, comments := range collections {
				require.NoError(t, s.persistEngagementComments(t.Context(), models.Rendition{ID: "r"}, account, models.Publication{ID: "p"}, comments, now))
			}
			var stored models.EngagementItem
			require.NoError(t, s.db.NewSelect().Model(&stored).Where("remote_id = 'question'").Scan(t.Context()))
			require.Equal(t, "At ten", stored.ReplyBody)
			require.WithinDuration(t, now.Add(-time.Minute), stored.RepliedAt, 0)
			require.False(t, stored.ReadAt.IsZero())
		})
	}
}

func TestANewCommentGoesOnThePostItself(t *testing.T) {
	t.Parallel()
	s, provider, act := commentActions(t)
	require.True(t, openPost(t, s)[0].CanCommentOnPost)
	act("c", "comment", "One more thing")
	require.Equal(t, []string{"remote-post: One more thing"}, provider.wrote)
	items := openPost(t, s)
	require.Len(t, items, 2)
	require.Empty(t, items[1].ParentRemoteID)
	require.True(t, storedComment(t, s).RepliedAt.IsZero(), "it answers nobody")
}

func TestAHiddenCommentIsShownAgain(t *testing.T) {
	t.Parallel()
	s, provider, act := commentActions(t)
	_, err := s.db.NewRaw("UPDATE social_accounts SET platform = 'x' WHERE id = 'a'").Exec(t.Context())
	require.NoError(t, err)
	_, err = s.db.NewUpdate().Model((*models.EngagementItem)(nil)).Set("platform = 'x'").Set("can_hide = TRUE").Where("id = 'c'").Exec(t.Context())
	require.NoError(t, err)
	_, err = s.QueueEngagementActionReceipt(t.Context(), Actor{UserID: "u"}, "c", "unhide", "", "")
	require.Error(t, err, "it is not hidden")

	act("c", "hide", "")
	// X does not say whether a reply is hidden, so a collection keeps the mark.
	account := models.SocialAccount{ID: "a", WorkspaceID: "w", Platform: "x", AccountID: "remote"}
	require.NoError(t, s.persistEngagementComments(t.Context(), models.Rendition{ID: "r"}, account, models.Publication{ID: "p"},
		[]platform.Comment{{ID: "comment", Text: "question", CanHide: true, HiddenUnknown: true}}, time.Now().UTC()))
	require.True(t, openPost(t, s)[0].CanUnhide)
	act("c", "unhide", "")
	require.Equal(t, []string{"unhide comment"}, provider.wrote)
	require.False(t, storedComment(t, s).Hidden)
}

func TestALikeChangesTheNumberOfLikes(t *testing.T) {
	t.Parallel()
	s, _, act := commentActions(t)
	_, err := s.db.NewUpdate().Model((*models.EngagementItem)(nil)).Set("can_like = TRUE").Set("like_count = 4").Where("id = 'c'").Exec(t.Context())
	require.NoError(t, err)
	act("c", "like", "")
	require.EqualValues(t, 5, *storedComment(t, s).LikeCount)
	act("c", "unlike", "")
	require.EqualValues(t, 4, *storedComment(t, s).LikeCount)
}

func TestCommentsOfSeveralChannelsPageFromTheOldest(t *testing.T) {
	t.Parallel()
	s := admissionTestService(t)
	start := time.Now().UTC().Add(-time.Hour).Truncate(time.Second)
	for _, id := range []string{"b", "d"} {
		_, err := s.db.NewInsert().Model(&models.SocialAccount{ID: id, WorkspaceID: "w", Platform: "x", AccountID: id, Slug: id, AccessTokenEnc: []byte("token"), IsActive: true}).Exec(t.Context())
		require.NoError(t, err)
	}
	for index, row := range [][2]string{{"1", "a"}, {"2", "b"}, {"3", "d"}, {"4", "b"}} {
		_, err := s.db.NewInsert().Model(&models.EngagementItem{ID: row[0], WorkspaceID: "w", SocialAccountID: row[1], Platform: "x", RemoteID: row[0], RemoteCreatedAt: start.Add(time.Duration(index) * time.Minute), LastSeenAt: start}).Exec(t.Context())
		require.NoError(t, err)
	}
	query := Query{WorkspaceID: "w", AccountIDs: []string{"b", "d"}, OldestFirst: true, Limit: 2}
	var ids []string
	for {
		page, err := s.ListEngagement(t.Context(), Actor{UserID: "u"}, query)
		require.NoError(t, err)
		for _, item := range page.Items {
			ids = append(ids, item.ID)
		}
		if page.NextCursor == nil {
			break
		}
		query.Cursor = page.NextCursor
	}
	require.Equal(t, []string{"2", "3", "4"}, ids)
}
