package handlers

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/platform"
)

type networkActionsAdapter struct {
	platform.Adapter
	pins  []platform.PublishedPost
	calls []string
	fail  error
}

func (a *networkActionsAdapter) PinPublishedPost(_ context.Context, _ string, post platform.PublishedPost, _ bool) error {
	a.pins = append(a.pins, post)
	return a.fail
}

func (a *networkActionsAdapter) ListEvents(_ context.Context, guildID string) ([]platform.DiscordEvent, error) {
	a.calls = append(a.calls, "events "+guildID)
	return []platform.DiscordEvent{{ID: "1", Name: "Launch", Status: "scheduled"}}, a.fail
}

func (a *networkActionsAdapter) CreateEvent(_ context.Context, guildID string, input platform.DiscordEventChange) (platform.DiscordEvent, error) {
	a.calls = append(a.calls, "create "+guildID+" "+*input.Name)
	return platform.DiscordEvent{ID: "1", Name: *input.Name, Status: "scheduled"}, a.fail
}

func (a *networkActionsAdapter) UpdateEvent(_ context.Context, guildID, eventID string, _ platform.DiscordEventChange) (platform.DiscordEvent, error) {
	a.calls = append(a.calls, "update "+guildID+" "+eventID)
	return platform.DiscordEvent{ID: eventID, Status: "scheduled"}, a.fail
}

func (a *networkActionsAdapter) DeleteEvent(_ context.Context, guildID, eventID string) error {
	a.calls = append(a.calls, "delete "+guildID+" "+eventID)
	return a.fail
}

func (a *networkActionsAdapter) ListRoles(context.Context, string) ([]platform.DiscordRole, error) {
	return []platform.DiscordRole{{ID: "5", Name: "Member", Assignable: true}}, a.fail
}

func (a *networkActionsAdapter) SetMemberRole(_ context.Context, guildID, userID, roleID string, member bool) error {
	a.calls = append(a.calls, fmt.Sprintf("role %s %s %s %t", guildID, userID, roleID, member))
	return a.fail
}

func (a *networkActionsAdapter) FetchAudience(_ context.Context, _ string, input platform.AccountAnalyticsRequest) (platform.Audience, error) {
	a.calls = append(a.calls, "audience "+input.AccountID)
	return platform.Audience{Breakdowns: []platform.AudienceBreakdown{}}, a.fail
}

type networkActionsToken string

func (token networkActionsToken) GetValidAccessToken(context.Context, string) (string, error) {
	return string(token), nil
}

func newNetworkActions(t *testing.T, token string) (mcpToolCaller, *networkActionsAdapter) {
	t.Helper()
	c := newMCPToolCaller(t)
	adapter := &networkActionsAdapter{}
	c.srv.handler.SetChannelSettings(
		NewCapabilityResolverHandler(c.srv.db, testAuthenticator{}, nil, nil),
		NewDestinationOptionsHandler(c.srv.db, testAuthenticator{}, map[string]platform.Adapter{"discord": adapter, "x": mcpBoardsAdapter{}}, networkActionsToken(token)),
	)
	_, err := c.srv.db.NewInsert().Model(&models.SocialAccount{
		ID: "server", WorkspaceID: "ws-1", Slug: "server", Platform: "discord", AccountID: "100000000000000001", AccessTokenEnc: []byte("x"), IsActive: true,
	}).Exec(t.Context())
	require.NoError(t, err)
	return c, adapter
}

