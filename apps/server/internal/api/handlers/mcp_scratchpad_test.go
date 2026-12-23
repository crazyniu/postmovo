package handlers

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/voiceprofiles"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/bun"
)

func TestMCPFindDraftByText(t *testing.T) {
	t.Parallel()
	srv := newMCPTestServer(t)
	for _, text := range []string{"Relaunch the export flow", "Shipping previews"} {
		mcpRequireToolSuccess(t, srv, "add", "create_post", map[string]any{"workspace_id": "ws-1", "content_profile": "short_text", "source_text": text})
	}
	page := mcpStructuredContent(t, mcpCallToolResult(t, srv, "find", "list_posts", map[string]any{"workspace_id": "ws-1", "status": "draft", "search": "export"}))
	require.Len(t, page["posts"], 1)
	found := page["posts"].([]any)[0].(map[string]any)
	require.Equal(t, "Relaunch the export flow", found["source_text"])
	linked := mcpStructuredContent(t, mcpCallToolResult(t, srv, "link", "link_scratchpad_draft", map[string]any{"workspace_id": "ws-1", "post_id": found["id"], "planned_date": "2027-01-08"}))
	require.Equal(t, found["id"], linked["publication_id"])
	require.Equal(t, "2027-01-08", linked["planned_date"])
}

