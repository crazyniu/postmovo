package handlers

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/uptrace/bun"

	"github.com/openpost/backend/internal/api/middleware"
	"github.com/openpost/backend/internal/services/workspaceaccess"
)

// PostMovo, as the 2FA column of Buffer's team list: a workspace admin sees
// which members protect their sign-in with a second step.

// MemberSecurityHandler serves the members' sign-in protection to admins.
type MemberSecurityHandler struct {
	db   *bun.DB
	auth middleware.Authenticator
}

func NewMemberSecurityHandler(db *bun.DB, auth middleware.Authenticator) *MemberSecurityHandler {
	return &MemberSecurityHandler{db: db, auth: auth}
}

// MemberSecurity is one member's sign-in protection.
type MemberSecurity struct {
	UserID    string `json:"user_id" bun:"user_id"`
	TwoFactor bool   `json:"two_factor" bun:"two_factor" doc:"Whether the member signs in with an authenticator app or a passkey"`
}

type MemberSecurityInput struct {
	ID string `path:"id" doc:"Workspace ID"`
}

type MemberSecurityOutput struct {
	Body struct {
		Members []MemberSecurity `json:"members"`
	}
}

func (h *MemberSecurityHandler) RegisterRoutes(api huma.API) {
	huma.Register(api, huma.Operation{
		OperationID: "list-workspace-member-security", Method: http.MethodGet, Path: "/workspaces/{id}/member-security",
		Summary: "List which workspace members use two-step sign-in", Tags: []string{"Workspaces"},
		Middlewares: huma.Middlewares{middleware.AuthMiddleware(api, h.auth)},
		Errors:      []int{403, 404},
	}, h.list)
}

func (h *MemberSecurityHandler) list(ctx context.Context, input *MemberSecurityInput) (*MemberSecurityOutput, error) {
	if err := requireWorkspaceLevel(ctx, h.db, input.ID, middleware.GetUserID(ctx), workspaceaccess.LevelAdminister); err != nil {
		return nil, err
	}
	out := &MemberSecurityOutput{}
	out.Body.Members = []MemberSecurity{}
	err := h.db.NewSelect().TableExpr("workspace_members AS member").
		ColumnExpr("member.user_id").
		ColumnExpr("(account.totp_enabled_at IS NOT NULL OR account.passkey_enabled_at IS NOT NULL) AS two_factor").
		Join("JOIN users AS account ON account.id = member.user_id").
		Where("member.workspace_id = ?", input.ID).
		OrderExpr("member.user_id").Scan(ctx, &out.Body.Members)
	if err != nil {
		return nil, huma.Error500InternalServerError("failed to load member security")
	}
	return out, nil
}
