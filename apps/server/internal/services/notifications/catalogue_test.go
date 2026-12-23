package notifications

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestTypedOutcomesRejectMissingOrUnsafeSemanticFacts(t *testing.T) {
	_, err := NewReplyFailedOutcome(ReplyFailedFacts{RecipientUserID: "user-1", WorkspaceID: "workspace-1"})
	require.ErrorIs(t, err, ErrInvalidOutcome)

	_, err = NewReplyFailedOutcome(ReplyFailedFacts{RecipientUserID: "user-1", WorkspaceID: "workspace-1", AttemptID: "attempt-1", Provider: "\x00secret"})
	require.ErrorIs(t, err, ErrInvalidOutcome)
}
