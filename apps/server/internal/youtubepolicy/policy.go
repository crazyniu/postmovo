// Package youtubepolicy holds PostMovo's rule for programs and YouTube.
//
// The YouTube API Services Developer Policies do not allow PostMovo to pass
// YouTube on to other programs (III.I.15), and ask for the person's consent
// before every upload, comment or other action (III.I.2, III.E.3). So a
// program outside PostMovo (an API key, an AI app over MCP, the CLI, the SDK,
// a connected app, a self-hosted server) sees that a YouTube channel is
// connected and prepares drafts for it. It reads no YouTube data and sends
// nothing to YouTube: the signed-in person does that in PostMovo.
package youtubepolicy

import (
	"context"
	"errors"
	"strings"
)

// Platform is the provider name of YouTube channels.
const Platform = "youtube"

// Label stands in for the channel's own name where a program asks.
const Label = "YouTube"

// The answers a program gets. They are shown to people by AI apps, so they
// say what to do instead.
const (
	refusedMessage = "This post goes to YouTube, so a person has to approve it: open it in PostMovo and schedule or publish it there. To edit an already scheduled post from here, cancel its schedule first."
	dataMessage    = "YouTube comments, numbers and channel details are only available to a person signed in to PostMovo."
	connectMessage = "A YouTube channel can only be connected by a person signed in to PostMovo."
	failedMessage  = "This video did not go out on YouTube. Open the post in PostMovo to see why."
)

var (
	// ErrPersonRequired refuses a YouTube write that a program asked for.
	ErrPersonRequired = errors.New(refusedMessage)
	// ErrDataUnavailable refuses YouTube data to a program.
	ErrDataUnavailable = errors.New(dataMessage)
	// ErrPersonConnects refuses a YouTube connection that a program starts.
	ErrPersonConnects = errors.New(connectMessage)
)

type outsideKey struct{}

// WithOutside marks a request that a program made with a key or token, not
// the person with their own sign-in.
func WithOutside(ctx context.Context) context.Context {
	return context.WithValue(ctx, outsideKey{}, true)
}

// Outside reports whether a program outside PostMovo made the request.
func Outside(ctx context.Context) bool {
	outside, _ := ctx.Value(outsideKey{}).(bool)
	return outside
}

// IsYouTube reports whether a stored platform name is YouTube.
func IsYouTube(platform string) bool {
	return strings.EqualFold(strings.TrimSpace(platform), Platform)
}

// Hides reports whether this network's data stays out of the answer.
func Hides(ctx context.Context, platform string) bool {
	return IsYouTube(platform) && Outside(ctx)
}

// Failure stands in for YouTube's own answer about a video that failed.
func Failure(message string) string {
	if message == "" {
		return ""
	}
	return failedMessage
}
