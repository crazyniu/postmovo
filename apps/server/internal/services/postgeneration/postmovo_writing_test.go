package postgeneration

import (
	"context"
	"testing"

	"github.com/openpost/backend/internal/ai"
	"github.com/stretchr/testify/require"
)

func directly(ctx context.Context, generator ai.Generator, request ai.GenerateRequest) (ai.GenerateResult, error) {
	return generator.Generate(ctx, request)
}

func TestWriteRepairsLostLinkOnceAndThenGivesUp(t *testing.T) {
	const lost = `{"results":[{"id":"text","text":"Order today."}]}`
	input := WritingInput{
		Task: WritingShorter, Text: "Please do order your bags today at https://example.com/shop.",
		Targets: []WritingTarget{{ID: "text"}},
	}
	service, generator := newShortenService(t, lost, `{"results":[{"id":"text","text":"Order today: https://example.com/shop"}]}`)
	got, err := service.Write(t.Context(), input, directly)
	require.NoError(t, err)
	require.Equal(t, "Order today: https://example.com/shop", got[0].Text)
	require.Contains(t, generator.prompts[1], "lost an @mention or URL")

	service, generator = newShortenService(t, lost, lost)
	_, err = service.Write(t.Context(), input, directly)
	require.ErrorIs(t, err, ErrInvalidResponse)
	require.Len(t, generator.prompts, 2)
}

func TestWriteFitsEveryTargetIntoItsLimit(t *testing.T) {
	const long = `{"results":[{"id":"a","text":"Fresh bags are here again"},{"id":"b","text":"Fresh bags are here again"}]}`
	service, _ := newShortenService(t, long, long)
	got, err := service.Write(t.Context(), WritingInput{
		Task: WritingFit, Text: "Fresh bags have arrived",
		Targets: []WritingTarget{{ID: "a", Platform: "x", MaxCharacters: 12}, {ID: "b", Platform: "facebook"}},
	}, directly)
	require.NoError(t, err)
	require.Equal(t, []WritingSuggestion{{ID: "a", Text: "Fresh bags"}, {ID: "b", Text: "Fresh bags are here again"}}, got)
}
