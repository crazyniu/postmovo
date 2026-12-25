package handlers

import (
	"os"
	"path/filepath"
	"regexp"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPostMovoHiddenDocsRoutesMatchTheDocsBuild(t *testing.T) {
	t.Parallel()
	rules := filepath.Join(docsContentRoot(t), "..", "..", "packages", "social-images", "src", "postmovo-docs.js")
	source, err := os.ReadFile(rules)
	require.NoError(t, err, "the docs rules are readable")
	list := regexp.MustCompile(`(?s)postmovoHiddenDocsRoutes = Object\.freeze\(\[(.*?)\]\)`).FindSubmatch(source)
	require.NotNil(t, list, "the docs rules declare postmovoHiddenDocsRoutes")
	matches := regexp.MustCompile(`(?m)^\s*"([^"]+)",?\s*$`).FindAllSubmatch(list[1], -1)
	routes := make([]string, 0, len(matches))
	for _, match := range matches {
		routes = append(routes, string(match[1]))
	}
	require.NotEmpty(t, routes)
	require.Equal(t, routes, postmovoHiddenDocsRoutes)
}

func TestMCPSearchDocsLeavesOutUnpublishedPages(t *testing.T) {
	t.Parallel()
	handler := &MCPHandler{}
	queries := []string{
		"add captions to a video",
		"design a carousel",
		"workflow trigger from a feed",
		"oidc single sign-on",
		"agent edits the video timeline",
		"back up and upgrade my instance",
	}
	for _, query := range queries {
		result, mcpErr := handler.searchDocs(t.Context(), map[string]any{"query": query, "limit": 10})
		require.Nil(t, mcpErr, query)
		results := result.(map[string]any)["structuredContent"].(map[string]any)["results"].([]map[string]any)
		for _, hit := range results {
			path := hit["path"].(string)
			require.True(t, postmovoDocPublished(path), "query %q returned the unpublished page %s", query, path)
		}
	}

	require.True(t, postmovoDocPublished("/docs/guides/quickstart#connect"))
	require.True(t, postmovoDocPublished("/docs/guides/studio-notes"))
	require.False(t, postmovoDocPublished("/docs/guides/studio#templates"))
	require.False(t, postmovoDocPublished("/docs/self-hosting/sso"))
}
