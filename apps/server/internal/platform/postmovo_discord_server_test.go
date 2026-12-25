package platform

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

const discordEventsServer = "100000000000000001"

func TestDiscordEventsAreWrittenInTheirOwnServer(t *testing.T) {
	starts := time.Now().Add(24 * time.Hour).UTC().Truncate(time.Second)
	ends := starts.Add(time.Hour)
	status := http.StatusOK
	var sent []map[string]any
	calls := stubDeleteTransport(t, func(req *http.Request) (int, string) {
		if req.URL.Path == "/api/v10/guilds/"+discordEventsServer+"/channels" {
			return http.StatusOK, `[{"id":"210000000000000001","type":2},{"id":"210000000000000002","type":0},{"id":"210000000000000003","type":13}]`
		}
		if req.Method == http.MethodPost || req.Method == http.MethodPatch {
			var body map[string]any
			require.NoError(t, json.NewDecoder(req.Body).Decode(&body))
			sent = append(sent, body)
		}
		if req.Method == http.MethodGet {
			return status, `[{"id":"2","name":"Later","scheduled_start_time":"2027-02-01T10:00:00+00:00","status":1},{"id":"1","name":"Now","scheduled_start_time":"2027-01-01T10:00:00+00:00","status":2,"user_count":7,"entity_metadata":{"location":"Main hall"}}]`
		}
		return status, `{"id":"400000000000000004","name":"Launch","scheduled_start_time":"` + starts.Format(time.RFC3339) + `","status":1}`
	})
	adapter := NewDiscordBotAdapter("app", "secret", "bot-token", "https://app.example/callback")
	text := func(value string) *string { return &value }

	events, err := adapter.ListEvents(t.Context(), discordEventsServer)
	require.NoError(t, err)
	require.Equal(t, []string{"Now", "Later"}, []string{events[0].Name, events[1].Name})
	require.Equal(t, DiscordEvent{
		ID: "1", Name: "Now", StartsAt: events[0].StartsAt, Location: "Main hall", Status: "active", Interested: 7,
		URL: "https://discord.com/events/" + discordEventsServer + "/1",
	}, events[0])

	event, err := adapter.CreateEvent(t.Context(), discordEventsServer, DiscordEventChange{Name: text(" Launch "), StartsAt: &starts, EndsAt: &ends, Location: text("https://example.com")})
	require.NoError(t, err)
	require.Equal(t, "400000000000000004", event.ID)
	require.Equal(t, map[string]any{
		"name": "Launch", "privacy_level": 2.0, "entity_type": 3.0, "channel_id": nil, "entity_metadata": map[string]any{"location": "https://example.com"},
		"scheduled_start_time": starts.Format(time.RFC3339), "scheduled_end_time": ends.Format(time.RFC3339),
	}, sent[0])
	_, err = adapter.CreateEvent(t.Context(), discordEventsServer, DiscordEventChange{Name: text("Talk"), StartsAt: &starts, ChannelID: text("210000000000000003")})
	require.NoError(t, err)
	require.Equal(t, 1.0, sent[1]["entity_type"], "a stage channel holds a stage event")
	_, err = adapter.UpdateEvent(t.Context(), discordEventsServer, "400000000000000004", DiscordEventChange{Name: text("New name")})
	require.NoError(t, err)
	require.Equal(t, map[string]any{"name": "New name"}, sent[2])

	before := len(sent)
	past := time.Now().Add(-time.Hour)
	for _, input := range []DiscordEventChange{
		{Name: text("Launch")},
		{Name: text("Launch"), StartsAt: &starts},
		{Name: text("Launch"), StartsAt: &starts, Location: text("Here")},
		{Name: text("Launch"), StartsAt: &past, EndsAt: &ends, Location: text("Here")},
		{Name: text("Launch"), StartsAt: &ends, EndsAt: &starts, Location: text("Here")},
		{Name: text("Launch"), StartsAt: &starts, ChannelID: text("210000000000000002")},
		{Name: text("Launch"), StartsAt: &starts, ChannelID: text("999000000000000009")},
	} {
		_, err := adapter.CreateEvent(t.Context(), discordEventsServer, input)
		require.ErrorIs(t, err, ErrOptionInput)
	}
	_, err = adapter.UpdateEvent(t.Context(), discordEventsServer, "../roles", DiscordEventChange{Name: text("x")})
	require.ErrorIs(t, err, ErrOptionInput)
	require.Len(t, sent, before)

	status = http.StatusNotFound
	require.NoError(t, adapter.DeleteEvent(t.Context(), discordEventsServer, "400000000000000004"), "a repeated delete succeeds")
	status = http.StatusForbidden
	requireRefused(t, adapter.DeleteEvent(t.Context(), discordEventsServer, "400000000000000004"), "Create Events")
	require.Equal(t, "discord.com/api/v10/guilds/"+discordEventsServer+"/scheduled-events/400000000000000004", (*calls)[len(*calls)-1].path)
}

