package handlers

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"
	"sort"
	"strings"
	"time"

	"github.com/openpost/backend/internal/models"
)

type mcpWorkspace struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Role      string `json:"role"`
	CreatedAt string `json:"created_at"`
}

func (h *MCPHandler) listWorkspaces(ctx context.Context, userID string) (any, *mcpError) {
	var rows []struct {
		models.Workspace `bun:",extend"`
		Role             string `bun:"role"`
	}
	query := h.db.NewSelect().
		Model(&rows).
		ColumnExpr("workspace.*").
		ColumnExpr("wm.role").
		Join("JOIN workspace_members AS wm ON wm.workspace_id = workspace.id").
		Where("wm.user_id = ? AND wm.status = ?", userID, models.WorkspaceMemberStatusActive)
	if workspaceID := mcpWorkspaceScopeFromContext(ctx); workspaceID != "" {
		query = query.Where("workspace.id = ?", workspaceID)
	}
	err := query.OrderExpr("workspace.created_at ASC").Scan(ctx)
	if err != nil && err != sql.ErrNoRows {
		return nil, &mcpError{Code: -32603, Message: "failed to list workspaces"}
	}

	workspaces := make([]mcpWorkspace, 0, len(rows))
	names := make([]string, 0, len(rows))
	for _, row := range rows {
		allowed, accessErr := workspaceReadAllowed(ctx, h.db, row.ID, userID)
		if accessErr != nil {
			return nil, &mcpError{Code: -32603, Message: "failed to check workspace access"}
		}
		if !allowed {
			continue
		}
		workspaces = append(workspaces, mcpWorkspace{
			ID:        row.ID,
			Name:      row.Name,
			Role:      row.Role,
			CreatedAt: row.CreatedAt.Format(time.RFC3339),
		})
		names = append(names, row.Name)
	}
	text := "No workspaces available."
	if len(names) > 0 {
		text = "Available workspaces: " + strings.Join(names, ", ")
	}

	return map[string]any{
		"content": []mcpContent{{
			Type: "text",
			Text: text,
		}},
		"structuredContent": map[string]any{
			"workspaces": workspaces,
		},
	}, nil
}

func (h *MCPHandler) listProviderCatalog(ctx context.Context) any {
	providers := applyProviderAvailabilityReadiness(
		ctx,
		h.readiness,
		providerAvailability(h.providerMapSnapshot(), h.dynamicMastodon),
	)
	available := make([]string, 0)
	needsConfiguration := make([]string, 0)
	planned := make([]string, 0)
	for _, provider := range providers {
		switch provider.Status {
		case providerStatusAvailable:
			available = append(available, provider.DisplayName)
		case providerStatusNeedsConfiguration:
			needsConfiguration = append(needsConfiguration, provider.DisplayName)
		case providerStatusPlanned:
			planned = append(planned, provider.DisplayName)
		default:
			needsConfiguration = append(needsConfiguration, provider.DisplayName+" ("+provider.Status+")")
		}
	}
	parts := []string{}
	if len(available) > 0 {
		parts = append(parts, "available: "+strings.Join(available, ", "))
	}
	if len(needsConfiguration) > 0 {
		parts = append(parts, "needs configuration: "+strings.Join(needsConfiguration, ", "))
	}
	if len(planned) > 0 {
		parts = append(parts, "planned: "+strings.Join(planned, ", "))
	}
	text := "Provider catalog is empty."
	if len(parts) > 0 {
		text = "Provider catalog: " + strings.Join(parts, "; ")
	}
	return map[string]any{
		"content": []mcpContent{{
			Type: "text",
			Text: text,
		}},
		"structuredContent": map[string]any{
			"providers": providers,
		},
	}
}

