package platform

import (
	"errors"
	"net/http"
)

// settleExtra decides about a cover, caption file or playlist entry that is
// sent after the network took the video. When the network refuses it for good,
// the post stands without it and the code of what is missing is noted: a failed
// post would have people publish a video that is already out a second time.
// Every other error is returned, so the next attempt adds the extra again.
func settleExtra(err error, code string, refused *[]string) error {
	var answer *HTTPError
	if !errors.As(err, &answer) || answer.StatusCode < 400 || answer.StatusCode >= 500 {
		return err
	}
	switch answer.StatusCode {
	case http.StatusUnauthorized, http.StatusRequestTimeout, http.StatusTooEarly, http.StatusTooManyRequests:
		return err
	}
	if answer.Code == youtubeThumbnailNeedsVerification {
		code = answer.Code
	}
	*refused = append(*refused, code)
	return nil
}