func TestDiscordGivesOnlyHarmlessRolesBelowItsOwn(t *testing.T) {
	botPermissions := "268435456" // Manage Roles
	changed := []string{}
	stubDeleteTransport(t, func(req *http.Request) (int, string) {
		switch req.URL.Path {
		case "/api/v10/guilds/" + discordEventsServer:
			return http.StatusOK, `{"id":"` + discordEventsServer + `","owner_id":"1","roles":[
				{"id":"` + discordEventsServer + `","name":"@everyone","permissions":"1024","position":0},
				{"id":"500000000000000001","name":"Member","permissions":"1024","position":1},
				{"id":"500000000000000002","name":"Moderator","permissions":"4","position":2},
				{"id":"500000000000000003","name":"Server Booster","permissions":"0","position":3,"managed":true},
				{"id":"500000000000000004","name":"PostMovo","permissions":"` + botPermissions + `","position":4,"managed":true},
				{"id":"500000000000000005","name":"VIP","permissions":"0","position":5}]}`
		case "/api/v10/users/@me":
			return http.StatusOK, `{"id":"600000000000000006"}`
		case "/api/v10/guilds/" + discordEventsServer + "/members/600000000000000006":
			return http.StatusOK, `{"roles":["500000000000000004"],"user":{"id":"600000000000000006"}}`
		case "/api/v10/guilds/" + discordEventsServer + "/channels":
			return http.StatusOK, `[]`
		}
		changed = append(changed, req.Method+" "+req.URL.Path)
		return http.StatusNoContent, ``
	})
	adapter := NewDiscordBotAdapter("app", "secret", "bot-token", "https://app.example/callback")

	roles, err := adapter.ListRoles(t.Context(), discordEventsServer)
	require.NoError(t, err)
	names, assignable := make([]string, 0, len(roles)), []string{}
	for _, role := range roles {
		names = append(names, role.Name)
		if role.Assignable {
			assignable = append(assignable, role.Name)
		}
	}
	require.Equal(t, []string{"VIP", "PostMovo", "Server Booster", "Moderator", "Member"}, names)
	require.Equal(t, []string{"Member"}, assignable)

	const person = "700000000000000007"
	set := func(role string, member bool) error {
		return adapter.SetMemberRole(t.Context(), discordEventsServer, person, role, member)
	}
	require.NoError(t, set("500000000000000001", true))
	require.NoError(t, set("500000000000000001", false))
	path := "/api/v10/guilds/" + discordEventsServer + "/members/" + person + "/roles/500000000000000001"
	require.Equal(t, []string{"PUT " + path, "DELETE " + path}, changed)

	requireRefused(t, set("500000000000000002", true), "can run the server")
	requireRefused(t, set("500000000000000005", true), "above this one")
	require.ErrorIs(t, set(discordEventsServer, true), ErrOptionInput)
	require.ErrorIs(t, adapter.SetMemberRole(t.Context(), discordEventsServer, "@me", "500000000000000001", true), ErrOptionInput)
	botPermissions = "0"
	requireRefused(t, set("500000000000000001", true), "Manage Roles")
	require.Len(t, changed, 2)
}
