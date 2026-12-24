package deliveryfailure

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/openpost/backend/internal/platform"
	"github.com/openpost/backend/internal/services/providerwrite"
)

func TestNoFailurePromisesATryAfterTheLastOne(t *testing.T) {
	t.Parallel()
	for name, err := range map[string]error{
		"busy network":     &platform.HTTPError{StatusCode: 503},
		"rate limit":       &platform.HTTPError{StatusCode: 429},
		"unreachable":      context.DeadlineExceeded,
		"pinterest":        &platform.HTTPError{StatusCode: 400, Code: "pinterest:temporarily_refused:1"},
		"facebook":         &platform.HTTPError{StatusCode: 400, Code: "meta:rate_limit:368:1390008"},
		"broken off":       &providerwrite.OutcomeError{Kind: providerwrite.StatusAmbiguous, Retryable: true, Err: errors.New("reset")},
		"media processing": errors.New("media processing failed"),
	} {
		failure := Classify(err).Named("pixelfed")
		require.True(t, failure.Retryable, name)
		reason, _, promised := strings.Cut(failure.Message, " PostMovo will try again")
		require.True(t, promised, "%s: %s", name, failure.Message)
		require.Equal(t, reason+" Several tries failed, so publish the post again later.", AfterLastTry(failure.Message), name)
	}

	refused := Classify(&platform.HTTPError{StatusCode: 403}).Message
	require.Equal(t, refused, AfterLastTry(refused), "a refusal never promised a try")
}
