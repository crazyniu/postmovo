package relay

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/openpost/backend/internal/platform"
)

// Kinds of a CallFailure.
const (
	failureOther     = "other"
	failureProvider  = "provider"
	failureAnalytics = "analytics"
)

// namedErrors are the errors an adapter's callers compare by identity.
var namedErrors = map[string]error{
	"call_unsupported":           ErrUnsupported,
	"comment_action_unsupported": platform.ErrUnsupportedCommentAction,
	"post_delete_permission":     platform.ErrPostDeletePermission,
	"post_delete_unsupported":    platform.ErrPostDeleteUnsupported,
	"metadata_unsupported":       platform.ErrAccountMetadataRefreshUnsupported,
}

// ReconnectCode is the code of a call that failed because the channel must be
// connected again.
const ReconnectCode = "postmovo:reconnect_required"

// CallFailure is an adapter's error on its way to the other server. It carries what
// the adapter's callers act on, never an address or a token.
type CallFailure struct {
	Kind              string `json:"kind"`
	Message           string `json:"message,omitempty"`
	AnalyticsStatus   string `json:"analytics_status,omitempty"`
	HTTPStatus        int    `json:"http_status,omitempty"`
	Code              string `json:"code,omitempty"`
	Subcode           string `json:"subcode,omitempty"`
	TraceID           string `json:"trace_id,omitempty"`
	RetryAfterSeconds int64  `json:"retry_after_seconds,omitempty"`
}

// Reconnect is the failure of a channel whose sign-in no longer works.
func Reconnect() CallFailure {
	return CallFailure{Kind: failureProvider, HTTPStatus: http.StatusUnauthorized, Code: ReconnectCode, Message: "Reconnect this channel."}
}

// FailureFrom describes an adapter's error. The secrets are what its text must
// not contain.
func FailureFrom(err error, secrets ...string) CallFailure {
	failure := CallFailure{Kind: failureOther, Message: err.Error()}
	for _, secret := range secrets {
		if secret != "" && strings.Contains(failure.Message, secret) {
			failure.Message = "The network's answer could not be read."
		}
	}
	var analytics *platform.AnalyticsError
	var provider *platform.HTTPError
	switch {
	case errors.As(err, &analytics):
		failure.Kind, failure.AnalyticsStatus = failureAnalytics, string(analytics.Status)
		failure.Code, failure.RetryAfterSeconds = analytics.Code, wholeSeconds(analytics.RetryAfter)
	case errors.As(err, &provider):
		failure.Kind, failure.HTTPStatus = failureProvider, provider.StatusCode
		failure.Code, failure.Subcode, failure.TraceID = provider.Code, provider.Subcode, provider.TraceID
		failure.RetryAfterSeconds = wholeSeconds(provider.RetryAfter)
	default:
		for name, known := range namedErrors {
			if errors.Is(err, known) {
				failure.Kind = name
			}
		}
	}
	return failure
}

func wholeSeconds(wait time.Duration) int64 {
	return int64((wait + time.Second - 1) / time.Second)
}

// Err is the error the adapter's caller sees on the other server.
func (f CallFailure) Err() error {
	var cause error
	retryAfter := time.Duration(f.RetryAfterSeconds) * time.Second
	switch f.Kind {
	case failureAnalytics:
		cause = &platform.AnalyticsError{Status: platform.AnalyticsStatus(f.AnalyticsStatus), Code: f.Code, RetryAfter: retryAfter}
	case failureProvider:
		cause = &platform.HTTPError{StatusCode: f.HTTPStatus, Code: f.Code, Subcode: f.Subcode, TraceID: f.TraceID, RetryAfter: retryAfter}
	default:
		cause = namedErrors[f.Kind]
	}
	return &remoteError{message: f.Message, cause: cause}
}

// remoteError keeps the text of an error from the other server beside the type
// its callers look for.
type remoteError struct {
	message string
	cause   error
}

func (e *remoteError) Error() string {
	if e.message == "" && e.cause != nil {
		return e.cause.Error()
	}
	return e.message
}

func (e *remoteError) Unwrap() error { return e.cause }
