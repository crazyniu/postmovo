package commands

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"slices"

	"github.com/openpost/cli/internal/api"
)

// interruptedCreate keeps the request ID of a create whose result is unknown.
type interruptedCreate struct {
	requestID string
	err       error
}

func (e *interruptedCreate) Error() string {
	return fmt.Sprintf("%v (to retry without a second post, repeat with --request-id %s)", e.err, e.requestID)
}

func (e *interruptedCreate) Unwrap() error { return e.err }

func createError(requestID string, err error) error {
	if !api.Interrupted(err) {
		return err
	}
	return &interruptedCreate{requestID: requestID, err: err}
}

type errorReport struct {
	Message   string           `json:"message"`
	Status    int              `json:"status,omitempty"`
	Code      string           `json:"code,omitempty"`
	Issues    []api.ErrorIssue `json:"issues,omitempty"`
	Retryable bool             `json:"retryable"`
	RequestID string           `json:"request_id,omitempty"`
}

// Main runs one command and returns the process exit code.
func Main(version string) int {
	args := os.Args[1:]
	root := NewRoot(version)
	root.SetArgs(args)
	ctx, wrote := api.TrackCommandWrites(context.Background())
	err := root.ExecuteContext(ctx)
	if err == nil {
		return 0
	}
	asJSON, _ := root.PersistentFlags().GetBool("json")
	// A flag error stops parsing, possibly before --json is read.
	reportError(os.Stderr, asJSON || slices.Contains(args, "--json"), err, wrote())
	return 1
}

func reportError(w io.Writer, asJSON bool, err error, wrote bool) {
	var answer *api.Error
	refused := errors.As(err, &answer)
	if !asJSON {
		_, _ = fmt.Fprintln(w, "error:", err)
		// "validation failed" alone does not say which field is wrong.
		for i := 0; refused && i < len(answer.Issues); i++ {
			if issue := answer.Issues[i]; issue.Location != "" {
				_, _ = fmt.Fprintf(w, "  %s: %s\n", issue.Location, issue.Message)
			}
		}
		return
	}
	report := errorReport{Message: err.Error(), Retryable: api.Interrupted(err)}
	if refused {
		report.Status, report.Code, report.Issues = answer.StatusCode, answer.Code, answer.Issues
		report.Retryable = report.Retryable || answer.StatusCode == http.StatusTooManyRequests
	}
	var interrupted *interruptedCreate
	if errors.As(err, &interrupted) {
		report.RequestID = interrupted.requestID
	} else if wrote {
		// Retrying the whole command is not safe after a write unless
		// the command tells the caller exactly how to reuse its key.
		report.Retryable = false
	}
	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")
	_ = encoder.Encode(map[string]errorReport{"error": report})
}
