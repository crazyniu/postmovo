package providerlimits

import (
	"cmp"
	"strings"
)

// Titles the networks take, in characters. Checked 2026-12-25.
const (
	// PinCreate.title in https://github.com/pinterest/api-description.
	PinterestTitleMaxCharacters = 100
	// CONSTRAINTS_FIELDS.VIDEOS.NAME in PeerTube's server/core/initializers/constants.ts.
	PeerTubeTitleMaxCharacters = 120
	// POST_TITLE_MAX_LENGTH in Lemmy's crates/utils/src/utils/validation.rs.
	LemmyTitleMaxCharacters = 200
	// Post.title in PieFed's app/models.py.
	PieFedTitleMaxCharacters = 255
)

// TitleFromText is the title of a post whose author left it empty: the first
// line of the text, cut between words at the network's limit, without a comma
// or dash before the cut.
func TitleFromText(text string, limit int) string {
	for line := range strings.SplitSeq(text, "\n") {
		line = strings.Join(strings.Fields(line), " ")
		if line == "" {
			continue
		}
		runes := []rune(line)
		if len(runes) <= limit {
			return line
		}
		if space := strings.LastIndex(string(runes[:limit+1]), " "); space > 0 {
			return cmp.Or(strings.TrimRight(line[:space], " ,;:(–—-"), line[:space])
		}
		return string(runes[:limit])
	}
	return ""
}
