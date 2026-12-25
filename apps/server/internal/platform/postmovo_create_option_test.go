package platform

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPinterestCreatesBoardsAndSections(t *testing.T) {
	originalClient := httpClient
	defer func() { httpClient = originalClient }()
	var sent []string
	httpClient = &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		body, err := io.ReadAll(req.Body)
		require.NoError(t, err)
		require.Equal(t, "Bearer access", req.Header.Get("Authorization"))
		sent = append(sent, req.Method+" "+req.URL.Path+" "+strings.TrimSpace(string(body)))
		if strings.HasSuffix(req.URL.Path, "/sections") {
			return jsonResponse(req, `{"id":"section-1","name":"Salads"}`), nil
		}
		return jsonResponse(req, `{"id":"board-1","name":"Recipes","privacy":"SECRET"}`), nil
	})}
	adapter := NewPinterestAdapter("", "", "")
	create := func(input NewPublishingOption) (DestinationOption, error) {
		return adapter.CreatePublishingOption(context.Background(), "access", input)
	}

	board, err := create(NewPublishingOption{Source: "pinterest_boards", Name: " Recipes ", Description: "Dinner", Secret: true})
	require.NoError(t, err)
	require.Equal(t, DestinationOption{Value: "board-1", Label: "Recipes"}, board)
	_, err = create(NewPublishingOption{Source: "pinterest_boards", Name: "Open"})
	require.NoError(t, err)
	section, err := create(NewPublishingOption{Source: "pinterest_sections", Name: "Salads", Context: "549755885175"})
	require.NoError(t, err)
	require.Equal(t, DestinationOption{Value: "section-1", Label: "Salads"}, section)
	require.Equal(t, []string{
		`POST /v5/boards {"description":"Dinner","name":"Recipes","privacy":"SECRET"}`,
		`POST /v5/boards {"name":"Open","privacy":"PUBLIC"}`,
		`POST /v5/boards/549755885175/sections {"name":"Salads"}`,
	}, sent)

	for _, input := range []NewPublishingOption{
		{Source: "pinterest_boards", Name: " "},
		{Source: "pinterest_boards", Name: strings.Repeat("a", 51)},
		{Source: "pinterest_sections", Name: "Salads"},
		{Source: "pinterest_sections", Name: "Salads", Context: "../pins"},
		{Source: "youtube_playlists", Name: "Videos"},
	} {
		_, err := create(input)
		require.ErrorIs(t, err, ErrOptionInput)
	}
	require.Len(t, sent, 3, "nothing is sent for a value Pinterest would refuse")
}
