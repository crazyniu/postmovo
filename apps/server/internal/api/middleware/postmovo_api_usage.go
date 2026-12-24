package middleware

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/danielgtaylor/huma/v2"
)

// APIUsageRecorder counts a request made with a person's API key or AI
// connection. It answers an error with RateLimited when their plan's requests
// are used up.
type APIUsageRecorder interface {
	RecordAPIRequest(ctx context.Context, userID string) error
}

type rateLimited interface {
	RateLimited() (message string, retryAfter time.Duration)
}

// Operations a self-hosted PostMovo calls in the background to keep the numbers
// and comments of its cloud channels up to date.
const (
	OperationGetRelayChannel     = "get-relay-channel"
	OperationCallRelayChannel    = "call-relay-channel"
	OperationReleaseRelayChannel = "release-relay-channel"
)

// unmeteredOperations have a limit of their own instead of using up the plan's
// API requests.
var unmeteredOperations = operationSet(OperationGetRelayChannel, OperationCallRelayChannel, OperationReleaseRelayChannel)

type unmeteredKey struct{}

func meteringContext(ctx context.Context, operationID string) context.Context {
	if _, unmetered := unmeteredOperations[operationID]; unmetered {
		return context.WithValue(ctx, unmeteredKey{}, true)
	}
	return ctx
}

// WithAPIUsage meters API key requests on an instance with plans.
func (s *CompositeService) WithAPIUsage(recorder APIUsageRecorder) *CompositeService {
	s.usage = recorder
	return s
}

// recordAPIUsage returns only the rate limit: a count that failed to save
// must not turn a valid key away.
func (s *CompositeService) recordAPIUsage(ctx context.Context, userID string) error {
	if s.usage == nil || ctx.Value(unmeteredKey{}) != nil {
		return nil
	}
	err := s.usage.RecordAPIRequest(ctx, userID)
	if err == nil {
		return nil
	}
	if _, _, limited := apiRateLimited(err); limited {
		return err
	}
	if ctx.Err() == nil {
		slog.WarnContext(ctx, "counting API request failed", "error", err)
	}
	return nil
}

func apiRateLimited(err error) (string, time.Duration, bool) {
	var limit rateLimited
	if !errors.As(err, &limit) {
		return "", 0, false
	}
	message, retryAfter := limit.RateLimited()
	return message, retryAfter, true
}

func retryAfterSeconds(retryAfter time.Duration) string {
	return strconv.Itoa(int(retryAfter.Seconds()))
}

func writeAPIRateLimited(api huma.API, ctx huma.Context, err error) bool {
	message, retryAfter, limited := apiRateLimited(err)
	if !limited {
		return false
	}
	ctx.SetHeader("Retry-After", retryAfterSeconds(retryAfter))
	_ = huma.WriteErr(api, ctx, http.StatusTooManyRequests, message)
	return true
}
