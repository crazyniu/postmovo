package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/entitlements"
)

func TestIdeaBoardColumnsAndPlacements(t *testing.T) {
	t.Parallel()
	authenticator := workspaceTestAuthenticator{
		"web-token":    {UserID: "user-1", Email: "user@example.com"},
		"viewer-token": {UserID: "viewer-1", Email: "viewer@example.com"},
	}
	srv := newWorkspaceTestServerWithAuthenticator(t, entitlements.NewSelfHostedService(), authenticator)
	seedWorkspaceUserAndMember(t, srv.db, "user-1", "user@example.com", models.WorkspaceRoleAdmin)
	ctx := t.Context()
	_, err := srv.db.NewInsert().Model(&models.User{ID: "viewer-1", Email: "viewer@example.com", PasswordHash: "hash", CreatedAt: time.Now().UTC()}).Exec(ctx)
	require.NoError(t, err)
	_, err = srv.db.NewInsert().Model(&models.WorkspaceMember{WorkspaceID: "ws-1", UserID: "viewer-1", Role: models.WorkspaceRoleViewer}).Exec(ctx)
	require.NoError(t, err)
	_, err = srv.db.NewInsert().Model(&models.Workspace{ID: "ws-2", OrganizationID: "org-1", Name: "Second"}).Exec(ctx)
	require.NoError(t, err)
	_, err = srv.db.NewInsert().Model(&models.WorkspaceMember{WorkspaceID: "ws-2", UserID: "user-1", Role: models.WorkspaceRoleAdmin}).Exec(ctx)
	require.NoError(t, err)
	for _, item := range [][2]string{{"idea-1", "ws-1"}, {"idea-2", "ws-1"}, {"idea-3", "ws-1"}, {"other-idea", "ws-2"}} {
		_, err = srv.db.ExecContext(ctx, `INSERT INTO scratchpad_items (id, workspace_id, text, source_url, source_author, source_excerpt, draft_text)
			VALUES (?, ?, 'note', '', '', '', '')`, item[0], item[1])
		require.NoError(t, err)
	}
	NewIdeaBoardHandler(srv.db, authenticator).RegisterRoutes(srv.api)

	board := func(rec *httptest.ResponseRecorder) IdeaBoard {
		t.Helper()
		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		var out IdeaBoard
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &out))
		return out
	}
	addGroup := func(name string) string {
		t.Helper()
		rec := srv.postJSON(t, "/api/v1/idea-board/groups", map[string]any{"workspace_id": "ws-1", "name": name}, "web-token")
		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		var group models.IdeaGroup
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &group))
		return group.ID
	}
	place := func(group string, items ...string) *httptest.ResponseRecorder {
		return srv.postJSON(t, "/api/v1/idea-board/place", map[string]any{"workspace_id": "ws-1", "group_id": group, "item_ids": items}, "web-token")
	}
	where := func(b IdeaBoard) map[string]string {
		out := map[string]string{}
		for _, p := range b.Placements {
			out[p.ItemID] = p.GroupID
		}
		return out
	}

	// A board opens with Buffer's starter columns once; deleted, they stay gone.
	starters := board(srv.getJSON(t, "/api/v1/idea-board?workspace_id=ws-1", "web-token"))
	require.Len(t, starters.Groups, 3)
	require.Equal(t, []string{"To Do", "In Progress", "Done"}, []string{starters.Groups[0].Name, starters.Groups[1].Name, starters.Groups[2].Name})
	require.Empty(t, starters.Placements)
	for _, group := range starters.Groups {
		require.Equal(t, http.StatusNoContent, srv.deleteJSON(t, "/api/v1/idea-board/groups/"+group.ID+"?workspace_id=ws-1", "web-token").Code)
	}
	empty := board(srv.getJSON(t, "/api/v1/idea-board?workspace_id=ws-1", "web-token"))
	require.Empty(t, empty.Groups)
	require.Empty(t, empty.Placements)

	todo := addGroup("To do")
	doing := addGroup("  In progress  ")
	got := board(srv.getJSON(t, "/api/v1/idea-board?workspace_id=ws-1", "web-token"))
	require.Len(t, got.Groups, 2)
	require.Equal(t, []string{"To do", "In progress"}, []string{got.Groups[0].Name, got.Groups[1].Name})

	order := func(b IdeaBoard, group string) []string {
		var ids []string
		for _, p := range b.Placements {
			if p.GroupID == group {
				ids = append(ids, p.ItemID)
			}
		}
		return ids
	}
	// A column takes the ideas it is given, in order; moving an idea takes it out of its old column.
	got = board(place(todo, "idea-2", "idea-1"))
	require.Equal(t, map[string]string{"idea-1": todo, "idea-2": todo}, where(got))
	got = board(place(doing, "idea-1"))
	require.Equal(t, map[string]string{"idea-1": doing, "idea-2": todo}, where(got))
	// An idea a teammate added in the meantime stays in the column.
	got = board(place(todo, "idea-1"))
	require.Equal(t, []string{"idea-1", "idea-2"}, order(got, todo))
	got = board(place(todo, "idea-2", "idea-1"))
	require.Equal(t, []string{"idea-2", "idea-1"}, order(got, todo))
	got = board(place(doing, "idea-1"))
	require.Equal(t, map[string]string{"idea-1": doing, "idea-2": todo}, where(got))
	got = board(place("", "idea-2"))
	require.Equal(t, map[string]string{"idea-1": doing}, where(got))

	refused := place(todo, "other-idea")
	require.Equal(t, http.StatusNotFound, refused.Code, refused.Body.String())
	require.Equal(t, http.StatusBadRequest, place(todo, "idea-1", "idea-1").Code)

	rename := srv.patchJSON(t, "/api/v1/idea-board/groups/"+todo, map[string]any{"workspace_id": "ws-1", "name": "Next up"}, "web-token")
	require.Equal(t, http.StatusOK, rename.Code, rename.Body.String())
	require.Equal(t, http.StatusNotFound, srv.patchJSON(t, "/api/v1/idea-board/groups/"+todo, map[string]any{"workspace_id": "ws-2", "name": "x"}, "web-token").Code)

	got = board(srv.postJSON(t, "/api/v1/idea-board/groups/order", map[string]any{"workspace_id": "ws-1", "ids": []string{doing, todo}}, "web-token"))
	require.Equal(t, []string{"In progress", "Next up"}, []string{got.Groups[0].Name, got.Groups[1].Name})
	require.Equal(t, http.StatusBadRequest, srv.postJSON(t, "/api/v1/idea-board/groups/order", map[string]any{"workspace_id": "ws-1", "ids": []string{doing}}, "web-token").Code)

	// Viewers can't use the board; editors decide where ideas go.
	require.Equal(t, http.StatusForbidden, srv.getJSON(t, "/api/v1/idea-board?workspace_id=ws-1", "viewer-token").Code)

	// Deleting a column sends its ideas back to Unassigned; deleting an idea drops its placement.
	board(place(todo, "idea-3"))
	deleted := srv.deleteJSON(t, "/api/v1/idea-board/groups/"+doing+"?workspace_id=ws-1", "web-token")
	require.Less(t, deleted.Code, 300, deleted.Body.String())
	_, err = srv.db.ExecContext(ctx, `DELETE FROM scratchpad_items WHERE id = 'idea-3'`)
	require.NoError(t, err)
	got = board(srv.getJSON(t, "/api/v1/idea-board?workspace_id=ws-1", "web-token"))
	require.Len(t, got.Groups, 1)
	require.Empty(t, got.Placements)
}