type mcpAccount struct {
	Alias           string `json:"alias,omitempty"`
	ID              string `json:"id"`
	Platform        string `json:"platform"`
	Slug            string `json:"slug"`
	AccountID       string `json:"account_id"`
	AccountUsername string `json:"account_username,omitempty"`
	DisplayName     string `json:"display_name,omitempty"`
	InstanceURL     string `json:"instance_url,omitempty"`
	NeedsReconnect  bool   `json:"needs_reconnect"`
}

func (h *MCPHandler) listAccounts(ctx context.Context, userID string, args map[string]any) (any, *mcpError) {
	var input struct {
		WorkspaceID string `json:"workspace_id"`
	}
	if err := decodeMCPArguments(args, &input); err != nil {
		return nil, &mcpError{Code: -32602, Message: "invalid list_accounts arguments"}
	}
	if rpcErr := h.ensureWorkspaceAccess(ctx, userID, input.WorkspaceID); rpcErr != nil {
		return nil, rpcErr
	}

	var rows []models.SocialAccount
	err := h.db.NewSelect().
		Model(&rows).
		Where("workspace_id = ?", input.WorkspaceID).
		Where("is_active = ?", true).
		OrderExpr("platform ASC, slug ASC").
		Scan(ctx)
	if err != nil && err != sql.ErrNoRows {
		return nil, &mcpError{Code: -32603, Message: "failed to list accounts"}
	}

	accounts := make([]mcpAccount, 0, len(rows))
	labels := make([]string, 0, len(rows))
	for _, row := range rows {
		accounts = append(accounts, mcpAccount{
			ID:              row.ID,
			Platform:        row.Platform,
			Slug:            row.Slug,
			Alias:           row.Alias,
			AccountID:       row.AccountID,
			AccountUsername: row.AccountUsername,
			DisplayName:     row.DisplayName,
			InstanceURL:     row.InstanceURL,
			NeedsReconnect:  needsReconnect(row),
		})
		label := row.Platform + ":" + row.Slug
		if needsReconnect(row) {
			label += " (needs reconnecting)"
		}
		labels = append(labels, label)
	}

	text := "No active social accounts connected."
	if len(labels) > 0 {
		text = "Active social accounts: " + strings.Join(labels, ", ")
	}
	return map[string]any{
		"content": []mcpContent{{
			Type: "text",
			Text: text,
		}},
		"structuredContent": map[string]any{
			"accounts": accounts,
		},
	}, nil
}

func (h *MCPHandler) loadMCPWorkspace(ctx context.Context, workspaceID string) (models.Workspace, *mcpError) {
	var workspace models.Workspace
	err := h.db.NewSelect().
		Model(&workspace).
		Where("id = ?", workspaceID).
		Scan(ctx)
	if err != nil {
		if err == sql.ErrNoRows {
			return workspace, &mcpError{Code: mcpCodeInvalidParams, Kind: problemNotFound, Message: "workspace not found"}
		}
		return workspace, &mcpError{Code: -32603, Message: "failed to load workspace"}
	}
	return workspace, nil
}

type mcpSlotSuggestion struct {
	WorkspaceID string                   `json:"workspace_id"`
	Timezone    string                   `json:"timezone"`
	SlotTime    string                   `json:"slot_time,omitempty"`
	SlotTimeUTC string                   `json:"slot_time_utc,omitempty"`
	Slot        *PostingScheduleResponse `json:"slot,omitempty"`
	Message     string                   `json:"message"`
}

type mcpSuggestNextSlotInput struct {
	WorkspaceID string `json:"workspace_id"`
	After       string `json:"after"`
	AccountID   string `json:"account_id"`
}

