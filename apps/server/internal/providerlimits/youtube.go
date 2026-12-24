package providerlimits

import (
	"fmt"
	"strings"
)

const (
	YouTubeTitleMaxCharacters  = 100
	YouTubeDescriptionMaxBytes = 5000
)

var youtubeRefusedTitleCharacters = strings.NewReplacer("<", "", ">", "")

// YouTubeTitleFromText is the title of a video whose author left the title
// empty: the first line of the text, without the characters YouTube refuses
// and cut between words at its limit.
func YouTubeTitleFromText(text string) string {
	for _, line := range strings.Split(text, "\n") {
		line = strings.Join(strings.Fields(youtubeRefusedTitleCharacters.Replace(line)), " ")
		if line == "" {
			continue
		}
		runes := []rune(line)
		if len(runes) <= YouTubeTitleMaxCharacters {
			return line
		}
		if space := strings.LastIndex(string(runes[:YouTubeTitleMaxCharacters+1]), " "); space > 0 {
			return line[:space]
		}
		return string(runes[:YouTubeTitleMaxCharacters])
	}
	return ""
}

// ValidateYouTubeTitleCharacters checks the characters accepted in snippet.title.
// Required text and title length remain owned by the capability catalogue.
func ValidateYouTubeTitleCharacters(title string) error {
	if strings.ContainsAny(title, "<>") {
		return fmt.Errorf("YouTube titles cannot contain <> characters")
	}
	return nil
}

// ValidateYouTubeDescription checks the exact UTF-8 text sent in snippet.description.
// https://developers.google.com/youtube/v3/docs/videos#snippet.description
func ValidateYouTubeDescription(description string) error {
	description = strings.TrimSpace(description)
	if len(description) > YouTubeDescriptionMaxBytes {
		return fmt.Errorf("YouTube descriptions are limited to %d bytes", YouTubeDescriptionMaxBytes)
	}
	if strings.ContainsAny(description, "<>") {
		return fmt.Errorf("YouTube descriptions cannot contain < or >")
	}
	return nil
}
