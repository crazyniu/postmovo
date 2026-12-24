package platform

import (
	"net/http"
	"time"
)

const (
	lemmyLimitCode = "rate_limit_error"
	// Lemmy lets one address make six posts in ten minutes unless its owner
	// changed that. Three tries this far apart reach well into the next ones.
	lemmyLimitWait = 3 * time.Minute
)

// lemmyLimit recognizes Lemmy's answer to too many requests. It comes as an
// ordinary 400 without the time to wait, which read as a refused post.
func lemmyLimit(failure *HTTPError) *HTTPError {
	if failure.StatusCode == http.StatusBadRequest && failure.Code == lemmyLimitCode {
		failure.StatusCode = http.StatusTooManyRequests
		failure.RetryAfter = max(failure.RetryAfter, lemmyLimitWait)
	}
	return failure
}