func (h *MCPHandler) suggestNextSlot(ctx context.Context, userID string, args map[string]any) (any, *mcpError) {
	var input mcpSuggestNextSlotInput
	if err := decodeMCPArguments(args, &input); err != nil {
		return nil, &mcpError{Code: -32602, Message: "invalid suggest_next_slot arguments"}
	}
	if rpcErr := h.ensureWorkspaceAccess(ctx, userID, input.WorkspaceID); rpcErr != nil {
		return nil, rpcErr
	}
	workspace, rpcErr := h.loadMCPWorkspace(ctx, input.WorkspaceID)
	if rpcErr != nil {
		return nil, rpcErr
	}

	loc, err := time.LoadLocation(workspace.Timezone)
	if err != nil {
		loc = time.UTC
		workspace.Timezone = "UTC"
	}
	now := time.Now().In(loc)
	if strings.TrimSpace(input.After) != "" {
		after, err := time.Parse(time.RFC3339, input.After)
		if err != nil {
			return nil, &mcpError{Code: -32602, Message: "after must be an RFC3339 timestamp"}
		}
		now = after.In(loc)
	}

	var (
		nextSlot     *models.PostingSchedule
		nextSlotTime time.Time
		suggested    bool
	)
	if input.AccountID != "" {
		if err := requireScheduleChannel(ctx, h.db, input.WorkspaceID, input.AccountID); err != nil {
			return nil, &mcpError{Code: -32602, Message: "account_id is not a connected account in this workspace"}
		}
		nextSlot, nextSlotTime, suggested, err = loadChannelNextSlot(ctx, h.db, input.WorkspaceID, input.AccountID, now, loc, workspace.RandomDelayMinutes, nil)
	} else {
		nextSlot, nextSlotTime, suggested, err = loadWorkspaceNextSlot(ctx, h.db, input.WorkspaceID, now, loc, workspace.RandomDelayMinutes)
	}
	if err != nil {
		return nil, &mcpError{Code: -32603, Message: err.Error()}
	}

	suggestion := mcpSlotSuggestion{
		WorkspaceID: input.WorkspaceID,
		Timezone:    workspace.Timezone,
		Message:     "No available slots found in the next month.",
	}
	if !nextSlotTime.IsZero() {
		suggestion.SlotTime = nextSlotTime.Format(time.RFC3339)
		suggestion.SlotTimeUTC = nextSlotTime.UTC().Format(time.RFC3339)
		if suggested {
			suggestion.Message = "Next suggested slot found."
		} else {
			suggestion.Message = "Next available slot found."
			if nextSlot != nil {
				slot := postingScheduleResponseFromModel(*nextSlot)
				suggestion.Slot = &slot
			}
		}
	}
	return mcpSlotToolResult(suggestion), nil
}

func (h *MCPHandler) providerReadiness(ctx context.Context, userID string, args map[string]any) (any, *mcpError) {
	var input struct {
		WorkspaceID string `json:"workspace_id"`
	}
	if err := decodeMCPArguments(args, &input); err != nil {
		return nil, &mcpError{Code: -32602, Message: "invalid get_provider_readiness arguments"}
	}
	if rpcErr := h.ensureWorkspaceAccess(ctx, userID, input.WorkspaceID); rpcErr != nil {
		return nil, rpcErr
	}
	handler := &ProviderReadinessHandler{db: h.db, providers: h.providerMapSnapshot(), readiness: h.readiness}
	accounts, err := handler.loadReadinessAccounts(ctx, input.WorkspaceID)
	if err != nil {
		return nil, &mcpError{Code: -32603, Message: "failed to load connected accounts"}
	}
	providers := make([]ProviderReadinessItem, 0, len(readinessProviders()))
	for _, provider := range readinessProviders() {
		providers = append(providers, handler.buildProviderReadiness(ctx, provider, accounts[provider]))
	}
	return map[string]any{
		"content": []mcpContent{{Type: "text", Text: fmt.Sprintf("Loaded provider readiness for %d providers.", len(providers))}},
		"structuredContent": map[string]any{
			"providers": providers,
		},
	}, nil
}

