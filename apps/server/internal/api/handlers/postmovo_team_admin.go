package handlers

import (
	"context"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/openpost/backend/internal/api/middleware"
	"github.com/openpost/backend/internal/services/workspaceaccess"
	"github.com/openpost/backend/internal/services/workspaceteam"
)

// PostMovo: leaving a workspace, what changed in its team, and the members'
// API keys that reach it.

type LeaveWorkspaceInput struct {
	PathID string `path:"id" doc:"Workspace ID"`
}

type LeaveWorkspaceOutput struct {
	Body struct {
		Left bool `json:"left"`
	}
}

type WorkspaceAccessEventsInput struct {
	PathID string `path:"id" doc:"Workspace ID"`
	Before string `query:"before" maxLength:"100" doc:"ID of the last event already read; the answer goes on after it"`
	Limit  int64  `query:"limit" minimum:"1" maximum:"100" default:"30" doc:"Number of events"`
}

type WorkspaceAccessEvent struct {
	ID           string `json:"id"`
	Action       string `json:"action" enum:"invitation.created,invitation.resent,invitation.revoked,invitation.accepted,member.role_changed,member.deactivated,member.reactivated,member.removed,member.left,api_key.revoked"`
	ActorName    string `json:"actor_name" doc:"Who did it; empty when the plan did or the account is gone"`
	SubjectName  string `json:"subject_name" doc:"The person it is about: their name, or the address the change was stored with"`
	PreviousRole string `json:"previous_role,omitempty"`
	Role         string `json:"role,omitempty"`
	CreatedAt    string `json:"created_at"`
}

type WorkspaceAccessEventsOutput struct {
	Body struct {
		Events  []WorkspaceAccessEvent `json:"events" doc:"Newest first"`
		HasMore bool                   `json:"has_more"`
	}
}

type WorkspaceAPIKeysInput struct {
	PathID string `path:"id" doc:"Workspace ID"`
}

type WorkspaceAPIKey struct {
	APITokenResponse
	UserID     string `json:"user_id" doc:"The member the key belongs to"`
	OwnerName  string `json:"owner_name" doc:"The member's name, or their email address"`
	OwnerEmail string `json:"owner_email"`
}

type WorkspaceAPIKeysOutput struct {
	Body []WorkspaceAPIKey
}

type RevokeWorkspaceAPIKeyInput struct {
	PathID string `path:"id" doc:"Workspace ID"`
	KeyID  string `path:"key_id" doc:"API key ID"`
}

// RegisterTeamAdminRoutes registers them beside the workspace's other routes.
func (h *WorkspaceHandler) RegisterTeamAdminRoutes(api huma.API) {
	operation := func(id, method, path, summary, description string, codes ...int) huma.Operation {
		return huma.Operation{
			OperationID: id, Method: method, Path: "/workspaces/{id}" + path, Summary: summary, Description: description,
			Tags: []string{tagWorkspaces}, Middlewares: huma.Middlewares{middleware.AuthMiddleware(api, h.auth)}, Errors: codes,
		}
	}
	huma.Register(api, operation("leave-workspace", http.MethodPost, "/leave", "Leave a workspace",
		"Ends your own access. The owner and the last active administrator cannot leave.", 403, 404, 409), h.leaveWorkspace)
	huma.Register(api, operation("list-workspace-access-events", http.MethodGet, "/access-events", "List changes to the team",
		"Invitations, roles, access and revoked API keys, newest first. Administrators only.", 403, 404), h.listAccessEvents)
	huma.Register(api, operation("list-workspace-api-keys", http.MethodGet, "/api-keys", "List the members' API keys",
		"Every key that works in this workspace, without its secret. Administrators only.", 403, 404), h.listMemberKeys)
	huma.Register(api, operation("revoke-workspace-api-key", http.MethodDelete, "/api-keys/{key_id}", "Revoke a member's API key",
		"Only for keys limited to this workspace. Administrators only.", 403, 404), h.revokeMemberKey)
}

func (h *WorkspaceHandler) leaveWorkspace(ctx context.Context, input *LeaveWorkspaceInput) (*LeaveWorkspaceOutput, error) {
	userID := middleware.GetUserID(ctx)
	if err := requireWorkspaceLevel(ctx, h.db, input.PathID, userID, workspaceaccess.LevelRead); err != nil {
		return nil, err
	}
	if err := h.team.Leave(ctx, input.PathID, userID); err != nil {
		return nil, workspaceTeamHTTPError(err, "failed to leave the workspace")
	}
	out := &LeaveWorkspaceOutput{}
	out.Body.Left = true
	return out, nil
}

func (h *WorkspaceHandler) listAccessEvents(ctx context.Context, input *WorkspaceAccessEventsInput) (*WorkspaceAccessEventsOutput, error) {
	if err := requireWorkspaceLevel(ctx, h.db, input.PathID, middleware.GetUserID(ctx), workspaceaccess.LevelAdminister); err != nil {
		return nil, err
	}
	events, more, err := h.team.AccessEvents(ctx, input.PathID, input.Before, input.Limit)
	if err != nil {
		return nil, workspaceTeamHTTPError(err, "failed to load the team's changes")
	}
	out := &WorkspaceAccessEventsOutput{}
	out.Body.HasMore = more
	out.Body.Events = make([]WorkspaceAccessEvent, len(events))
	for index, event := range events {
		out.Body.Events[index] = accessEventResponse(event)
	}
	return out, nil
}

func accessEventResponse(event workspaceteam.AccessEvent) WorkspaceAccessEvent {
	subject := event.SubjectName
	if subject == "" {
		subject = event.SubjectEmail
	}
	return WorkspaceAccessEvent{
		ID: event.ID, Action: event.Action, ActorName: event.ActorName, SubjectName: subject,
		PreviousRole: event.PreviousRole, Role: event.Role, CreatedAt: event.CreatedAt.UTC().Format(time.RFC3339),
	}
}

func (h *WorkspaceHandler) listMemberKeys(ctx context.Context, input *WorkspaceAPIKeysInput) (*WorkspaceAPIKeysOutput, error) {
	if err := requireWorkspaceLevel(ctx, h.db, input.PathID, middleware.GetUserID(ctx), workspaceaccess.LevelAdminister); err != nil {
		return nil, err
	}
	keys, err := h.team.MemberKeys(ctx, input.PathID)
	if err != nil {
		return nil, workspaceTeamHTTPError(err, "failed to list the members' API keys")
	}
	out := &WorkspaceAPIKeysOutput{Body: make([]WorkspaceAPIKey, len(keys))}
	for index, key := range keys {
		out.Body[index] = WorkspaceAPIKey{
			APITokenResponse: apiTokenResponse(key.APIToken), UserID: key.UserID, OwnerName: key.OwnerName, OwnerEmail: key.OwnerEmail,
		}
	}
	return out, nil
}

func (h *WorkspaceHandler) revokeMemberKey(ctx context.Context, input *RevokeWorkspaceAPIKeyInput) (*RevokeAPITokenOutput, error) {
	actorUserID := middleware.GetUserID(ctx)
	if err := requireWorkspaceLevel(ctx, h.db, input.PathID, actorUserID, workspaceaccess.LevelAdminister); err != nil {
		return nil, err
	}
	if err := h.team.RevokeMemberKey(ctx, input.PathID, input.KeyID, actorUserID); err != nil {
		return nil, workspaceTeamHTTPError(err, "failed to revoke the API key")
	}
	out := &RevokeAPITokenOutput{}
	out.Body.Revoked = true
	return out, nil
}
