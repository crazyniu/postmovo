package platform

import (
	"bytes"
	"fmt"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/renderer/html"
)

// articleMarkdown renders post text for networks that store HTML. Line breaks
// stay where the author put them, and raw HTML is dropped.
var articleMarkdown = goldmark.New(
	goldmark.WithExtensions(extension.GFM),
	goldmark.WithRendererOptions(html.WithHardWraps()),
)

func markdownToHTML(text string) (string, error) {
	var out bytes.Buffer
	if err := articleMarkdown.Convert([]byte(text), &out); err != nil {
		return "", fmt.Errorf("rendering Markdown: %w", err)
	}
	return out.String(), nil
}