// dashboardLink builds a dashboard URL agents can hand to users so people see
// visualizations themselves. It is a pure URL builder from the configured app
// origin: the only state it reads is the workspace access check.
func (h *MCPHandler) dashboardLink(ctx context.Context, userID string, args map[string]any) (any, *mcpError) {
	var input struct {
		WorkspaceID string `json:"workspace_id"`
		Kind        string `json:"kind"`
		ID          string `json:"id"`
	}
	if err := decodeMCPArguments(args, &input); err != nil {
		return nil, &mcpError{Code: -32602, Message: "invalid get_dashboard_link arguments"}
	}
	if rpcErr := h.ensureWorkspaceAccess(ctx, userID, input.WorkspaceID); rpcErr != nil {
		return nil, rpcErr
	}
	origin := strings.TrimRight(strings.TrimSpace(h.publicURL), "/")
	if origin == "" {
		return nil, &mcpError{Code: -32603, Message: "dashboard links require a configured app origin"}
	}
	var path string
	switch kind := strings.TrimSpace(input.Kind); kind {
	case "post":
		id := strings.TrimSpace(input.ID)
		if id == "" {
			return nil, &mcpError{Code: -32602, Message: "id is required for post dashboard links"}
		}
		path = "/publications/" + url.PathEscape(id)
	case "media":
		path = "/media"
	case "account":
		path = "/settings?tab=channels"
	case "calendar":
		path = "/calendar"
	default:
		return nil, &mcpError{Code: -32602, Message: "kind must be one of post, media, account, or calendar"}
	}
	link := origin + path
	return map[string]any{
		"content": []mcpContent{{Type: "text", Text: fmt.Sprintf("Dashboard link for %s: %s", strings.TrimSpace(input.Kind), link)}},
		"structuredContent": map[string]any{
			"url":          link,
			"kind":         strings.TrimSpace(input.Kind),
			"workspace_id": strings.TrimSpace(input.WorkspaceID),
		},
	}, nil
}

type mcpDocEntry struct {
	Title    string
	Path     string
	Snippet  string
	Keywords string
}

