package notifications

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// A comment that could not be deleted must not read as an unsent reply.
func TestFailedCommentActionsNameWhatFailed(t *testing.T) {
	for action, title := range map[string]string{
		"reply": "Reply failed", "delete": "Comment not deleted", "hide": "Comment not updated",
	} {
		outcome, err := NewReplyFailedOutcome(ReplyFailedFacts{
			RecipientUserID: "user", WorkspaceID: "ws", EngagementID: "comment", AttemptID: "job", Provider: "bluesky", Action: action,
		})
		require.NoError(t, err)
		input, err := materializeOutcome(outcome.notificationOutcome())
		require.NoError(t, err)
		require.Equal(t, title, input.Title)
		require.Equal(t, "/inbox/engagement?item=comment", input.Href)
	}
}
