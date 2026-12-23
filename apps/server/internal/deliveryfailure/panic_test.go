package deliveryfailure

import (
	"bytes"
	"log"
	"testing"

	"github.com/stretchr/testify/require"
)

func panickingCall() { panic("customer text") }

func TestRecoveredPanicLogsTheStackThatPanicked(t *testing.T) {
	var output bytes.Buffer
	previous := log.Writer()
	log.SetOutput(&output)
	t.Cleanup(func() { log.SetOutput(previous) })

	var failure *PanicError
	func() {
		defer func() {
			if recovered := recover(); recovered != nil {
				failure = RecoveredPanic(recovered)
			}
		}()
		panickingCall()
	}()

	require.NotNil(t, failure)
	require.Contains(t, output.String(), "deliveryfailure.panickingCall")
	classified := Classify(failure)
	require.Equal(t, "publication_panic", classified.Code)
	require.NotContains(t, classified.Message, "customer text")
}
