package api

import (
	"context"
	"net/http"
	"sync/atomic"
)

type writeTraceKey struct{}

// TrackCommandWrites records whether replaying the whole command could repeat
// an attempted change. A command may make several requests, including reads
// after a successful write; a transient error on its last request alone says
// nothing about whether replaying the command is safe.
func TrackCommandWrites(ctx context.Context) (context.Context, func() bool) {
	trace := new(atomic.Bool)
	return context.WithValue(ctx, writeTraceKey{}, trace), trace.Load
}

func recordCommandWrite(ctx context.Context, method string, status int) {
	// A rate-limit refusal does not write; earlier writes remain recorded.
	if method == http.MethodGet || method == http.MethodHead || method == http.MethodOptions || status == http.StatusTooManyRequests {
		return
	}
	if trace, ok := ctx.Value(writeTraceKey{}).(*atomic.Bool); ok {
		trace.Store(true)
	}
}