func TestPinningTakesAPublishedPostOnly(t *testing.T) {
	t.Parallel()
	c, adapter := newNetworkActions(t, "token")
	now := time.Now().UTC()
	for _, post := range []struct{ id, status string }{{"sent", models.RenditionStatusPublished}, {"waiting", models.RenditionStatusDraft}} {
		_, err := c.srv.db.NewInsert().Model(&models.Publication{
			ID: post.id, WorkspaceID: "ws-1", CreatedByID: "user-1", ContentProfile: models.ContentProfileShortText,
			Status: models.PublicationStatusPublished, MetadataJSON: "{}", ReleasePlanJSON: "{}", CreatedAt: now, UpdatedAt: now,
		}).Exec(t.Context())
		require.NoError(t, err)
		_, err = c.srv.db.NewInsert().Model(&models.Rendition{
			ID: "rendition-" + post.id, PublicationID: post.id, SocialAccountID: "server", TargetKey: "discord", Platform: "discord",
			Profile: models.ContentProfileShortText, SettingsJSON: "{}", Status: post.status, ExternalID: "42", ExternalURL: "https://discord.com/x", CreatedAt: now, UpdatedAt: now,
		}).Exec(t.Context())
		require.NoError(t, err)
	}
	pin := func(post string) map[string]any {
		return map[string]any{"post_id": post, "account_id": "server", "pinned": true}
	}

	pinned := c.ok("pin_post", pin("sent"))
	require.Equal(t, true, pinned["pinned"])
	require.Equal(t, []platform.PublishedPost{{AccountID: "100000000000000001", ExternalID: "42", ExternalURL: "https://discord.com/x"}}, adapter.pins)
	c.failed("pin_post", pin("waiting"), "Only published posts")
	c.failed("pin_post", pin("unknown"), "not found")
	require.Len(t, adapter.pins, 1)
	adapter.fail = &platform.RefusedError{Message: "Give the bot a permission."}
	c.failed("pin_post", pin("sent"), "Give the bot a permission.")
}

func TestDiscordToolsActInTheServerOfTheStoredSignIn(t *testing.T) {
	t.Parallel()
	c, adapter := newNetworkActions(t, "discord-guild:100000000000000001")
	server := func(more map[string]any) map[string]any {
		more["account_id"] = "server"
		return more
	}

	require.Len(t, c.ok("list_discord_events", server(map[string]any{}))["events"], 1)
	c.ok("save_discord_event", server(map[string]any{"name": "Launch", "starts_at": "2027-01-01T10:00:00Z", "ends_at": "2027-01-01T11:00:00Z", "location": "Here"}))
	c.ok("save_discord_event", server(map[string]any{"event_id": "1", "name": "Later"}))
	c.failed("delete_discord_event", server(map[string]any{"event_id": "1"}), "confirm=true")
	c.ok("delete_discord_event", server(map[string]any{"event_id": "1", "confirm": true}))
	require.Len(t, c.ok("list_discord_roles", server(map[string]any{}))["roles"], 1)
	role := server(map[string]any{"user_id": "7", "role_id": "5", "member": true})
	c.ok("set_discord_member_role", role)
	want := []string{
		"events 100000000000000001", "create 100000000000000001 Launch", "update 100000000000000001 1",
		"delete 100000000000000001 1", "role 100000000000000001 7 5 true",
	}
	require.Equal(t, want, adapter.calls)

	_, err := c.srv.db.NewUpdate().Model((*models.WorkspaceMember)(nil)).Set("role = ?", models.WorkspaceRoleEditor).Where("workspace_id = ? AND user_id = ?", "ws-1", "user-1").Exec(t.Context())
	require.NoError(t, err)
	c.failed("set_discord_member_role", role, "")
	require.Equal(t, want, adapter.calls, "an editor of posts does not hand out roles")
	c.failed("list_discord_events", map[string]any{"account_id": "account-1"}, "PostMovo bot")
}

func TestDiscordWebhookChannelHasNoServerToRun(t *testing.T) {
	t.Parallel()
	c, adapter := newNetworkActions(t, "https://discord.com/api/webhooks/1/secret")
	c.failed("list_discord_events", map[string]any{"account_id": "server"}, "webhook")
	require.Empty(t, adapter.calls)
}

func TestAudienceAsksToReconnectForAMissingPermission(t *testing.T) {
	t.Parallel()
	c, adapter := newNetworkActions(t, "token")
	require.Empty(t, c.ok("get_audience", map[string]any{"account_id": "server"})["breakdowns"])
	adapter.fail = platform.NewAnalyticsError(platform.AnalyticsStatusPermissionRequired, "audience_scope")
	c.failed("get_audience", map[string]any{"account_id": "server"}, "Reconnect")
	c.failed("get_audience", map[string]any{"account_id": "account-1"}, "Instagram and Threads")
}
