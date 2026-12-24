package platform

import (
	"regexp"
	"strings"
)

// headingMarks open a Markdown heading or quote. A hashtag has no space after
// its mark and stays.
var headingMarks = regexp.MustCompile(`^(?:#{1,6}\s+|>\s?)+`)

// FirstLine is the first line of a post without its Markdown marks.
func FirstLine(text string) string {
	first, _, _ := strings.Cut(strings.TrimSpace(text), "\n")
	return strings.TrimSpace(markdownMarks.Replace(headingMarks.ReplaceAllString(first, "")))
}

// TitleFromText reports whether a title is the first line of a text, which is
// how PostMovo names a post whose author wrote no title.
func TitleFromText(title, text string) bool {
	return FirstLine(title) == FirstLine(text)
}

// ownTitle is the title the author gave the post. One that only repeats the
// start of the text is left out, or the post would show the same line twice.
func ownTitle(req *PublishRequest) string {
	title := strings.TrimSpace(req.Title)
	start := strings.TrimRight(title, "….")
	if strings.HasPrefix(strings.TrimSpace(req.Content), start) || strings.HasPrefix(FirstLine(req.Content), start) {
		return ""
	}
	return title
}
