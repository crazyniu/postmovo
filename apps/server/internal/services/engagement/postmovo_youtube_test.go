package engagement

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/youtubepolicy"
)

func TestProgramsReadAndAnswerNoYouTubeComments(t *testing.T) {
	t.Parallel()
	s := admissionTestService(t)
	actor, person := Actor{UserID: "u"}, t.Context()
	program := youtubepolicy.WithOutside(person)
	for _, row := range []any{
		&models.SocialAccount{ID: "channel", WorkspaceID: "w", Platform: "youtube", AccountID: "UC1", Slug: "channel", AccessTokenEnc: []byte("token"), IsActive: true},
		&models.Rendition{ID: "video", PublicationID: "p", SocialAccountID: "channel", Platform: "youtube", TargetKey: "youtube", Status: models.RenditionStatusPublished},
		&models.EngagementItem{ID: "on-youtube", WorkspaceID: "w", RenditionID: "video", SocialAccountID: "channel", Platform: "youtube", RemoteID: "yt-comment", CanReply: true, Body: "Which wool is this?", LastSeenAt: time.Now().UTC()},
	} {
		_, err := s.db.NewInsert().Model(row).Exec(person)
		require.NoError(t, err)
	}

	mine, err := s.ListEngagement(person, actor, Query{WorkspaceID: "w"})
	require.NoError(t, err)
	require.Equal(t, 2, mine.Total, "the person sees every comment")
	theirs, err := s.ListEngagement(program, actor, Query{WorkspaceID: "w"})
	require.NoError(t, err)
	require.Equal(t, 1, theirs.Total)
	require.Len(t, theirs.Items, 1)
	require.Equal(t, "c", theirs.Items[0].ID)
	asked, err := s.ListEngagement(program, actor, Query{WorkspaceID: "w", Platform: "youtube"})
	require.NoError(t, err)
	require.Empty(t, asked.Items)

	summary, err := s.InboxSummary(program, actor, "w")
	require.NoError(t, err)
	require.Equal(t, 1, summary.UnreadComments)

	_, err = s.GetEngagement(person, actor, "w", "on-youtube")
	require.NoError(t, err)
	_, err = s.GetEngagement(program, actor, "w", "on-youtube")
	require.ErrorIs(t, err, youtubepolicy.ErrDataUnavailable)
	_, err = s.QueueEngagementActionReceipt(program, actor, "on-youtube", "reply", "Merino", "operation-1")
	require.ErrorIs(t, err, youtubepolicy.ErrDataUnavailable)
	replied, err := s.db.NewSelect().Model((*models.EngagementItem)(nil)).Where("id = 'on-youtube' AND reply_body <> ''").Exists(person)
	require.NoError(t, err)
	require.False(t, replied)
}
