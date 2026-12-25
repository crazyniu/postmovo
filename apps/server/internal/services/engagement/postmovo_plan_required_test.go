package engagement

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/uptrace/bun"

	"github.com/openpost/backend/internal/services/postmovoplans"
	"github.com/openpost/backend/internal/youtubepolicy"
)

var errNoPlan = errors.New("no plan")

// noPlanGate is a workspace whose organization has not picked a plan.
type noPlanGate struct{ admissionGate }

type noPlan struct{ replyPlans }

func (noPlanGate) Plans() any { return noPlan{} }

func (noPlan) RequirePublishing(context.Context, bun.IDB, string) error { return errNoPlan }

func TestAReplyNeedsAPlanAndModerationDoesNot(t *testing.T) {
	t.Parallel()
	s := admissionTestService(t)
	s.SetFeatureGate(noPlanGate{})
	_, err := s.db.NewUpdate().Table("engagement_items").Set("can_hide = TRUE").Where("id = 'c'").Exec(t.Context())
	require.NoError(t, err)
	actor := Actor{UserID: "u"}
	provider := func(action, message string) error {
		_, err := QueueProviderCommentAction(t.Context(), s.db, noPlanGate{}, ProviderCommentActionInput{
			Actor: actor, WorkspaceID: "w", PublicationID: "p", RenditionID: "r", SocialAccountID: "a", ProviderCommentID: "comment",
			Action: action, Message: message,
		})
		return err
	}

	_, err = s.QueueEngagementActionReceipt(t.Context(), actor, "c", "reply", "Thanks!", "operation-1")
	require.ErrorIs(t, err, errNoPlan)
	_, err = s.QueueEngagementActionReceipt(t.Context(), actor, "c", "comment", "News!", "operation-3")
	require.ErrorIs(t, err, errNoPlan)
	require.ErrorIs(t, provider("reply", "Thanks!"), errNoPlan)
	requireNoJob(t, s)
	require.True(t, storedComment(t, s).ReadAt.IsZero(), "the comment still waits for an answer")

	_, err = s.QueueEngagementActionReceipt(t.Context(), actor, "c", "hide", "", "operation-2")
	require.NoError(t, err)
	require.NoError(t, provider("delete", ""))
}

func TestAReplyLeftForAPersonNeedsAPlanOnceItIsSent(t *testing.T) {
	t.Parallel()
	s := youTubeCommentService(t)
	s.SetFeatureGate(noPlanGate{})
	_, err := s.QueueEngagementActionReceipt(youtubepolicy.WithOutside(t.Context(), "Claude"), Actor{UserID: "u"}, "c", "reply", "Thanks!", "")
	require.NoError(t, err)
	require.Equal(t, "Thanks!", storedComment(t, s).PreparedReply)
	_, err = s.QueueEngagementActionReceipt(t.Context(), Actor{UserID: "u"}, "c", "reply", "Thanks!", "")
	require.ErrorIs(t, err, errNoPlan)
	require.Equal(t, "Thanks!", storedComment(t, s).PreparedReply, "the prepared text stays")
}

// xPlan has a plan with no room left on X.
type xPlan struct {
	replyPlans
	asked []postmovoplans.XPost
}

func (*xPlan) RequirePublishing(context.Context, bun.IDB, string) error { return nil }

func (plan *xPlan) CheckXPosts(_ context.Context, _ bun.IDB, _, _ string, posts []postmovoplans.XPost) error {
	plan.asked = append(plan.asked, posts...)
	return &postmovoplans.XPostsError{Links: true}
}

type xPlanGate struct {
	admissionGate
	plan *xPlan
}

func (gate xPlanGate) Plans() any { return gate.plan }

func TestAReplyOnXNeedsRoomInThePlan(t *testing.T) {
	t.Parallel()
	s := admissionTestService(t)
	plan := &xPlan{}
	s.SetFeatureGate(xPlanGate{plan: plan})
	reply := func(network string) error {
		t.Helper()
		for _, table := range []string{"social_accounts", "engagement_items"} {
			_, err := s.db.NewUpdate().Table(table).Set("platform = ?", network).Where("TRUE").Exec(t.Context())
			require.NoError(t, err)
		}
		_, err := s.QueueEngagementActionReceipt(t.Context(), Actor{UserID: "u"}, "c", "reply", "See example.com", network)
		return err
	}
	var refusal *postmovoplans.XPostsError
	require.ErrorAs(t, reply("x"), &refusal)
	requireNoJob(t, s)
	require.Equal(t, []postmovoplans.XPost{{Link: "example.com"}}, plan.asked)
	require.NoError(t, reply("bluesky"))
	require.Len(t, plan.asked, 1, "other networks are not counted")
}
