package platform

import (
	"errors"
	"net/http"
)

// RefusedError is a call the network or its settings do not allow. Message
// tells the person what to change and never holds the network's own text.
type RefusedError struct{ Message string }

func (e *RefusedError) Error() string { return e.Message }

// refusedWhen answers with message when the network refused with one of these
// statuses, and with the error itself otherwise.
func refusedWhen(err error, message string, statuses ...int) error {
	var answer *HTTPError
	if errors.As(err, &answer) {
		for _, status := range statuses {
			if answer.StatusCode == status {
				return &RefusedError{Message: message}
			}
		}
	}
	return err
}

var notAllowed = []int{http.StatusUnauthorized, http.StatusForbidden}
