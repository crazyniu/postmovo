package postmovocloud

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"strings"

	"github.com/openpost/backend/internal/deliveryfailure"
	"github.com/openpost/backend/internal/platform"
	"github.com/openpost/backend/internal/platform/relay"
)

const (
	tryAgain    = " PostMovo will try again."
	longestText = 600
)

// refusal is an answer of the cloud that is not a success.
type refusal struct {
	reply
	detail string
}

func newRefusal(answer reply, body []byte) *refusal {
	var problem struct {
		Detail string `json:"detail"`
		Errors []struct {
			Message  string `json:"message"`
			Location string `json:"location"`
		} `json:"errors"`
	}
	refused := &refusal{reply: answer}
	if json.Unmarshal(body, &problem) != nil {
		return refused
	}
	refused.detail = strings.TrimSpace(problem.Detail)
	for _, item := range problem.Errors {
		if item.Location != "" && item.Message != "" {
			refused.detail += fmt.Sprintf(" (%s: %s)", item.Location, item.Message)
		}
	}
	if runes := []rune(refused.detail); len(runes) > longestText {
		refused.detail = string(runes[:longestText]) + "…"
	}
	return refused
}

func (r *refusal) Error() string {
	switch {
	case r.status == http.StatusUnauthorized:
		return "PostMovo rejected your API key. Check POSTMOVO_API_KEY in this server's settings file."
	case r.detail != "":
		return r.detail
	default:
		return fmt.Sprintf("PostMovo's cloud answered with status %d.", r.status)
	}
}

// DeliveryFailure words the refusal for the post it stopped.
func (r *refusal) DeliveryFailure() deliveryfailure.Failure {
	failure := deliveryfailure.Failure{
		Kind: deliveryfailure.KindUnknown, Code: "postmovo:refused", HTTPStatus: r.status,
		Message: r.Error(), Action: deliveryfailure.ActionRetry,
	}
	switch {
	case r.status == http.StatusUnauthorized:
		failure.Code = "postmovo:api_key_rejected"
	case r.status == http.StatusBadRequest, r.status == http.StatusUnprocessableEntity:
		failure.Kind, failure.Action = deliveryfailure.KindValidation, deliveryfailure.ActionEdit
	case r.passes():
		failure.Kind, failure.Retryable, failure.RetryAfter = deliveryfailure.KindProviderServer, true, r.retryAfter
		if r.status == http.StatusTooManyRequests {
			failure.Kind = deliveryfailure.KindRateLimited
		}
		failure.Message += tryAgain
	}
	return failure
}

// passes reports a refusal that has nothing to do with what was asked.
func (r *refusal) passes() bool {
	return r.status == http.StatusTooManyRequests || r.status == http.StatusRequestTimeout || r.status >= http.StatusInternalServerError
}

// turnedAway reports an answer that proves the cloud did nothing.
func turnedAway(err error) bool {
	var refused *refusal
	return errors.As(err, &refused) && refused.status != 0 && (refused.status == http.StatusTooManyRequests || !refused.passes())
}

// unreachable is a call that got no answer.
type unreachable struct{ cause *platform.TransportError }

func newUnreachable(err error) *unreachable {
	kind := platform.TransportFailureConnection
	var network net.Error
	switch {
	case errors.Is(err, context.Canceled):
		kind = platform.TransportFailureCanceled
	case errors.Is(err, context.DeadlineExceeded), errors.As(err, &network) && network.Timeout():
		kind = platform.TransportFailureTimeout
	}
	return &unreachable{cause: &platform.TransportError{Kind: kind}}
}

func (u *unreachable) Error() string { return "This server can't reach PostMovo's cloud." }
func (u *unreachable) Unwrap() error { return u.cause }

func (u *unreachable) DeliveryFailure() deliveryfailure.Failure {
	return deliveryfailure.Failure{
		Kind: deliveryfailure.KindNetwork, Code: "postmovo:unreachable",
		Message: u.Error() + tryAgain, Action: deliveryfailure.ActionRetry, Retryable: true,
	}
}

// notPublished is why a post of the cloud did not go out.
type notPublished struct{ failure deliveryfailure.Failure }

func (e *notPublished) Error() string                            { return e.failure.Message }
func (e *notPublished) DeliveryFailure() deliveryfailure.Failure { return e.failure }

// asNetwork gives a failed call about a channel the type a network's own
// adapter would give it, which is what decides about the next try.
func asNetwork(err error) error {
	var refused *refusal
	switch {
	case !errors.As(err, &refused):
		return err
	case refused.status == http.StatusNotFound:
		return relay.Reconnect().Err()
	case refused.passes():
		return &platform.HTTPError{StatusCode: refused.status, RetryAfter: refused.retryAfter}
	default:
		return refused
	}
}

func needsReconnect(err error) bool {
	var network *platform.HTTPError
	return errors.As(err, &network) && network.Code == relay.ReconnectCode
}