// mcpDocRegistry is a curated offline index over the public docs. It stays
// static so search_docs answers when the docs cannot be read; paths resolve
// under /docs on the docs origin. TestMCPDocRegistryPathsExist keeps every path on a
// published page, so update an entry whenever its page moves.
var mcpDocRegistry = []mcpDocEntry{
	{Title: "AI assistants", Path: "/docs/mcp", Snippet: "Pick a chat or coding assistant and connect it to PostMovo over MCP.", Keywords: "mcp setup connect assistant install agent choose compare devin antigravity opencode openclaw hermes cline kilo zed junie jetbrains kiro warp amp droid factory goose qwen mistral vibe manus raycast lm studio"},
	{Title: "Connect with MCP", Path: "/docs/mcp/mcp-guide", Snippet: "Choose the direct or compact endpoint, sign in, pick a scope, and verify access.", Keywords: "mcp endpoint direct compact code mode oauth token sign in connect"},
	{Title: "MCP scopes and safety", Path: "/docs/mcp/mcp-guide#choose-a-scope", Snippet: "mcp:read versus mcp:full, workspace-bound tokens, and stopping before publish.", Keywords: "mcp scopes permissions safety approval mcp:read mcp:full destructive review"},
	{Title: "Use the local MCP bridge", Path: "/docs/mcp/mcp-guide#use-the-local-bridge", Snippet: "Run the postmovo-mcp bridge for a desktop client that only starts local commands.", Keywords: "mcp local stdio proxy bridge postmovo-mcp desktop command profile"},
	{Title: "MCP tool reference", Path: "/docs/mcp/mcp-guide/tool-reference", Snippet: "Every MCP tool, what it does, and whether it needs read or full access.", Keywords: "mcp tools reference list operations catalog arguments schema"},
	{Title: "Media through MCP", Path: "/docs/mcp/mcp-guide/media", Snippet: "Reuse workspace media or upload a public URL or a local file for a post.", Keywords: "mcp media upload image video url local picker attach"},
	{Title: "MCP tasks and troubleshooting", Path: "/docs/mcp/mcp-guide/use-cases", Snippet: "Example prompts for reviews, drafts and scheduling, and fixes for failed connections.", Keywords: "mcp use cases tasks examples prompts draft schedule troubleshooting"},
	{Title: "PostMovo skill", Path: "/docs/mcp/skills", Snippet: "Install the PostMovo skill and CLI so an agent can work from the terminal.", Keywords: "skills skill install cli terminal agent postmovo cli"},
	{Title: "ChatGPT setup", Path: "/docs/mcp/chatgpt", Snippet: "Connect ChatGPT to PostMovo with the scheduler widget.", Keywords: "chatgpt setup openai apps widget connector"},
	{Title: "Claude setup", Path: "/docs/mcp/claude", Snippet: "Connect Claude in the browser or in Claude Desktop through a custom connector.", Keywords: "claude setup anthropic connector web desktop mcp server config"},
	{Title: "Claude Code setup", Path: "/docs/mcp/claude-code", Snippet: "Use PostMovo from Claude Code sessions.", Keywords: "claude code cli setup terminal"},
	{Title: "Codex setup", Path: "/docs/mcp/codex", Snippet: "Use PostMovo from Codex.", Keywords: "codex setup openai cli"},
	{Title: "Cursor setup", Path: "/docs/mcp/cursor", Snippet: "Add PostMovo to Cursor's MCP configuration.", Keywords: "cursor setup ide mcp config"},
	{Title: "VS Code setup", Path: "/docs/mcp/vs-code", Snippet: "Add PostMovo to VS Code's MCP support.", Keywords: "vs code vscode setup ide"},
	{Title: "GitHub Copilot setup", Path: "/docs/mcp/github-copilot", Snippet: "Use PostMovo from GitHub Copilot.", Keywords: "github copilot setup ide"},
	{Title: "Gemini CLI setup", Path: "/docs/mcp/gemini-cli", Snippet: "Use PostMovo from Gemini CLI.", Keywords: "gemini cli setup google terminal"},
	{Title: "Grok setup", Path: "/docs/mcp/grok", Snippet: "Connect Grok to PostMovo.", Keywords: "grok xai setup connector"},
	{Title: "Perplexity setup", Path: "/docs/mcp/perplexity", Snippet: "Use PostMovo from Perplexity.", Keywords: "perplexity setup search assistant"},
	{Title: "Schedule your first social media post", Path: "/docs/guides/quickstart", Snippet: "Sign up, connect a channel and add a post to its queue.", Keywords: "quickstart start first post publish begin onboard connect"},
	{Title: "Write a post for several channels", Path: "/docs/guides/publishing", Snippet: "Write once, give each channel its own version, then queue it, publish it now or pick a time.", Keywords: "publishing publish compose create post draft versions variants threads polls validate destinations"},
	{Title: "Set a posting schedule per channel", Path: "/docs/guides/scheduling", Snippet: "Give each channel its own posting times and time zone, and pause a queue.", Keywords: "scheduling schedule queue slots posting times timing time zone pause batch"},
	{Title: "Find drafts, queued and sent posts", Path: "/docs/guides/posts", Snippet: "Filter and search posts, read the result on each channel, retry or delete.", Keywords: "posts list delivery failed retry status drafts published delete"},
	{Title: "Plan a social media content calendar", Path: "/docs/guides/calendar", Snippet: "See posts by week or month and drag one to another day or time.", Keywords: "calendar week month plan drag reschedule"},
	{Title: "Save ideas, tags and templates", Path: "/docs/guides/ideas", Snippet: "Collect ideas on a board, label them with tags, start from a template and follow feeds.", Keywords: "ideas board tags templates feeds rss drafts"},
	{Title: "Connect and manage channels", Path: "/docs/guides/accounts", Snippet: "Connect social networks, see which are open today, reconnect, pause or disconnect a channel.", Keywords: "accounts channels connect social destinations platforms oauth reconnect groups"},
	{Title: "Reply to comments in one inbox", Path: "/docs/guides/inbox", Snippet: "Read comments and mentions from every channel, reply, reuse saved replies and mark what is answered.", Keywords: "inbox comments replies mentions saved replies moderation engagement"},
	{Title: "Read your analytics and export a report", Path: "/docs/guides/analytics", Snippet: "See views, engagement and followers per post and channel, and export a report.", Keywords: "analytics metrics engagement views followers reach impressions performance report export"},
	{Title: "Reuse uploads from the media library", Path: "/docs/guides/media-library", Snippet: "Upload once, find files by name or tag, and attach them to any post.", Keywords: "media upload image video library attach organize"},
	{Title: "Media limits", Path: "/docs/guides/media-limits", Snippet: "File types, sizes, durations and attachment counts per network.", Keywords: "media limits size duration format attachment count bytes"},
	{Title: "Track link clicks", Path: "/docs/guides/tracked-links", Snippet: "Shorten the URLs in posts, count the visits and make a QR code.", Keywords: "links tracked short url clicks qr code utm"},
	{Title: "Run several brands with workspaces", Path: "/docs/guides/workspaces", Snippet: "Keep each brand or client in its own workspace.", Keywords: "workspaces brands clients create switch delete separation"},
	{Title: "Invite team members and set access levels", Path: "/docs/guides/team", Snippet: "Invite people as Admin, Editor, Approver or Viewer and change access later.", Keywords: "team members roles invites access admin editor approver viewer"},
	{Title: "Set up a social media approval workflow", Path: "/docs/guides/approvals", Snippet: "Send posts to an approver, approve them or request changes.", Keywords: "approvals approve review client request changes workflow"},
	{Title: "Choose your notifications", Path: "/docs/guides/notifications", Snippet: "Choose which events reach you in the app or by email, and set a daily digest.", Keywords: "notifications email alerts digest"},
	{Title: "Plans, the free trial and billing", Path: "/docs/guides/billing", Snippet: "What each plan includes, how the free trial works and where to change your plan.", Keywords: "plans billing trial price essentials team agency payment card cancel"},
	{Title: "Connect an AI assistant", Path: "/docs/guides/ai-assistant", Snippet: "Let Claude, ChatGPT or another assistant draft, schedule and report on posts.", Keywords: "ai assistant claude chatgpt mcp connect access"},
	{Title: "Find a setting", Path: "/docs/guides/settings", Snippet: "Where each setting lives, from profile and security to time zone, billing and logs.", Keywords: "settings profile security passkeys 2fa appearance light dark plan billing"},
	{Title: "Troubleshooting", Path: "/docs/guides/troubleshooting", Snippet: "Fix failed posts, disconnected channels, and validation errors.", Keywords: "troubleshooting failed error fix retry validation disconnect"},
	{Title: "Developers overview", Path: "/docs/automate", Snippet: "Choose the SDK, HTTP API, CLI, or n8n to automate PostMovo.", Keywords: "automate automation developers api cli sdk n8n program code"},
	{Title: "HTTP API", Path: "/docs/automate/api", Snippet: "Create an API key and make your first request.", Keywords: "api rest http openapi key tokens authentication"},
	{Title: "API reference", Path: "/docs/api-reference", Snippet: "Every HTTP operation with its request and response.", Keywords: "api reference endpoints openapi operations"},
	{Title: "TypeScript SDK", Path: "/docs/automate/sdk", Snippet: "Install the SDK and make an authenticated request.", Keywords: "sdk typescript javascript node bun client"},
	{Title: "SDK resources", Path: "/docs/automate/sdk/resources", Snippet: "Every SDK resource, method, and type.", Keywords: "sdk resources methods types reference"},
	{Title: "CLI overview", Path: "/docs/automate/cli", Snippet: "Install the PostMovo CLI, sign in, and choose a workspace.", Keywords: "cli terminal scripts command line install login"},
	{Title: "CLI command reference", Path: "/docs/automate/cli/reference", Snippet: "Every postmovo command and flag.", Keywords: "cli reference commands flags options"},
	{Title: "n8n overview", Path: "/docs/automate/n8n", Snippet: "Install the PostMovo n8n node and test its credentials.", Keywords: "n8n workflow automation nodes community"},
}

