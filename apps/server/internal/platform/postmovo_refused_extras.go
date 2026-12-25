package platform

import (
	"errors"
	"net/http"
)

// settleExtra decides about a cover, caption file or playlist entry that is
// sent after the network took the video. When the network refuses it for good,
// the post stands without it and the code of what is missing is noted: a failed
// post would have people publish a video that is already out a second time.
// An answer that may change is returned, so the next try adds the extra again;
// on the last try it settles the extra like a refusal.
func settleExtra(err error, code string, lastTry bool, refused *[]string) error {
	var answer *HTTPError
	if !errors.As(err, &answer) || answer.StatusCode < 400 || answer.StatusCode == http.StatusUnauthorized {
		return err
	}
	mayChange := answer.StatusCode >= 500
	switch answer.StatusCode {
	case http.StatusRequestTimeout, http.StatusTooEarly, http.StatusTooManyRequests:
		mayChange = true
	}
	if mayChange && !lastTry {
		return err
	}
	if answer.Code == youtubeThumbnailNeedsVerification {
		code = answer.Code
	}
	*refused = append(*refused, code)
	return nil
}
