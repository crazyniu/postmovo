package handlers

import (
	"context"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"sync"

	"github.com/danielgtaylor/huma/v2"
	"github.com/uptrace/bun"

	"github.com/openpost/backend/internal/api/middleware"
	"github.com/openpost/backend/internal/models"
)

// PostMovo hides the feature areas listed in OPENPOST_ADMIN_ONLY_FEATURES
// from everyone except the instance admin. Hiding them in the navigation is
// not enough, so this file also closes their REST operations and MCP tools.
// To a customer a hidden feature looks absent: REST answers 404 and MCP
// neither lists nor runs its tools.

// adminOnlyRoute is one REST surface of a feature area. path is an OpenAPI
// path template compared segment by segment, where any {parameter} matches
// any other; a rule covers the path and everything below it unless exact.
type adminOnlyRoute struct {
	feature string
	path    string
	exact   bool
	// writes limits the rule to state-changing methods; reads limits it to GET.
	writes bool
	reads  bool
}

var adminOnlyRoutes = []adminOnlyRoute{
	{feature: "studio", path: "/image-editor"},
	{feature: "studio", path: "/video-projects"},
	{feature: "studio", path: "/video-project-summaries"},
	{feature: "studio", path: "/editor-agent"},
	{feature: "studio", path: "/prompts"},
	{feature: "studio", path: "/voice-profiles"},
	{feature: "studio", path: "/voice-profile-assignments"},
	{feature: "studio", path: "/repurpose-suggestions"},
	{feature: "brand_kit", path: "/image-editor/brand-kit"},
	{feature: "brand_kit", path: "/image-editor/effect-presets"},
	{feature: "automations", path: "/workflows"},
	{feature: "automations", path: "/workflow-connections"},
	{feature: "automations", path: "/workflow-runs"},
	{feature: "automations", path: "/workflow-run-summaries"},
	{feature: "automations", path: "/workflow-sources"},
	{feature: "automations", path: "/repost-automation"},
	{feature: "automations", path: "/repost-account-grants"},
	{feature: "messages", path: "/messages"},
	{feature: "messages", path: "/accounts/x/messaging"},
	{feature: "messages", path: "/accounts/{}/messaging"},
	{feature: "grow", path: "/growth"},
	{feature: "links", path: "/workspaces/{}/links"},
	{feature: "creative_tools", path: "/memes"},
	{feature: "creative_tools", path: "/stock-media"},
	{feature: "creative_tools", path: "/image-generations"},
	{feature: "creative_tools", path: "/screenshot-templates"},
	{feature: "creative_tools", path: "/publications/preview-text-card"},
	// The app resolves its own theme through the remaining theme reads, so
	// only the catalog and its management close.
	{feature: "themes", path: "/themes", writes: true},
	{feature: "themes", path: "/themes", exact: true, reads: true},
	{feature: "themes", path: "/themes/{}", reads: true},
	{feature: "themes", path: "/theme-assets", writes: true},
	{feature: "themes", path: "/theme-assets", exact: true, reads: true},
	{feature: "themes", path: "/theme-assignments", writes: true},
	{feature: "themes", path: "/theme-settings", writes: true},
	// The shell reads the workspace's branding; only changing it closes.
	{feature: "app_branding", path: "/app-branding", writes: true},
	{feature: "sso", path: "/organizations/{}/sso-domains"},
	{feature: "sso", path: "/organizations/{}/sso-policy"},
	{feature: "audit_log", path: "/organizations/{}/audit-events"},
	{feature: "audit_log", path: "/organizations/{}/identity-audit-events"},
	{feature: "audit_log", path: "/workspaces/{}/access-audit"},
	{feature: "public_profiles", path: "/public/profiles"},
}

// adminOnlyMCPTools maps MCP operation names to their feature area.
var adminOnlyMCPTools = sync.OnceValue(func() map[string]string {
	tools := map[string]string{"preview_text_card": "creative_tools"}
	for _, name := range []string{
		"editor_sessions", "editor_reference", "editor_context", "editor_reveal",
		"timeline_inspect", "item_inspect", "transcript_inspect",
		"project_list", "project_create", "project_open", "image_inspect",
		"media_library", "media_analyze", "media_analysis_status", "media_analysis_cancel",
		"media_search", "media_inspect", "media_frame", "media_storyboard",
		"scene_analyze", "scene_analysis_status", "scene_analysis_cancel", "scene_search", "scene_inspect",
		"preview_render", "preview_audio", "video_edit", "image_edit",
		"export_preflight", "export_start", "export_status", "export_cancel",
		"editor_work_status", "editor_work_cancel",
		"editor_history_inspect", "editor_history_undo", "editor_history_redo",
		"library_search", "library_inspect", "library_apply", "library_save",
		"style_capture", "style_preview", "style_list", "style_inspect", "style_save", "style_archive",
		"preferences_get", "preferences_set", "preferences_remove",
	} {
		tools[name] = "studio"
	}
	for _, operation := range mcpTrackedLinkTools() {
		if name, ok := operation.Descriptor["name"].(string); ok {
			tools[name] = "links"
		}
	}
	return tools
})

