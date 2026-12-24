// Package youtubepolicy holds PostMovo's rule for programs and YouTube.
//
// The YouTube API Services Developer Policies ask for the person's consent to
// every upload, comment or other action (III.I.2, III.E.3). So what a program
// outside PostMovo (an API key, an AI app over MCP, the CLI, the SDK, an
// automation, a connected app) sends to YouTube waits for the signed-in
// person: a planned video until they approve it, a reply until they send it.
// Everything else a program does for them works as on any other network.
package youtubepolicy

import (
	"context"
	"errors"
	"strings"
)

// Platform is the provider name of YouTube channels.
const Platform = "youtube"

// Label stands in for a channel's own name where it is not passed on.
const Label = "YouTube"

// refusal is an answer a program gets. AI apps show it to people, so it is
// written in full sentences and says what to do instead.
type refusal string

func (r refusal) Error() string { return string(r) }

// Refusal returns the answer for the program if err is one of these refusals.
func Refusal(err error) (string, bool) {
	var answer refusal
	if !errors.As(err, &answer) {
		return "", false
	}
	return string(answer), true
}

const (
	// ErrPersonApproves refuses an approval that no person gave.
	ErrPersonApproves refusal = "Only a person signed in to PostMovo can approve a YouTube video."
	// ErrPersonDeletes refuses deleting a published video.
	ErrPersonDeletes refusal = "A video on YouTube can only be deleted by a person: open the post in PostMovo and delete it there."
	// ErrPersonModerates refuses hiding, deleting or liking a comment.
	ErrPersonModerates refusal = "On YouTube a person hides, deletes and likes comments themselves: open the comment in the Inbox in PostMovo."
	// ErrNoStoredComment refuses a reply that has no comment to wait under.
	ErrNoStoredComment refusal = "A YouTube reply waits under its comment until a person sends it, and PostMovo does not have this comment yet. Refresh Community, then reply to the comment there."
)

type outsideKey struct{}

// WithOutside marks a request that a program made with a key or token, not
// the person with their own sign-in. program is what it calls itself, if it
// does.
func WithOutside(ctx context.Context, program string) context.Context {
	return context.WithValue(ctx, outsideKey{}, strings.TrimSpace(program))
}

// Outside reports whether a program outside PostMovo made the request.
func Outside(ctx context.Context) bool {
	_, outside := ctx.Value(outsideKey{}).(string)
	return outside
}

// Program returns the name of the program that made the request.
func Program(ctx context.Context) string {
	name, _ := ctx.Value(outsideKey{}).(string)
	return name
}

// IsYouTube reports whether a stored platform name is YouTube.
func IsYouTube(platform string) bool {
	return strings.EqualFold(strings.TrimSpace(platform), Platform)
}
