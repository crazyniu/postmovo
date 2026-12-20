package handlers

import "strings"

// PostMovo fork: the public docs leave out the pages PostMovo does not offer,
// and their URLs redirect to the docs home. search_docs must not send an agent
// to one of them. The list is `postmovoHiddenDocsRoutes` in
// packages/social-images/src/postmovo-docs.js; a test keeps the two in step.
var postmovoHiddenDocsRoutes = []string{
	"/self-hosting",
	"/guides/mobile-app",
	"/video-editor",
	"/image-editor",
	"/workflows",
	"/guides/studio",
	"/guides/visuals",
	"/guides/screenshot-templates",
	"/guides/messages",
	"/guides/find-people",
	"/mcp/mcp-guide/video-editing",
	"/mcp/mcp-guide/image-editing",
}

// postmovoDocPublished reports whether a registry path ("/docs/guides/x#y")
// is a page the public docs publish.
func postmovoDocPublished(path string) bool {
	page, _, _ := strings.Cut(strings.TrimPrefix(path, "/docs"), "#")
	page = strings.TrimSuffix(page, "/")
	for _, hidden := range postmovoHiddenDocsRoutes {
		if page == hidden || strings.HasPrefix(page, hidden+"/") {
			return false
		}
	}
	return true
}