func TestMCPScratchpadWritingAndPlanning(t *testing.T) {
	t.Parallel()
	srv := newMCPTestServer(t)
	srv.handler.auth = mcpScopeAuthenticator{
		"read":  {UserID: "user-1", WorkspaceID: "ws-1", Scope: "mcp:read"},
		"full":  {UserID: "user-1", WorkspaceID: "ws-1", Scope: "mcp:full"},
		"other": {UserID: "user-1", WorkspaceID: "ws-2", Scope: "mcp:full"},
	}
	call := func(token, name string, args map[string]any) map[string]any {
		t.Helper()
		return mcpCallOperation(t, srv, token, name, name, args)
	}
	ok := func(token, name string, args map[string]any) map[string]any {
		t.Helper()
		return mcpStructuredContent(t, call(token, name, args))
	}
	_, err := srv.db.NewUpdate().Model((*models.SocialAccount)(nil)).Set("is_active = ?", true).Where("id = ?", "account-inactive").Exec(t.Context())
	require.NoError(t, err)
	base := seedVoiceProfile(t, srv.db, "ws-1", "Studio", true, voiceprofiles.Definition{})
	writer := seedVoiceProfile(t, srv.db, "ws-1", "Founder", false, voiceprofiles.Definition{
		Examples:         []voiceprofiles.Example{{Text: "We shipped in a day."}},
		Corrections:      []voiceprofiles.Correction{{Original: "flawless", Preferred: "works"}},
		InterviewAnswers: []voiceprofiles.InterviewAnswer{{Question: "Salary?", Answer: "private-answer"}},
	})
	_, err = srv.db.NewInsert().Model(&map[string]any{"social_account_id": "account-1", "workspace_id": "ws-1", "voice_profile_id": writer}).
		Table("voice_profile_account_assignments").Exec(t.Context())
	require.NoError(t, err)
	saved := ok("full", "create_scratchpad_item", map[string]any{"workspace_id": "ws-1", "source_url": "https://unavailable.invalid/post", "source_author": "Avery", "source_excerpt": "We have 40 customers."})
	work := ok("full", "create_scratchpad_item", map[string]any{"workspace_id": "ws-1", "text": "Exports now take 3 seconds.", "reference_ids": []any{saved["id"]}})
	brief := ok("read", "query_operation", map[string]any{"operation": "get_writing_context", "arguments": map[string]any{"workspace_id": "ws-1", "item_id": work["id"], "account_ids": []string{"account-1", "account-inactive"}}})
	require.Equal(t, "Exports now take 3 seconds.", brief["author_notes"])
	require.Len(t, brief["inspiration"], 1)
	require.Equal(t, "We have 40 customers.", brief["inspiration"].([]any)[0].(map[string]any)["source_excerpt"])
	require.Len(t, brief["voices"], 2)
	profiles := brief["voices"].([]any)
	require.Equal(t, writer, profiles[0].(map[string]any)["id"])
	require.Equal(t, base, profiles[1].(map[string]any)["id"])
	def := profiles[0].(map[string]any)["definition"].(map[string]any)
	require.Len(t, def["examples"], 1)
	require.Len(t, def["corrections"], 1)
	require.NotContains(t, def, "interview_answers")
	noAccounts := ok("read", "get_writing_context", map[string]any{"workspace_id": "ws-1", "item_id": saved["id"]})
	require.Len(t, noAccounts["gaps"], 1)
	require.Len(t, noAccounts["voices"], 1)
	override := ok("read", "get_writing_context", map[string]any{"workspace_id": "ws-1", "account_ids": []string{"account-1"}, "voice_profile_id": base})
	require.Len(t, override["voices"], 1)
	require.Equal(t, base, override["voices"].([]any)[0].(map[string]any)["id"])
	update := map[string]any{"workspace_id": "ws-1", "item_id": work["id"], "expected_revision": work["revision"], "draft_text": "Export in three seconds."}
	code, _ := mcpToolFailure(t, call("read", "update_scratchpad_item", update))
	require.Equal(t, mcpToolErrorInsufficientScope, code)
	edited := ok("full", "update_scratchpad_item", update)
	require.Equal(t, work["text"], edited["text"])
	require.Equal(t, work["reference_ids"], edited["reference_ids"])
	mcpToolFailure(t, call("full", "update_scratchpad_item", update))
	ok("full", "plan_scratchpad", map[string]any{"workspace_id": "ws-1", "items": []any{map[string]any{"id": work["id"], "expected_revision": edited["revision"], "planned_date": "2027-01-06"}}})
	week := ok("read", "list_scratchpad", map[string]any{"workspace_id": "ws-1", "search": "Exports", "planned_from": "2027-01-04", "planned_to": "2027-01-10"})
	require.Len(t, week["items"], 1)
	got := ok("read", "get_scratchpad_item", map[string]any{"workspace_id": "ws-1", "item_id": work["id"]})
	require.Equal(t, "2027-01-06", got["planned_date"])
	code, _ = mcpToolFailure(t, call("other", "get_writing_context", map[string]any{"workspace_id": "ws-1", "item_id": work["id"]}))
	require.Equal(t, problemWorkspaceOutsideScope, code)
	mcpToolFailure(t, call("other", "get_writing_context", map[string]any{"workspace_id": "ws-2", "reference_ids": []any{saved["id"]}}))
	count, err := srv.db.NewSelect().Model((*models.Publication)(nil)).Count(t.Context())
	require.NoError(t, err)
	require.Zero(t, count)
	draft := ok("full", "create_scratchpad_draft", map[string]any{"workspace_id": "ws-1", "item_id": work["id"], "expected_revision": got["revision"]})
	require.NotEmpty(t, draft["publication_id"])
	post := ok("read", "get_post", map[string]any{"post_id": draft["publication_id"]})["post"].(map[string]any)
	require.Equal(t, "Export in three seconds.", post["source_text"])
	require.Equal(t, "draft", post["status"])
	require.Empty(t, post["scheduled_at"])
	_, err = srv.db.NewUpdate().Model((*models.WorkspaceMember)(nil)).Set("role = ?", models.WorkspaceRoleViewer).Where("workspace_id = ? AND user_id = ?", "ws-1", "user-1").Exec(t.Context())
	require.NoError(t, err)
	_, message := mcpToolFailure(t, call("read", "get_writing_context", map[string]any{"workspace_id": "ws-1", "item_id": work["id"]}))
	require.Contains(t, message, "edit access")
}

// seedVoiceProfile stores a voice as earlier versions of the app saved it.
func seedVoiceProfile(t *testing.T, db *bun.DB, workspaceID, name string, isDefault bool, definition voiceprofiles.Definition) string {
	t.Helper()
	stored, err := json.Marshal(definition)
	require.NoError(t, err)
	id := "voice-" + strings.ToLower(name)
	_, err = db.NewInsert().Model(&map[string]any{
		"id": id, "workspace_id": workspaceID, "name": name, "normalized_name": strings.ToLower(name), "is_default": isDefault,
		"revision": 1, "schema_version": voiceprofiles.DefinitionSchemaVersion, "definition_json": string(stored), "created_by_id": "user-1",
	}).Table("voice_profiles").Exec(t.Context())
	require.NoError(t, err)
	return id
}
