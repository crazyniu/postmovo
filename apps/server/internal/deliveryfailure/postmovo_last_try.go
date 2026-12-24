package deliveryfailure

import (
	"regexp"
	"strings"
)

// A failure that PostMovo tries again by itself ends with that promise. When
// the last try failed too, LastTryAdvice takes its place. PromisedTry is a
// regular expression for PostgreSQL as well as for Go.
const (
	PromisedTry   = `PostMovo will try again[^.]*\.$`
	LastTryAdvice = "Several tries failed, so publish the post again later."
)

var promisedTry = regexp.MustCompile(PromisedTry)

// AfterLastTry words a failure that no automatic try follows.
func AfterLastTry(message string) string {
	return promisedTry.ReplaceAllString(message, LastTryAdvice)
}

// Reason leaves out the promise, for a problem met before anything was sent.
func Reason(message string) string {
	return strings.TrimSpace(promisedTry.ReplaceAllString(message, ""))
}
