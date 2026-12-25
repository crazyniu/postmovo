package handlers

import (
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	publicationservice "github.com/openpost/backend/internal/services/publications"
)

// mcpErrorIssue is one thing wrong with a call, as the REST API names it.
type mcpErrorIssue struct {
	Field   string `json:"field,omitempty"`
	Message string `json:"message,omitempty"`
}

const mcpReconnectRequired = "reconnect_required"

// mcpToolErrorDetails is the machine-readable half of a tool failure. Next is
// the step that gets out of it, where there is one.
type mcpToolErrorDetails struct {
	Code      string          `json:"code"`
	Message   string          `json:"message"`
	Status    int             `json:"status,omitempty"`
	Retryable bool            `json:"retryable"`
	Issues    []mcpErrorIssue `json:"issues,omitempty"`
	Next      string          `json:"next,omitempty"`
}

func mcpErrorIssues(problems []*huma.ErrorDetail) []mcpErrorIssue {
	issues := make([]mcpErrorIssue, 0, len(problems))
	for _, problem := range problems {
		if problem != nil {
			issues = append(issues, mcpErrorIssue{Field: problem.Location, Message: problem.Message})
		}
	}
	return issues
}

func (e *mcpError) details() mcpToolErrorDetails {
	details := mcpToolErrorDetails{Code: e.stableCode(), Message: e.Message, Status: e.Status, Issues: e.Issues}
	for _, issue := range e.Issues {
		if issue.Field == mcpReconnectRequired {
			details.Code = mcpReconnectRequired
		}
	}
	switch details.Code {
	case problemRateLimited, problemBadGateway, problemServiceUnavailable, problemGatewayTimeout, string(publicationservice.ErrorTemporaryUnavailable):
		details.Retryable = true
		details.Next = "Wait a moment, then repeat the same call."
	case string(publicationservice.ErrorRevisionConflict):
		details.Next = "Read the post again with get_post and repeat the call with its current revision."
	case mcpReconnectRequired:
		details.Next = "Give the person a link from create_connect_link to reconnect the channel, then repeat the call."
	case problemWorkspaceOutsideScope:
		details.Next = "Use a workspace from list_workspaces, or ask the person to connect the assistant to this workspace."
	case mcpToolErrorInsufficientScope:
		details.Next = "Ask the person to connect the assistant again with full access."
	}
	if e.Status == http.StatusTooManyRequests {
		details.Retryable = true
	}
	return details
}
