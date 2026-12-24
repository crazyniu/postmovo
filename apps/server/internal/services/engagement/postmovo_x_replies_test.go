package engagement

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/uptrace/bun"

	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/platform"
)

// xNetwork answers one page of replies and remembers what it was asked for.
type xNetwork struct {
	moderationProvider
	page  platform.IncrementalCommentPage
	asked []platform.IncrementalCommentRequest
}

func (n *xNetwork) ListCommentPage(_ context.Context, _, _, _ string, request platform.IncrementalCommentRequest) (platform.IncrementalCommentPage, error) {
	n.asked = append(n.asked, request)
	return n.page, nil
}

// repliesPlan has a number of replies from X left.
type repliesPlan struct {
	replyPlans
	left int64
}

func (plan *repliesPlan) XRepliesLeft(context.Context, string) (int64, error) { return plan.left, nil }

func (plan *repliesPlan) CountXReplies(_ context.Context, _ bun.IDB, _ string, replies int64) error {
	plan.left -= replies
	return nil
}

type repliesGate struct {
	admissionGate
	plan *repliesPlan
}

func (gate repliesGate) Plans() any { return gate.plan }

func xReplyService(t *testing.T, left int64) (*Service, *xNetwork, *repliesPlan) {
	t.Helper()
	s := admissionTestService(t)
	for _, table := range []string{"social_accounts", "renditions", "engagement_items"} {
		_, err := s.db.NewUpdate().Table(table).Set("platform = 'x'").Where("TRUE").Exec(t.Context())
		require.NoError(t, err)
	}
	_, err := s.db.NewUpdate().Model((*models.Rendition)(nil)).Set("external_id = 'post'").Where("id = 'r'").Exec(t.Context())
	require.NoError(t, err)
	// X numbers its posts, and the highest one is where the next search starts.
	_, err = s.db.NewUpdate().Model((*models.EngagementItem)(nil)).Set("remote_id = '10'").Where("TRUE").Exec(t.Context())
	require.NoError(t, err)
	network, plan := &xNetwork{}, &repliesPlan{left: left}
	s.tokenSource = moderationTokens{}
	s.SetProvider("x", network)
	s.SetFeatureGate(repliesGate{plan: plan})
	return s, network, plan
}

func TestRepliesOnXAreReadUntilThePlanIsUsedUp(t *testing.T) {
	t.Parallel()
	s, network, plan := xReplyService(t, 12)
	network.page = platform.IncrementalCommentPage{HighestID: "30", Comments: []platform.Comment{
		{ID: "10", Text: "question"}, {ID: "20", Text: "Nice"}, {ID: "21", Text: "Great"}, {ID: "30", Text: "Thanks!", IsOurs: true},
	}}
	require.NoError(t, s.syncEngagement(t.Context(), "r"))
	require.Equal(t, []platform.IncrementalCommentRequest{{Limit: 12}}, network.asked)
	require.EqualValues(t, 10, plan.left, "a known reply and one's own do not count")

	plan.left = 3
	require.NoError(t, s.syncEngagement(t.Context(), "r"))
	require.Equal(t, platform.IncrementalCommentRequest{SinceID: "30", Limit: 10}, network.asked[1], "X answers ten at least")

	plan.left = 0
	require.NoError(t, s.syncEngagement(t.Context(), "r"))
	require.Len(t, network.asked, 2)
	queued, err := s.RefreshWorkspace(t.Context(), Actor{UserID: "u"}, "w", true)
	require.NoError(t, err)
	require.Zero(t, queued)
	plan.left = 1
	queued, err = s.RefreshWorkspace(t.Context(), Actor{UserID: "u"}, "w", true)
	require.NoError(t, err)
	require.Equal(t, 1, queued, "they go on once the plan has some again")
}

func TestAPlaceInALongListOfRepliesIsNotKeptForDays(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 12, 25, 12, 0, 0, 0, time.UTC)
	cursor := xCommentCursor{SinceID: "100", NextToken: "page-2", PendingHighID: "300"}
	require.Equal(t, cursor, cursor.afterPause(&models.EngagementSyncState{LastAttemptedAt: now.Add(-4 * time.Hour)}, now))
	require.Equal(t, xCommentCursor{SinceID: "300"}, cursor.afterPause(&models.EngagementSyncState{LastAttemptedAt: now.AddDate(0, 0, -9)}, now))
	require.Equal(t, xCommentCursor{}, xCommentCursor{}.afterPause(nil, now))
}

func TestRepliesOnXAreListedFromTheInbox(t *testing.T) {
	t.Parallel()
	s, network, plan := xReplyService(t, 50)
	account := &models.SocialAccount{ID: "a", Platform: "x"}
	list := func(gate FeatureGate) []platform.Comment {
		t.Helper()
		comments, err := ListPostComments(t.Context(), s.db, gate, network, "token", account, &models.Rendition{ID: "r", ExternalID: "post"})
		require.NoError(t, err)
		return comments
	}
	stored := list(repliesGate{plan: plan})
	require.Len(t, stored, 1)
	require.Equal(t, "10", stored[0].ID)
	require.Equal(t, "question", stored[0].Text)
	require.True(t, stored[0].CanReply)
	require.PanicsWithValue(t, "unexpected collection", func() { list(admissionGate{}) }, "without plans X itself is asked")
}
