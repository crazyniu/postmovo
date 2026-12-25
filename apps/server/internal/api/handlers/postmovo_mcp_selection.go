package handlers

import (
	"fmt"
	"slices"
	"strings"

	"github.com/labstack/echo/v4"
)

// maxMCPSelectedTools is how many tools an address may name.
const maxMCPSelectedTools = 50

// mcpToolSelection is what `?tools=a,b` in the endpoint's address asks for.
// tools/list then returns only those tools, on /mcp/code in addition to the
// search tools, which keeps a client's context small. It is a listing, never a
// permission: the token's scope decides what may run.
type mcpToolSelection struct {
	names   []string
	unknown []string
}

func mcpToolSelectionFrom(c echo.Context) mcpToolSelection {
	var selection mcpToolSelection
	values := c.QueryParams()["tools"]
	if len(values) == 0 {
		return selection
	}
	existing := append(mcpDirectToolsForScope(mcpScopeFull), mcpSearchToolsForScope(mcpScopeFull)...)
	for _, value := range values {
		for _, name := range strings.Split(value, ",") {
			name = strings.TrimSpace(name)
			if name == "" || slices.Contains(selection.names, name) || slices.Contains(selection.unknown, name) {
				continue
			}
			if len(selection.names)+len(selection.unknown) == maxMCPSelectedTools {
				return selection
			}
			if slices.ContainsFunc(existing, func(tool map[string]any) bool { return tool["name"] == name }) {
				selection.names = append(selection.names, name)
			} else {
				selection.unknown = append(selection.unknown, name)
			}
		}
	}
	return selection
}

func (s mcpToolSelection) active() bool { return len(s.names) > 0 || len(s.unknown) > 0 }

func (h *MCPHandler) mcpToolsFor(scope string, mode mcpToolMode, selection mcpToolSelection) []map[string]any {
	advertised := h.mcpAdvertisedToolsForScope(scope, mode)
	if len(selection.names) == 0 {
		return advertised
	}
	listed := []map[string]any{}
	if mode == mcpToolModeSearch {
		listed = advertised
	}
	allowed := append(mcpDirectToolsForScope(scope), mcpSearchToolsForScope(scope)...)
	for _, name := range selection.names {
		named := func(tool map[string]any) bool { return tool["name"] == name }
		if slices.ContainsFunc(listed, named) {
			continue
		}
		if index := slices.IndexFunc(allowed, named); index >= 0 {
			listed = append(listed, allowed[index])
		}
	}
	return listed
}

// instructions tells the model that it sees a part of the tools.
func (s mcpToolSelection) instructions() string {
	if !s.active() {
		return ""
	}
	text := ""
	if len(s.names) > 0 {
		text = " This connection's address lists only the tools it names; the person can change the tools parameter to list others."
	}
	if len(s.unknown) > 0 {
		known := make([]string, 0, len(s.unknown))
		for _, name := range s.unknown {
			known = append(known, fmt.Sprintf("%.60q", name))
		}
		text += " Its tools parameter also names tools PostMovo does not have: " + strings.Join(known, ", ") + "."
	}
	return text
}
