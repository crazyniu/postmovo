package providerlimits

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestXLinkIsWhatXLinks(t *testing.T) {
	t.Parallel()
	for text, link := range map[string]string{
		"Read it: https://example.com/a?b=1 now": "https://example.com/a?b=1",
		"HTTP://EXAMPLE.COM":                     "HTTP://EXAMPLE.COM",
		"We are on example.com.":                 "example.com",
		"www.example.co.uk/news":                 "www.example.co.uk/news",
		"write a@example.com, see example.org":   "example.org",
		"新文章 https://example.com/文章":             "https://example.com/文章",

		"":                            "",
		"No link here. Just words":    "",
		"Built with Node.js":          "",
		"Version 1.2.3 on 10.0.0.1":   "",
		"mail hello@example.com":      "",
		"mailto:hello@example.com":    "",
		"thanks @jane.io and #a.com":  "",
		"ftp://example.com/file":      "",
		"runs on localhost.localhost": "",
	} {
		require.Equal(t, link, XLink(text), text)
	}
}
