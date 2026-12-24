package engagement

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/notifications"
	"github.com/openpost/backend/internal/youtubepolicy"
)

func youTubeCommentService(t *testing.T) *Service {
	t.Helper()
	s := admissionTestService(t)
	s.notifications = notifications.NewService(s.db)
	for _, table := range []string{"social_accounts", "renditions", "engagement_items"} {
		_, err := s.db.NewUpdate().Table(table).Set("platform = ?", youtubepolicy.Platform).Where("TRUE").Exec(t.Context())
		require.NoError(t, err)
	}
	_, err := s.db.NewUpdate().Table("engagement_items").Set("can_hide = TRUE").Where("id = 'c'").Exec(t.Context())
	require.NoError(t, err)
	return s
}

func storedComment(t *testing.T, s *Service) models.EngagementItem {
	t.Helper()
	var item models.EngagementItem
	require.NoError(t, s.db.NewSelect().Model(&item).Where("id = 'c'").Scan(t.Context()))
	return item
}

func requireNoJob(t *testing.T, s *Service) {
	t.Helper()
	count, err := s.db.NewSelect().Model((*models.Job)(nil)).Where("type = ?", JobTypeEngagementAct).Count(t.Context())
	require.NoError(t, err)
	require.Zero(t, count, "nothing goes to YouTube")
}

func TestAProgramsYouTubeReplyWaitsUntilAPersonSendsIt(t *testing.T) {
	t.Parallel()
	s := youTubeCommentService(t)
	person := t.Context()
	program := youtubepolicy.WithOutside(person, "Claude")
	read := true
	require.NoError(t, s.SetEngagementState(person, Actor{UserID: "u"}, "w", []string{"c"}, StateChange{Read: &read}))

	// The same request again changes nothing.
	for range 2 {
		jobID, err := s.QueueEngagementActionReceipt(program, Actor{UserID: "u"}, "c", "reply", "Thanks!", "operation-1")
		require.NoError(t, err)
		require.Empty(t, jobID)
	}
	requireNoJob(t, s)
	item := storedComment(t, s)
	require.Equal(t, "Thanks!", item.PreparedReply)
	require.Equal(t, "Claude", item.PreparedReplyBy)
	require.True(t, item.ReadAt.IsZero(), "the comment waits for an answer again")
	var notes []models.UserNotification
	require.NoError(t, s.db.NewSelect().Model(&notes).Scan(person))
	require.Len(t, notes, 1)
	require.Equal(t, "u", notes[0].UserID)
	require.Equal(t, "/community?post=r&publication=p", notes[0].Href)

	jobID, err := s.QueueEngagementActionReceipt(person, Actor{UserID: "u"}, "c", "reply", "Thanks a lot!", "operation-2")
	require.NoError(t, err)
	require.NotEmpty(t, jobID, "the person's own reply is sent")
	item = storedComment(t, s)
	require.Empty(t, item.PreparedReply)
	require.Empty(t, item.PreparedReplyBy)
	require.False(t, item.ReadAt.IsZero())
}

func TestAPreparedReplyCanBeThrownAway(t *testing.T) {
	t.Parallel()
	s := youTubeCommentService(t)
	_, err := s.QueueEngagementActionReceipt(youtubepolicy.WithOutside(t.Context(), ""), Actor{UserID: "u"}, "c", "reply", "Thanks!", "")
	require.NoError(t, err)
	require.NoError(t, s.SetEngagementState(t.Context(), Actor{UserID: "u"}, "w", []string{"c"}, StateChange{DiscardReply: true}))
	item := storedComment(t, s)
	require.Empty(t, item.PreparedReply)
	require.True(t, item.ReadAt.IsZero(), "the comment still waits for an answer")
	requireNoJob(t, s)
}

func TestAProgramNamesAYouTubeCommentByItsIDThere(t *testing.T) {
	t.Parallel()
	s := youTubeCommentService(t)
	program := youtubepolicy.WithOutside(t.Context(), "Automation")
	act := func(commentID, action, message string) (string, error) {
		return QueueProviderCommentAction(program, s.db, admissionGate{}, ProviderCommentActionInput{
			WorkspaceID: "w", PublicationID: "p", RenditionID: "r", SocialAccountID: "a",
			ProviderCommentID: commentID, Action: action, Message: message, Actor: Actor{UserID: "u"}, Notifications: s.notifications,
		})
	}
	_, err := act("not-collected", "reply", "Thanks!")
	require.ErrorIs(t, err, youtubepolicy.ErrNoStoredComment)
	_, err = act("comment", "hide", "")
	require.ErrorIs(t, err, youtubepolicy.ErrPersonModerates)
	_, err = s.QueueEngagementActionReceipt(program, Actor{UserID: "u"}, "c", "hide", "", "")
	require.ErrorIs(t, err, youtubepolicy.ErrPersonModerates)
	require.Empty(t, storedComment(t, s).PreparedReply)

	jobID, err := act("comment", "reply", "Thanks!")
	require.NoError(t, err)
	require.Empty(t, jobID)
	require.Equal(t, "Thanks!", storedComment(t, s).PreparedReply)
	requireNoJob(t, s)
}
