package platform

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestFirstLineHasNoMarkdownMarks(t *testing.T) {
	t.Parallel()
	for text, want := range map[string]string{
		"\n## Why we **built** it\n\nBecause.": "Why we built it",
		"> Quoted\nText":                       "Quoted",
		"#coffee is on\nCome by":               "#coffee is on",
		"":                                     "",
	} {
		require.Equal(t, want, FirstLine(text), text)
	}
	require.True(t, TitleFromText("Why we built it", "## Why we **built** it\n\nBecause."))
	require.False(t, TitleFromText("Why we built", "## Why we **built** it\n\nBecause."), "somebody shortened it")
}

// A post without a title of its own is named after its first line, which is
// often the whole text.
func TestATitleTakenFromTheTextFitsEachNetwork(t *testing.T) {
	t.Parallel()
	text := strings.TrimSpace(strings.Repeat("orchard ", 20)) // 159 characters
	short := strings.TrimSpace(strings.Repeat("orchard ", 12))
	photo := []MediaItem{{MimeType: "image/jpeg", OriginalFilename: "IMG_1.jpg"}}

	pin := func(settings map[string]any) (string, error) {
		settings["board_id"] = "1"
		req := &PublishRequest{Title: text, Content: text, Settings: settings, PlatformMediaIDs: []string{"123456"}, Media: []MediaItem{{MimeType: "video/mp4"}}}
		title, _, _, _, _, err := pinterestPinMetadata(req)
		payload, videoErr := pinterestVideoPinPayload(req)
		if err != nil {
			require.Error(t, videoErr)
			return "", err
		}
		require.NoError(t, videoErr)
		require.Equal(t, title, payload["title"])
		return title, nil
	}
	title, err := pin(map[string]any{})
	require.NoError(t, err)
	require.Equal(t, short, title)
	title, err = pin(map[string]any{"pin_title": "Autumn"})
	require.NoError(t, err)
	require.Equal(t, "Autumn", title)
	_, err = pin(map[string]any{"pin_title": text})
	require.ErrorContains(t, err, "100 characters")

	reel := func(req *PublishRequest) string {
		_, _, values := facebookVideoFinishRequest(req)
		return values["title"]
	}
	require.Empty(t, reel(&PublishRequest{Title: text, Content: text}), "the description opens with it")
	require.Equal(t, "Launch day", reel(&PublishRequest{Title: "Launch day", Content: text}))
	require.Equal(t, "Autumn", reel(&PublishRequest{Title: text, Content: text, Settings: map[string]any{"video_title": "Autumn"}}))

	require.Empty(t, linkedInMediaTitle(&PublishRequest{Title: text, Content: text, Media: photo}))
	require.Equal(t, "Launch day", linkedInMediaTitle(&PublishRequest{Title: "Launch day", Content: text, Media: photo}))
	document := []MediaItem{{MimeType: "application/pdf", OriginalFilename: "Menu.pdf"}}
	require.Equal(t, "Menu.pdf", linkedInMediaTitle(&PublishRequest{Title: text, Content: text, Media: document}), "a document needs a title")
	require.Equal(t, "Our menu", linkedInMediaTitle(&PublishRequest{Title: text, Content: text, Media: document, Settings: map[string]any{"document_title": "Our menu"}}))
}
