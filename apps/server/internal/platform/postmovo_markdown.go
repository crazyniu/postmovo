package platform

import (
	"bytes"
	"fmt"
	"strings"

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

// keepLineBreaks makes a single line break show on networks that render
// Markdown themselves: they join such lines unless the first ends in two spaces.
func keepLineBreaks(text string) string {
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	fence := ""
	for index, line := range lines[:len(lines)-1] {
		trimmed := strings.TrimSpace(line)
		if fence != "" {
			if strings.HasPrefix(trimmed, fence) {
				fence = ""
			}
			continue
		}
		if strings.HasPrefix(trimmed, "```") || strings.HasPrefix(trimmed, "~~~") {
			fence = trimmed[:3]
			continue
		}
		if trimmed == "" || strings.TrimSpace(lines[index+1]) == "" || strings.HasSuffix(line, "  ") {
			continue
		}
		lines[index] = line + "  "
	}
	return strings.Join(lines, "\n")
}

var markdownMarks = strings.NewReplacer("**", "", "__", "", "~~", "", "`", "", "*", "")

// plainFirstLine is the first line of a post without its Markdown marks.
func plainFirstLine(text string) string {
	first, _, _ := strings.Cut(strings.TrimSpace(text), "\n")
	return strings.TrimSpace(markdownMarks.Replace(strings.TrimLeft(first, "#> ")))
}
