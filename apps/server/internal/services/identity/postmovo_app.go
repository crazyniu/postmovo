package identity

import (
	"net/url"
	"strings"
)

// AppScheme opens the PostMovo phone app.
const AppScheme = "postmovo"

// appStatePrefix marks sign-ins the phone app started in a browser. The state
// is stored only as a hash, so the mark must be readable without the database.
const appStatePrefix = "app-"

// AppReturnURL is where a callback of the phone app goes on to, or "" for a
// sign-in a web page started. The code in it is worthless to another app that
// claims the same scheme: completing also takes the binding, which only the app
// that started the sign-in was given.
func AppReturnURL(state, code, failure string) string {
	if !strings.HasPrefix(state, appStatePrefix) {
		return ""
	}
	query := url.Values{"state": {state}}
	if code != "" {
		query.Set("code", code)
	}
	if failure != "" {
		query.Set("error", failure)
	}
	return AppScheme + "://signed-in?" + query.Encode()
}