type mcpDocHit struct {
	index int
	score int
}

func (h *MCPHandler) searchDocs(ctx context.Context, args map[string]any) (any, *mcpError) {
	var input struct {
		Query string `json:"query"`
		Limit int    `json:"limit"`
	}
	if err := decodeMCPArguments(args, &input); err != nil {
		return nil, &mcpError{Code: -32602, Message: "invalid search_docs arguments"}
	}
	input.Query = strings.TrimSpace(input.Query)
	if input.Query == "" {
		return nil, &mcpError{Code: -32602, Message: "query is required"}
	}
	limit := input.Limit
	if limit == 0 {
		limit = 5
	}
	if limit < 1 || limit > 10 {
		return nil, &mcpError{Code: -32602, Message: "limit must be between 1 and 10"}
	}
	terms := mcpSearchTerms(strings.ToLower(input.Query))
	if h.docs != nil {
		if results := h.docs.search(ctx, terms, limit); len(results) > 0 {
			return map[string]any{
				"content":           []mcpContent{{Type: "text", Text: fmt.Sprintf("Found %d section(s) for %q.", len(results), input.Query)}},
				"structuredContent": map[string]any{"results": results},
			}, nil
		}
	}
	hits := make([]mcpDocHit, 0, limit)
	for index, entry := range mcpDocRegistry {
		if !postmovoDocPublished(entry.Path) {
			continue
		}
		score := mcpDocScore(terms, entry)
		if score > 0 {
			hits = append(hits, mcpDocHit{index: index, score: score})
		}
	}
	sort.SliceStable(hits, func(i, j int) bool {
		if hits[i].score == hits[j].score {
			return hits[i].index < hits[j].index
		}
		return hits[i].score > hits[j].score
	})
	if len(hits) > limit {
		hits = hits[:limit]
	}
	results := make([]map[string]any, 0, len(hits))
	for _, hit := range hits {
		entry := mcpDocRegistry[hit.index]
		results = append(results, map[string]any{
			"title": entry.Title, "path": entry.Path, "snippet": entry.Snippet,
		})
	}
	message := fmt.Sprintf("Found %d doc(s) for %q. Resolve paths under /docs on the app origin.", len(results), input.Query)
	if len(results) == 0 {
		message = fmt.Sprintf("No docs matched %q. Try a broader topic such as 'schedule', 'accounts', or 'api'.", input.Query)
	}
	return map[string]any{
		"content": []mcpContent{{Type: "text", Text: message}},
		"structuredContent": map[string]any{
			"results": results,
		},
	}, nil
}

func mcpDocScore(terms []string, entry mcpDocEntry) int {
	title := strings.ToLower(entry.Title)
	path := strings.ToLower(entry.Path)
	snippet := strings.ToLower(entry.Snippet)
	keywords := strings.ToLower(entry.Keywords)
	score := 0
	for _, term := range terms {
		switch {
		case strings.Contains(title, term):
			score += 3
		case strings.Contains(keywords, term):
			score += 2
		case strings.Contains(snippet, term), strings.Contains(path, term):
			score++
		}
	}
	return score
}

func mcpSlotToolResult(suggestion mcpSlotSuggestion) map[string]any {
	return map[string]any{
		"content": []mcpContent{{
			Type: "text",
			Text: suggestion.Message,
		}},
		"structuredContent": map[string]any{
			"suggestion": suggestion,
		},
	}
}
