package engagement

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/uptrace/bun"

	"github.com/openpost/backend/internal/youtubepolicy"
)

var errNoPlan = errors.New("no plan")

// noPlanGate is a workspace whose organization has not picked a plan.
type noPlanGate struct{ admissionGate }

func (noPlanGate) RequirePublishing(context.Context, bun.IDB, string) error { return errNoPlan }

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
