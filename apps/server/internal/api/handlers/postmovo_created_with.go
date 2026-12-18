package handlers

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/openpost/backend/internal/models"
)

// PostMovo, as Buffer: a post an AI app created through MCP says which app
// made it ("Created with Claude"). The name is the MCP client's, which
// names its API token.

const postmovoCreatedWithKey = "postmovo_created_with"

// stampCreatedWith records the MCP client that creates a publication in its
// metadata. Other origins are left alone.
func stampCreatedWith(ctx context.Context, publication *models.Publication) *models.Publication {
	if publication == nil || publication.CreationSource != publicationCreationSourceMCP {
		return publication
	}
	name := publicationAuthorizationActor(ctx, "").ClientName
	if name == "" {
		return publication
	}
	metadata := map[string]any{}
	if strings.TrimSpace(publication.MetadataJSON) != "" {
		if err := json.Unmarshal([]byte(publication.MetadataJSON), &metadata); err != nil || metadata == nil {
			metadata = map[string]any{}
		}
	}
	metadata[postmovoCreatedWithKey] = name
	publication.MetadataJSON = mustJSON(metadata)
	return publication
}
