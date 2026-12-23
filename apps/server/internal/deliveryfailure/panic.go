package deliveryfailure

import (
	"fmt"
	"log"
	"runtime/debug"
)

// PanicError is a panic turned into an ordinary failure, so the job that hit
// it still gets a stored outcome.
type PanicError struct {
	Recovered any
}

func (e *PanicError) Error() string {
	return fmt.Sprintf("recovered panic: %v", e.Recovered)
}

// RecoveredPanic logs the panic with the stack that caused it. Call it in the
// deferred function that recovered: the stack is gone afterwards.
func RecoveredPanic(recovered any) *PanicError {
	log.Printf("recovered panic: %v\n%s", recovered, debug.Stack())
	return &PanicError{Recovered: recovered}
}