// isInstanceAdmin reports whether the user administers this instance. An
// empty user ID is an anonymous caller.
func isInstanceAdmin(ctx context.Context, db *bun.DB, userID string) (bool, error) {
	if userID == "" {
		return false, nil
	}
	var isAdmin bool
	err := db.NewSelect().
		Model((*models.User)(nil)).
		Column("is_admin").
		Where("id = ?", userID).
		Scan(ctx, &isAdmin)
	return isAdmin, err
}

// InstallAdminOnlyFeatureGate closes the REST operations of admin-only
// feature areas to everyone but the instance admin. Call it before
// registering operations: it hooks each one as it is added and runs after the
// operation's own authentication.
func InstallAdminOnlyFeatureGate(api huma.API, db *bun.DB, adminOnlyFeatures []string) {
	if len(adminOnlyFeatures) == 0 {
		return
	}
	features := slices.Clone(adminOnlyFeatures)
	oapi := api.OpenAPI()
	oapi.OnAddOperation = append(oapi.OnAddOperation, func(_ *huma.OpenAPI, op *huma.Operation) {
		if !adminOnlyOperation(features, op.Method, op.Path) {
			return
		}
		op.Middlewares = append(op.Middlewares, func(ctx huma.Context, next func(huma.Context)) {
			isAdmin, err := isInstanceAdmin(ctx.Context(), db, middleware.GetUserID(ctx.Context()))
			if err != nil {
				_ = huma.WriteErr(api, ctx, http.StatusInternalServerError, "failed to load user")
				return
			}
			if !isAdmin {
				_ = huma.WriteErr(api, ctx, http.StatusNotFound, "Not Found")
				return
			}
			next(ctx)
		})
	})
}

func adminOnlyOperation(features []string, method, path string) bool {
	segments := templateSegments(path)
	for _, route := range adminOnlyRoutes {
		if !slices.Contains(features, route.feature) {
			continue
		}
		if route.writes && method == http.MethodGet || route.reads && method != http.MethodGet {
			continue
		}
		prefix := templateSegments(route.path)
		if len(segments) < len(prefix) || route.exact && len(segments) != len(prefix) {
			continue
		}
		if slices.Equal(segments[:len(prefix)], prefix) {
			return true
		}
	}
	return false
}

func templateSegments(path string) []string {
	segments := strings.Split(strings.Trim(path, "/"), "/")
	for i, segment := range segments {
		if strings.HasPrefix(segment, "{") && strings.HasSuffix(segment, "}") {
			segments[i] = "{}"
		}
	}
	return segments
}

// SetAdminOnlyFeatures hides the MCP tools of these feature areas from
// everyone but the instance admin.
func (h *MCPHandler) SetAdminOnlyFeatures(features []string) {
	h.adminOnlyFeatures = slices.Clone(features)
}

type mcpHiddenToolsKey struct{}

// contextWithMCPHiddenTools records which MCP operations the caller may not
// see, so listing, search and calls agree for the whole request.
func (h *MCPHandler) contextWithMCPHiddenTools(ctx context.Context, userID string) (context.Context, *mcpError) {
	if len(h.adminOnlyFeatures) == 0 {
		return ctx, nil
	}
	isAdmin, err := isInstanceAdmin(ctx, h.db, userID)
	if err != nil {
		return ctx, &mcpError{Code: -32603, Message: "failed to load user"}
	}
	if isAdmin {
		return ctx, nil
	}
	hidden := map[string]bool{}
	for name, feature := range adminOnlyMCPTools() {
		if slices.Contains(h.adminOnlyFeatures, feature) {
			hidden[name] = true
		}
	}
	return context.WithValue(ctx, mcpHiddenToolsKey{}, hidden), nil
}

func mcpToolHidden(ctx context.Context, name string) bool {
	hidden, _ := ctx.Value(mcpHiddenToolsKey{}).(map[string]bool)
	return hidden[strings.TrimSpace(name)]
}

func mcpWithoutHiddenTools(ctx context.Context, tools []map[string]any) []map[string]any {
	visible := make([]map[string]any, 0, len(tools))
	for _, tool := range tools {
		if name, _ := tool["name"].(string); !mcpToolHidden(ctx, name) {
			visible = append(visible, tool)
		}
	}
	return visible
}

// mcpHiddenToolError answers a call to a hidden tool exactly as a call to a
// tool that does not exist.
func mcpHiddenToolError(name string) *mcpError {
	return &mcpError{Code: -32602, Message: fmt.Sprintf("unknown tool %q; call %s to discover supported operations", name, mcpToolSearch)}
}
