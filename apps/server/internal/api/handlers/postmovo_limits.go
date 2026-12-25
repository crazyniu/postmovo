package handlers

import (
	"context"
	"errors"
	"log"
	"runtime/debug"
	"sync"
	"time"

	"github.com/openpost/backend/internal/deliveryfailure"
	"github.com/openpost/backend/internal/platform"
)

const limitsUnknown = "PostMovo could not check what this channel allows. Try again. If it keeps failing, reconnect the channel."

// limitsWait is how long someone who writes or sends a post waits for a network
// that does not answer. After it the network counts as out of reach.
const limitsWait = 8 * time.Second

// readLimits asks a network what a channel allows. Getting the channel's access
// stays outside the time limit: a sign-in that is broken off while it is renewed
// can be lost.
func readLimits(ctx context.Context, provider platform.AccountCapabilityProvider, token string, input platform.AccountCapabilityInput) (platform.AccountCapabilityResult, error) {
	ctx, cancel := context.WithTimeout(ctx, limitsWait)
	defer cancel()
	return provider.ResolveAccountPublishingCapabilities(ctx, token, input)
}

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

// askSideBySide does the work for every index, a few at once, so a post for
// many channels does not wait for one network after the other. It starts no more
// once the request is over. A panic is raised again on the request goroutine.
func askSideBySide(ctx context.Context, count, limit int, work func(index int)) error {
	slots := make(chan struct{}, limit)
	panics := make([]any, count)
	var running sync.WaitGroup
	started := 0
	for started < count && ctx.Err() == nil {
		select {
		case slots <- struct{}{}:
		case <-ctx.Done():
			continue
		}
		index := started
		started++
		running.Go(func() {
			defer func() {
				if raised := recover(); raised != nil {
					log.Printf("reading channel limits panicked: %v\n%s", raised, debug.Stack())
					panics[index] = raised
				}
				<-slots
			}()
			work(index)
		})
	}
	running.Wait()
	for _, raised := range panics {
		if raised != nil {
			panic(raised)
		}
	}
	if started < count {
		return ctx.Err()
	}
	return nil
}
