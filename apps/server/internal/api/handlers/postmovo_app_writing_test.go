package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/humatest"
	"github.com/openpost/backend/internal/ai"
	"github.com/openpost/backend/internal/services/aiusage"
	"github.com/openpost/backend/internal/services/postgeneration"
	"github.com/stretchr/testify/require"
)

type appWritingGenerator struct{ calls int }

func (g *appWritingGenerator) Generate(context.Context, ai.GenerateRequest) (ai.GenerateResult, error) {
	g.calls++
	return ai.GenerateResult{
		Text: `{"results":[{"id":"text","text":"Ember is back."}]}`, Model: "writer-1", RequestID: "req-1",
		Usage: ai.Usage{InputTokens: 40, OutputTokens: 8, TotalTokens: 48},
	}, nil
}

func TestAppWritingCountsCallsAgainstTheOrganization(t *testing.T) {
	t.Parallel()
	server := newPublicationBuildTestServer(t)
	generator := &appWritingGenerator{}
	builder, err := postgeneration.New(generator, "writer-1")
	require.NoError(t, err)
	_, api := humatest.New(t, huma.DefaultConfig("test", "1"))
	NewPostBuilderHandler(server.db, publicationBuildTestAuthenticator{}, builder).RegisterRoutes(api)
	ask := func(workspace, token string) *httptest.ResponseRecorder {
		body, err := json.Marshal(map[string]any{
			"workspace_id": workspace, "task": "shorter", "text": "Ember is back, and so are we.",
			"targets": []map[string]any{{"id": "text"}},
		})
		require.NoError(t, err)
		return api.Post("/post-builder/app-writing", bytes.NewReader(body), "Authorization: Bearer "+token)
	}

	response := ask("ws-1", "web-token")
	require.Equal(t, http.StatusOK, response.Code, response.Body.String())
	require.Contains(t, response.Body.String(), `"text":"Ember is back."`)
	var call aiusage.EditorCall
	require.NoError(t, server.db.NewSelect().Model(&call).Scan(t.Context()))
	require.Equal(t, "org-1", call.OrganizationID)
	require.Equal(t, "writing_shorter", call.Operation)
	require.Equal(t, "completed", call.State)
	require.EqualValues(t, 48, *call.TotalTokens)

	// Somebody without the workspace costs nothing.
	require.Equal(t, http.StatusForbidden, ask("ws-2", "other-user-token").Code)
	require.Equal(t, 1, generator.calls)

	calls := make([]aiusage.EditorCall, appWritingCallsPerDay-1)
	for i := range calls {
		calls[i] = call
		calls[i].ID, calls[i].Step, calls[i].CreatedAt = call.ID+string(rune('a'+i)), i+2, time.Now().UTC()
	}
	_, err = server.db.NewInsert().Model(&calls).Exec(t.Context())
	require.NoError(t, err)
	// The colleague shares the day's allowance.
	require.Equal(t, http.StatusTooManyRequests, ask("ws-1", "other-user-token").Code)
	require.Equal(t, 1, generator.calls)
}
