package handlers

import (
	"context"
	"sync"

	"github.com/danielgtaylor/huma/v2"
)

// PostMovo's own MCP tools: analytics, channel connection and settings, posting
// times, approvals, tags, templates, saved texts, feeds, the ideas board,
// direct uploads and deleting from a network. They call the REST handlers, so
// permissions, limits and validation have one owner.

// mcpPostMovoTool is one tool with its answer's schema.
type mcpPostMovoTool struct {
	name, title, description string
	status                   mcpToolStatus
	mode                     mcpOperationMode
	openWorld                bool
	properties               map[string]any
	required                 []string
	output                   func() map[string]any
	run                      func(h *MCPHandler, ctx context.Context, args map[string]any) (body any, message string, err error)
}

func mcpPostMovoTools() []mcpPostMovoTool {
	tools := []mcpPostMovoTool{mcpAnalyticsTool(), mcpNetworkDeletionTool()}
	tools = append(tools, mcpConnectLinkTools()...)
	tools = append(tools, mcpTagTools()...)
	tools = append(tools, mcpPostTemplateTools()...)
	tools = append(tools, mcpIdeaBoardTools()...)
	tools = append(tools, mcpUploadTools()...)
	tools = append(tools, mcpChannelSettingsTools()...)
	tools = append(tools, mcpNetworkActionTools()...)
	tools = append(tools, mcpPostingTimeTools()...)
	tools = append(tools, mcpApprovalTools()...)
	tools = append(tools, mcpSavedTextTools()...)
	tools = append(tools, mcpFeedTools()...)
	return append(tools, mcpRefreshTools()...)
}

// mcpPostMovoToolIndex is read for every tool of every listing, so it is built
// once. The descriptors are built fresh: their maps are written to.
var mcpPostMovoToolIndex = sync.OnceValue(func() map[string]mcpPostMovoTool {
	index := map[string]mcpPostMovoTool{}
	for _, tool := range mcpPostMovoTools() {
		index[tool.name] = tool
	}
	return index
})

func mcpPostMovoToolNamed(name string) (mcpPostMovoTool, bool) {
	tool, ok := mcpPostMovoToolIndex()[name]
	return tool, ok
}

func mcpPostMovoOperations() []mcpOperationDefinition {
	tools := mcpPostMovoTools()
	operations := make([]mcpOperationDefinition, 0, len(tools))
	for _, tool := range tools {
		tool.properties["workspace_id"] = map[string]any{"type": "string", "description": "Workspace ID returned by list_workspaces."}
		operations = append(operations, mcpOperationDescriptor(map[string]any{
			"name": tool.name, "title": tool.title, "description": tool.description,
			"inputSchema": map[string]any{
				"type": "object", "properties": tool.properties,
				"required": append([]string{"workspace_id"}, tool.required...), "additionalProperties": false,
			},
		}, tool.mode, false, tool.openWorld))
	}
	return operations
}

func (h *MCPHandler) callPostMovoTool(ctx context.Context, userID string, tool mcpPostMovoTool, args map[string]any) (any, *mcpError) {
	if err := h.ensureWorkspaceAccess(ctx, userID, workspaceIDFromMCPArguments(args)); err != nil {
		return nil, err
	}
	body, message, err := tool.run(h, ctx, args)
	if err != nil {
		return nil, mcpErrorFromProblem(err)
	}
	return map[string]any{"content": []mcpContent{{Type: "text", Text: message}}, "structuredContent": body}, nil
}

func mcpToolInput[T any](args map[string]any) (T, error) {
	var input T
	if err := decodeMCPArguments(args, &input); err != nil {
		return input, huma.Error400BadRequest("the arguments do not match the tool's schema")
	}
	return input, nil
}

func mcpTextProperty(description string) map[string]any {
	return map[string]any{"type": "string", "description": description}
}

func mcpIDListProperty(maximum int, description string) map[string]any {
	return map[string]any{"type": "array", "maxItems": maximum, "items": map[string]any{"type": "string"}, "description": description}
}

// mcpDeleted answers a tool that removes one thing.
type mcpDeleted struct {
	ID      string `json:"id"`
	Deleted bool   `json:"deleted"`
}

func mcpRequireConfirmation(confirm bool, consequence string) error {
	if confirm {
		return nil
	}
	return huma.Error400BadRequest(consequence + " Repeat the call with confirm=true to proceed.")
}
