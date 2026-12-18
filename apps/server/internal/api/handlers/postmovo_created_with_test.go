package handlers

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/publicationauth"
)

func TestMCPPostsRecordTheAppThatCreatedThem(t *testing.T) {
	t.Parallel()
	srv := newMCPTestServer(t)
	srv.handler.auth = mcpScopeAuthenticator{
		"web-token": {UserID: "user-1", Email: "user@example.com", Scope: "mcp:full", WorkspaceID: "ws-1", ClientID: "token-claude", TokenID: "token-claude", ClientName: "Claude Code"},
	}
	postID, _ := queueTestPost(t, srv, "created-with", "account-1")

	var publication models.Publication
	require.NoError(t, srv.db.NewSelect().Model(&publication).Where("id = ?", postID).Scan(t.Context()))
	require.Equal(t, publicationCreationSourceMCP, publication.CreationSource)
	var metadata map[string]any
	require.NoError(t, json.Unmarshal([]byte(publication.MetadataJSON), &metadata))
	require.Equal(t, "Claude Code", metadata[postmovoCreatedWithKey])
}

func TestOnlyMCPPostsAreStamped(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	web := &models.Publication{CreationSource: publicationCreationSourceWeb, MetadataJSON: `{"a":1}`}
	require.Equal(t, `{"a":1}`, stampCreatedWith(publicationauth.WithActor(ctx, publicationauth.Actor{Origin: publicationauth.OriginMCP, UserID: "user-1", TokenID: "t", ClientName: "Claude Code"}), web).MetadataJSON)
	unnamed := &models.Publication{CreationSource: publicationCreationSourceMCP, MetadataJSON: `{}`}
	require.Equal(t, `{}`, stampCreatedWith(ctx, unnamed).MetadataJSON)
}
