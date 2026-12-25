package api

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"time"
)

type requestKeyContext struct{}

const keyedAttempts = 3

var keyedRetryDelay = time.Second

// WithRequestKey names the write made with this context. The server answers a
// repeated key with the first result, so an interrupted request is sent again
// without writing twice. Use it only for operations that accept Idempotency-Key.
func WithRequestKey(ctx context.Context, key string) context.Context {
	return context.WithValue(ctx, requestKeyContext{}, key)
}

func requestKey(ctx context.Context) string {
	key, _ := ctx.Value(requestKeyContext{}).(string)
	return key
}

// interruptedResponse means that success headers arrived, but the response
// was lost or could not be decoded. The write may already be committed.
type interruptedResponse struct{ err error }

func (e *interruptedResponse) Error() string { return e.err.Error() }
func (e *interruptedResponse) Unwrap() error { return e.err }

// Interrupted reports a failure that says nothing about whether the server
// finished the request.
func Interrupted(err error) bool {
	if errors.Is(err, context.Canceled) {
		return false
	}
	var answer *Error
	if errors.As(err, &answer) {
		switch answer.StatusCode {
		case http.StatusRequestTimeout, http.StatusInternalServerError, http.StatusBadGateway, http.StatusServiceUnavailable, http.StatusGatewayTimeout:
			return true
		default:
			return false
		}
	}
	var responseErr *interruptedResponse
	var transportErr *url.Error
	return errors.As(err, &responseErr) || errors.As(err, &transportErr)
}
