package handlers

import (
	"context"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/platform"
)

type mcpNewBoardAdapter struct {
	platform.Adapter
	made []platform.NewPublishingOption
	fail error
}

func (a *mcpNewBoardAdapter) CreatePublishingOption(_ context.Context, _ string, input platform.NewPublishingOption) (platform.DestinationOption, error) {
	a.made = append(a.made, input)
	return platform.DestinationOption{Value: "board-1", Label: input.Name}, a.fail
}

func TestMCPCreatesAPinterestBoardOnlyWithItsPermission(t *testing.T) {
	t.Parallel()
	c := newMCPToolCaller(t)
	adapter := &mcpNewBoardAdapter{}
	c.srv.handler.SetChannelSettings(
		NewCapabilityResolverHandler(c.srv.db, testAuthenticator{}, nil, nil),
		NewDestinationOptionsHandler(c.srv.db, testAuthenticator{}, map[string]platform.Adapter{"pinterest": adapter, "x": mcpBoardsAdapter{}}, mcpFixedToken{}),
	)
	_, err := c.srv.db.NewInsert().Model(&models.SocialAccount{
		ID: "pins", WorkspaceID: "ws-1", Slug: "pins", Platform: "pinterest", AccountID: "pins", AccessTokenEnc: []byte("x"), GrantedScopes: "boards:read", IsActive: true,
	}).Exec(t.Context())
	require.NoError(t, err)
	board := func() map[string]any {
		return map[string]any{"account_id": "pins", "source": "pinterest_boards", "name": "Recipes", "secret": true}
	}

	c.failed("create_channel_option", board(), "Reconnect")
	_, err = c.srv.db.NewUpdate().Model((*models.SocialAccount)(nil)).Set("granted_scopes = ?", "boards:read boards:write").Where("id = ?", "pins").Exec(t.Context())
	require.NoError(t, err)
	created := c.ok("create_channel_option", board())
	require.Equal(t, "board-1", created["value"])
	require.Equal(t, []platform.NewPublishingOption{{Source: "pinterest_boards", Name: "Recipes", Secret: true}}, adapter.made)

	c.failed("create_channel_option", map[string]any{"account_id": "pins", "source": "pinterest_sections", "name": "Salads"}, "board of the section")
	c.failed("create_channel_option", map[string]any{"account_id": "account-1", "source": "pinterest_boards", "name": "Recipes"}, "Pinterest only")
	c.failed("create_channel_option", map[string]any{"account_id": "account-other-workspace", "source": "pinterest_boards", "name": "Recipes"}, "no such channel")
	require.Len(t, adapter.made, 1)

	adapter.fail = &platform.HTTPError{StatusCode: http.StatusBadRequest, Code: "58"}
	c.failed("create_channel_option", board(), "refused the new value")
	adapter.fail = context.DeadlineExceeded
	c.failed("create_channel_option", board(), "did not confirm")
}
