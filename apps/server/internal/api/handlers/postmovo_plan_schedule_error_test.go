package handlers

import (
	"errors"
	"net/http"
	"testing"

	"github.com/danielgtaylor/huma/v2"
	"github.com/stretchr/testify/require"
)

// Scheduling past the Free plan's limit answered 503 "failed to enqueue
// publication", which the app shows as a passing fault without the reason.
func TestSchedulingPastThePlanKeepsTheReason(t *testing.T) {
	const words = "The Free plan holds 10 scheduled posts per channel."
	wrapped := publicationApplicationError(huma.NewError(http.StatusPaymentRequired, words))

	var problem *ErrorModel
	require.ErrorAs(t, publicationMutationHTTPError(wrapped, "failed to enqueue publication"), &problem)
	require.Equal(t, http.StatusPaymentRequired, problem.Status)
	require.Equal(t, words, problem.Detail)

	broken := publicationApplicationError(errors.New("connection refused"))
	require.ErrorAs(t, publicationMutationHTTPError(broken, "failed to enqueue publication"), &problem)
	require.Equal(t, http.StatusServiceUnavailable, problem.Status)
}
