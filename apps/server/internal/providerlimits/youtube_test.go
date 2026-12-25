package providerlimits

import (
	"strings"
	"testing"
)

// The web composer shows the same title before publishing; its copy of these
// cases is apps/web/src/lib/postmovo/composer/title-from-text.test.ts.
func TestYouTubeTitleFromText(t *testing.T) {
	words := strings.Repeat("orchard ", 20) // 160 characters
	for name, tc := range map[string]struct{ text, want string }{
		"first line with words":     {"\n  Opening day \nCome by", "Opening day"},
		"refused characters":        {"We <3 apples > pears", "We 3 apples pears"},
		"line of refused ones only": {"<>\nOpening day", "Opening day"},
		"cut between words":         {words, strings.TrimSpace(strings.Repeat("orchard ", 12))},
		"cut after a comma":         {strings.Repeat("orchard, ", 20), strings.Repeat("orchard, ", 10) + "orchard"},
		"exactly the limit":         {strings.Repeat("a", 100) + " b", strings.Repeat("a", 100)},
		"no space to cut at":        {strings.Repeat("果", 120), strings.Repeat("果", 100)},
		"no text":                   {" \n ", ""},
	} {
		if got := YouTubeTitleFromText(tc.text); got != tc.want {
			t.Errorf("%s: got %q, want %q", name, got, tc.want)
		}
	}
}
