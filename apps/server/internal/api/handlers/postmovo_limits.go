package handlers

import (
	"errors"

	"github.com/openpost/backend/internal/deliveryfailure"
	"github.com/openpost/backend/internal/platform"
)

const limitsUnknown = "PostMovo could not check what this channel allows. Try again. If it keeps failing, reconnect the channel."

// limitsProblem words why a channel's live limits could not be read, and tells
// whether that passes by itself. A network that is only out of reach for the
// moment must hold up neither a schedule nor a post: the post is sent later or
// tried again, and the network checks its own limits then.
func limitsProblem(provider string, err error) (message string, passes bool) {
	var limit platform.TikTokPublishError
	if errors.As(err, &limit) && limit.Valid() {
		return limit.Error(), false
	}
	failure := deliveryfailure.Classify(err).Named(provider)
	switch failure.Kind {
	case deliveryfailure.KindValidation, deliveryfailure.KindDuplicateContent, deliveryfailure.KindUnknown:
		// Their sentences speak of a post that was sent.
		return limitsUnknown, false
	default:
		return deliveryfailure.Reason(failure.Message), failure.Retryable
	}
}

// limitsCredentialError marks a failure to get a channel's access, which asks
// for a new connection unless the network was out of reach.
type limitsCredentialError struct{ cause error }

func (e limitsCredentialError) Error() string          { return e.cause.Error() }
func (e limitsCredentialError) CredentialCause() error { return e.cause }
