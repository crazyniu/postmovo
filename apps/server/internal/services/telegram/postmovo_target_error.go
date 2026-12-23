package telegram

// PostMovo fork: a failed check before sending says what to do next. It used
// to read as rejected content, so a short Telegram outage failed a post for good.

import (
	"errors"
	"net/http"

	"github.com/openpost/backend/internal/deliveryfailure"
	"github.com/openpost/backend/internal/platform"
)

type targetError struct {
	*SafeError
	failure deliveryfailure.Failure
}

func (err *targetError) Unwrap() error { return err.SafeError }

func (err *targetError) DeliveryFailure() deliveryfailure.Failure { return err.failure }

// retryLater is a check that got no answer. Nothing was sent, so sending the
// post again is safe.
func retryLater(cause *SafeError) error {
	return &targetError{SafeError: cause, failure: deliveryfailure.Failure{
		Kind: deliveryfailure.KindNetwork, Code: cause.SafeCode(), Retryable: true, Action: deliveryfailure.ActionRetry,
		Message: "PostMovo could not check this Telegram chat. It will retry automatically.",
	}}
}

// chatClosed is a chat the bot can no longer post in.
func (service *Service) chatClosed(cause error) error {
	safe := ErrBotNotMember
	errors.As(cause, &safe)
	return &targetError{SafeError: safe, failure: deliveryfailure.Failure{
		Kind: deliveryfailure.KindPermission, Code: safe.SafeCode(), Action: deliveryfailure.ActionProvider,
		Message: "PostMovo can no longer post in this Telegram chat. Make @" + service.botUsername + " an administrator that can post messages, then publish again.",
	}}
}

// lookupError reads a failed chat lookup: Telegram answers 400 or 403 for a
// chat that is gone or removed the bot.
func (service *Service) lookupError(err error) error {
	var answer *platform.HTTPError
	if errors.As(err, &answer) && (answer.StatusCode == http.StatusBadRequest || answer.StatusCode == http.StatusForbidden) {
		return service.chatClosed(ErrBotNotMember)
	}
	return retryLater(ErrProviderUnavailable)
}
