package platform

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestKeepLineBreaksShowsEveryLineOnMarkdownNetworks(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct{ text, want string }{
		"single breaks":      {"One\nTwo\nThree", "One  \nTwo  \nThree"},
		"paragraphs stay":    {"One\n\nTwo", "One\n\nTwo"},
		"already kept":       {"One  \nTwo", "One  \nTwo"},
		"code is left alone": {"See:\n```go\na := 1\nb := 2\n```\nDone\nBye", "See:  \n```go\na := 1\nb := 2\n```\nDone  \nBye"},
		"Windows breaks":     {"One\r\nTwo", "One  \nTwo"},
		"nothing":            {"", ""},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			require.Equal(t, test.want, keepLineBreaks(test.text))
		})
	}
	html, err := markdownToHTML(keepLineBreaks("- One\n- Two\n\n## Next\nText"))
	require.NoError(t, err)
	require.Equal(t, "<ul>\n<li>One</li>\n<li>Two</li>\n</ul>\n<h2>Next</h2>\n<p>Text</p>\n", html, "lists and headings read the same with the added spaces")
}

func TestTitlesFromTheTextHaveNoMarkdownMarks(t *testing.T) {
	t.Parallel()
	req := &PublishRequest{Content: "## Why we **built** it\n\nBecause."}
	require.Equal(t, "Why we built it", articleTitle(req))
	req.Title = "Why we built it"
	require.Empty(t, optionalTitle(req), "the post would open with the same line twice")
}
