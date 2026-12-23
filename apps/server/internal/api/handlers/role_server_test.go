package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humaecho"
	"github.com/labstack/echo/v4"
	"github.com/openpost/backend/internal/api/middleware"
	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/apitokens"
	"github.com/openpost/backend/internal/testdb"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/bun"
)

// newRoleTestServer serves an API over one organization with one workspace and
// three people: "web-token" is the organization's admin, "workspace-admin-token"
// a workspace admin outside the organization and "viewer-token" a viewer. The
// caller registers the routes under test.
func newRoleTestServer(t *testing.T) (*echo.Echo, *bun.DB, huma.API) {
	t.Helper()
	db := testdb.New(t)
	now := time.Date(2026, time.September, 2, 12, 0, 0, 0, time.UTC)
	user := &models.User{ID: "user-1", Email: "owner@example.com", CreatedAt: now}
	organization := &models.Organization{ID: "org-1", Name: "Example org", CreatedByID: user.ID, CreatedAt: now, UpdatedAt: now}
	member := &models.OrganizationMember{OrganizationID: organization.ID, UserID: user.ID, Role: models.OrganizationRoleAdmin, CreatedAt: now}
	workspace := &models.Workspace{ID: "workspace-1", OrganizationID: organization.ID, Name: "Main", CreatedAt: now}
	workspaceMember := &models.WorkspaceMember{WorkspaceID: workspace.ID, UserID: user.ID, Role: models.WorkspaceRoleAdmin, Status: models.WorkspaceMemberStatusActive, CreatedAt: now, UpdatedAt: now}
	viewer := &models.User{ID: "viewer-1", Email: "viewer@example.com", CreatedAt: now}
	viewerOrganizationMember := &models.OrganizationMember{OrganizationID: organization.ID, UserID: viewer.ID, Role: models.OrganizationRoleMember, CreatedAt: now}
	viewerWorkspaceMember := &models.WorkspaceMember{WorkspaceID: workspace.ID, UserID: viewer.ID, Role: models.WorkspaceRoleViewer, Status: models.WorkspaceMemberStatusActive, CreatedAt: now, UpdatedAt: now}
	workspaceAdmin := &models.User{ID: "workspace-admin", Email: "workspace-admin@example.com", CreatedAt: now}
	workspaceAdminMember := &models.WorkspaceMember{WorkspaceID: workspace.ID, UserID: workspaceAdmin.ID, Role: models.WorkspaceRoleAdmin, Status: models.WorkspaceMemberStatusActive, CreatedAt: now, UpdatedAt: now}
	for _, item := range []any{user, viewer, workspaceAdmin, organization, member, viewerOrganizationMember, workspace, workspaceMember, viewerWorkspaceMember, workspaceAdminMember} {
		_, err := db.NewInsert().Model(item).Exec(t.Context())
		require.NoError(t, err)
	}
	e := echo.New()
	api := humaecho.NewV4WithGroup(e, e.Group("/api/v1"), huma.DefaultConfig("Test", "1.0.0"))
	return e, db, api
}

func roleRequest(t *testing.T, e *echo.Echo, method, path string, body any) *httptest.ResponseRecorder {
	return roleRequestAs(t, e, "web-token", method, path, body)
}

func roleRequestAs(t *testing.T, e *echo.Echo, token, method, path string, body any) *httptest.ResponseRecorder {
	t.Helper()
	var payload bytes.Buffer
	if body != nil {
		require.NoError(t, json.NewEncoder(&payload).Encode(body))
	}
	request := httptest.NewRequestWithContext(t.Context(), method, path, &payload)
	request.Header.Set("Authorization", "Bearer "+token)
	if body != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	response := httptest.NewRecorder()
	e.ServeHTTP(response, request)
	return response
}

type roleTestAuthenticator struct{}

func (roleTestAuthenticator) AuthenticateBearer(_ context.Context, token string) (*middleware.Principal, error) {
	switch token {
	case "web-token":
		return &middleware.Principal{UserID: "user-1", Email: "owner@example.com"}, nil
	case "viewer-token":
		return &middleware.Principal{UserID: "viewer-1", Email: "viewer@example.com"}, nil
	case "workspace-admin-token":
		return &middleware.Principal{UserID: "workspace-admin", Email: "workspace-admin@example.com"}, nil
	default:
		return nil, apitokens.ErrInvalidToken
	}
}

func handlerPNG(t *testing.T, width, height int) []byte {
	t.Helper()
	canvas := image.NewRGBA(image.Rect(0, 0, width, height))
	canvas.Set(0, 0, color.RGBA{R: 242, G: 112, B: 42, A: 255})
	var encoded bytes.Buffer
	require.NoError(t, png.Encode(&encoded, canvas))
	return encoded.Bytes()
}
