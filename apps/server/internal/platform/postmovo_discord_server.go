package platform

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// Discord permissions and types, from its API documentation (read 2026-12-25).
const (
	discordPermissionManageRoles  = uint64(1 << 28)
	discordPermissionCreateEvents = uint64(1 << 44)
	discordPermissionPinMessages  = uint64(1 << 51)

	discordVoiceChannel = 2
	discordStageChannel = 13

	discordEventInStage   = 1
	discordEventInVoice   = 2
	discordEventElsewhere = 3

	discordEventNameMax        = 100
	discordEventDescriptionMax = 1000
	discordEventLocationMax    = 100
)

// discordPowers are permissions to run a server. PostMovo never hands out a
// role that has one: whoever edits posts here must not make moderators there.
const discordPowers = discordPermissionAdministrator | discordPermissionManageGuild | discordPermissionManageRoles |
	discordPermissionMentionEveryone |
	uint64(1<<1|1<<2) | // Kick and ban members
	uint64(1<<4|1<<13|1<<27|1<<29|1<<30|1<<33|1<<34) | // Manage channels, messages, nicknames, webhooks, expressions, events and threads
	uint64(1<<22|1<<23|1<<24|1<<40) // Mute, deafen, move and time out members

var discordSnowflake = regexp.MustCompile(`^[0-9]{15,20}$`)

// DiscordEvent is one scheduled event of a server.
type DiscordEvent struct {
	ID          string     `json:"id"`
	Name        string     `json:"name"`
	Description string     `json:"description,omitempty"`
	StartsAt    time.Time  `json:"starts_at"`
	EndsAt      *time.Time `json:"ends_at,omitempty"`
	Location    string     `json:"location,omitempty" doc:"Place or link of an event outside Discord"`
	ChannelID   string     `json:"channel_id,omitempty" doc:"Voice or stage channel of an event inside Discord"`
	Status      string     `json:"status" enum:"scheduled,active,completed,canceled"`
	Interested  int        `json:"interested" doc:"People who want to be reminded"`
	URL         string     `json:"url"`
}

// DiscordEventChange holds what to set. A nil field stays as it is.
type DiscordEventChange struct {
	Name        *string    `json:"name,omitempty" maxLength:"100"`
	Description *string    `json:"description,omitempty" maxLength:"1000"`
	StartsAt    *time.Time `json:"starts_at,omitempty"`
	EndsAt      *time.Time `json:"ends_at,omitempty" doc:"Needed for an event with a location"`
	Location    *string    `json:"location,omitempty" maxLength:"100" doc:"Place or link of an event outside Discord"`
	ChannelID   *string    `json:"channel_id,omitempty" doc:"Voice or stage channel to hold the event in, instead of a location"`
}

// DiscordRole is a role of a server.
type DiscordRole struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Assignable  bool   `json:"assignable" doc:"PostMovo can give this role to a member and take it away"`
	Unavailable string `json:"unavailable,omitempty" doc:"Why PostMovo can't give this role"`
}

// DiscordServer runs what a Discord server has besides messages.
type DiscordServer interface {
	ListEvents(ctx context.Context, guildID string) ([]DiscordEvent, error)
	CreateEvent(ctx context.Context, guildID string, input DiscordEventChange) (DiscordEvent, error)
	UpdateEvent(ctx context.Context, guildID, eventID string, input DiscordEventChange) (DiscordEvent, error)
	DeleteEvent(ctx context.Context, guildID, eventID string) error
	ListRoles(ctx context.Context, guildID string) ([]DiscordRole, error)
	SetMemberRole(ctx context.Context, guildID, userID, roleID string, member bool) error
}

// DiscordServerOf names the server a channel's stored credential stands for. A
// channel connected with a webhook has none: a webhook only sends messages.
func DiscordServerOf(credential string) (string, error) {
	guildID, err := discordGuildIDFromCredential(credential)
	if err != nil || !discordSnowflake.MatchString(guildID) {
		return "", &RefusedError{Message: "This Discord channel is connected with a webhook, which only sends messages. Connect the PostMovo bot instead."}
	}
	return guildID, nil
}

// discordRolePowers says whether a role can run the server, and whether its
// permissions could be read at all.
func discordRolePowers(role discordRole) (powers, parsed bool) {
	permissions, err := strconv.ParseUint(role.Permissions, 10, 64)
	return permissions&discordPowers != 0, err == nil
}

func (d *DiscordBotAdapter) discordSend(ctx context.Context, method, path string, payload, out any) error {
	body, err := DoJSON(ctx, method, discordAPIBase+path, payload, map[string]string{headerAuthorization: "Bot " + d.botToken})
	if err != nil {
		return normalizeDiscordBotTokenError(err)
	}
	if out == nil {
		return nil
	}
	if err := json.Unmarshal(body, out); err != nil {
		return fmt.Errorf("decoding discord response: %w", err)
	}
	return nil
}

type discordEventAnswer struct {
	ID          string     `json:"id"`
	ChannelID   string     `json:"channel_id"`
	Name        string     `json:"name"`
	Description string     `json:"description"`
	StartsAt    time.Time  `json:"scheduled_start_time"`
	EndsAt      *time.Time `json:"scheduled_end_time"`
	Status      int        `json:"status"`
	UserCount   int        `json:"user_count"`
	Metadata    *struct {
		Location string `json:"location"`
	} `json:"entity_metadata"`
}

func (e discordEventAnswer) event(guildID string) DiscordEvent {
	event := DiscordEvent{
		ID: e.ID, Name: e.Name, Description: e.Description, StartsAt: e.StartsAt, EndsAt: e.EndsAt, ChannelID: e.ChannelID,
		Status: "scheduled", Interested: e.UserCount, URL: "https://discord.com/events/" + guildID + "/" + e.ID,
	}
	if e.Metadata != nil {
		event.Location = e.Metadata.Location
	}
	switch e.Status {
	case 2:
		event.Status = "active"
	case 3:
		event.Status = "completed"
	case 4:
		event.Status = "canceled"
	}
	return event
}

func discordEventsPath(guildID string) string {
	return "/guilds/" + url.PathEscape(guildID) + "/scheduled-events"
}

func discordEventError(err error) error {
	err = refusedWhen(err, "Give the PostMovo bot the permission Create Events in this Discord server. An event somebody else made needs Manage Events.", http.StatusForbidden)
	err = refusedWhen(err, "Discord refused the event. Check its times and its place; a server holds at most 100 coming events.", http.StatusBadRequest)
	return refusedWhen(err, "This Discord server has no such event.", http.StatusNotFound)
}

func (d *DiscordBotAdapter) ListEvents(ctx context.Context, guildID string) ([]DiscordEvent, error) {
	var answers []discordEventAnswer
	if err := d.discordSend(ctx, http.MethodGet, discordEventsPath(guildID)+"?with_user_count=true", nil, &answers); err != nil {
		return nil, discordEventError(err)
	}
	events := make([]DiscordEvent, len(answers))
	for i, answer := range answers {
		events[i] = answer.event(guildID)
	}
	slices.SortStableFunc(events, func(a, b DiscordEvent) int { return a.StartsAt.Compare(b.StartsAt) })
	return events, nil
}

func (d *DiscordBotAdapter) CreateEvent(ctx context.Context, guildID string, input DiscordEventChange) (DiscordEvent, error) {
	switch {
	case input.Name == nil || input.StartsAt == nil:
		return DiscordEvent{}, fmt.Errorf("%w: an event needs a name and a start", ErrOptionInput)
	case (input.Location == nil) == (input.ChannelID == nil):
		return DiscordEvent{}, fmt.Errorf("%w: an event needs either a location or a voice channel", ErrOptionInput)
	case input.Location != nil && input.EndsAt == nil:
		return DiscordEvent{}, fmt.Errorf("%w: an event with a location needs an end", ErrOptionInput)
	}
	return d.writeEvent(ctx, http.MethodPost, discordEventsPath(guildID), guildID, input)
}

func (d *DiscordBotAdapter) UpdateEvent(ctx context.Context, guildID, eventID string, input DiscordEventChange) (DiscordEvent, error) {
	if !discordSnowflake.MatchString(eventID) {
		return DiscordEvent{}, fmt.Errorf("%w: the event ID is wrong", ErrOptionInput)
	}
	if input == (DiscordEventChange{}) {
		return DiscordEvent{}, fmt.Errorf("%w: name something to change", ErrOptionInput)
	}
	if input.Location != nil && input.ChannelID != nil {
		return DiscordEvent{}, fmt.Errorf("%w: an event has a location or a voice channel, not both", ErrOptionInput)
	}
	return d.writeEvent(ctx, http.MethodPatch, discordEventsPath(guildID)+"/"+eventID, guildID, input)
}

func (d *DiscordBotAdapter) writeEvent(ctx context.Context, method, path, guildID string, input DiscordEventChange) (DiscordEvent, error) {
	payload, err := discordEventPayload(input)
	if err != nil {
		return DiscordEvent{}, err
	}
	if method == http.MethodPost {
		payload["privacy_level"] = 2 // Members of the server; Discord has no other.
	}
	if input.ChannelID != nil {
		if payload["entity_type"], err = d.eventChannelType(ctx, guildID, *input.ChannelID); err != nil {
			return DiscordEvent{}, err
		}
	}
	var answer discordEventAnswer
	if err := d.discordSend(ctx, method, path, payload, &answer); err != nil {
		return DiscordEvent{}, discordEventError(err)
	}
	if answer.ID == "" {
		return DiscordEvent{}, errors.New("discord event response has no id")
	}
	return answer.event(guildID), nil
}

func discordEventPayload(input DiscordEventChange) (map[string]any, error) {
	payload := map[string]any{}
	if input.Name != nil {
		name, err := discordEventText("name", *input.Name, discordEventNameMax)
		if err != nil {
			return nil, err
		}
		payload["name"] = name
	}
	if input.Description != nil {
		if utf8.RuneCountInString(*input.Description) > discordEventDescriptionMax {
			return nil, fmt.Errorf("%w: the description has at most %d characters", ErrOptionInput, discordEventDescriptionMax)
		}
		payload["description"] = *input.Description
		if *input.Description == "" {
			payload["description"] = nil
		}
	}
	if err := addDiscordEventTimes(payload, input); err != nil {
		return nil, err
	}
	if input.Location != nil {
		location, err := discordEventText("location", *input.Location, discordEventLocationMax)
		if err != nil {
			return nil, err
		}
		payload["entity_type"], payload["channel_id"] = discordEventElsewhere, nil
		payload["entity_metadata"] = map[string]string{"location": location}
	}
	if input.ChannelID != nil {
		payload["channel_id"], payload["entity_metadata"] = *input.ChannelID, nil
	}
	return payload, nil
}

func discordEventText(field, value string, limit int) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" || utf8.RuneCountInString(value) > limit {
		return "", fmt.Errorf("%w: the %s needs 1 to %d characters", ErrOptionInput, field, limit)
	}
	return value, nil
}

func addDiscordEventTimes(payload map[string]any, input DiscordEventChange) error {
	if input.StartsAt != nil {
		if !input.StartsAt.After(time.Now()) {
			return fmt.Errorf("%w: the start must be in the future", ErrOptionInput)
		}
		payload["scheduled_start_time"] = input.StartsAt.UTC().Format(time.RFC3339)
	}
	if input.EndsAt != nil {
		if input.StartsAt != nil && !input.EndsAt.After(*input.StartsAt) {
			return fmt.Errorf("%w: the end must come after the start", ErrOptionInput)
		}
		payload["scheduled_end_time"] = input.EndsAt.UTC().Format(time.RFC3339)
	}
	return nil
}

// eventChannelType looks the channel up in the server's own list: one bot
// serves every customer, so an ID alone does not say whose channel it is.
func (d *DiscordBotAdapter) eventChannelType(ctx context.Context, guildID, channelID string) (int, error) {
	var channels []discordChannel
	if err := d.discordSend(ctx, http.MethodGet, "/guilds/"+url.PathEscape(guildID)+"/channels", nil, &channels); err != nil {
		return 0, discordEventError(err)
	}
	for _, channel := range channels {
		if channel.ID != channelID {
			continue
		}
		switch channel.Type {
		case discordVoiceChannel:
			return discordEventInVoice, nil
		case discordStageChannel:
			return discordEventInStage, nil
		}
		break
	}
	return 0, fmt.Errorf("%w: channel_id must be a voice or stage channel of this server", ErrOptionInput)
}

// DeleteEvent takes an event off the server. One already gone counts as deleted.
func (d *DiscordBotAdapter) DeleteEvent(ctx context.Context, guildID, eventID string) error {
	if !discordSnowflake.MatchString(eventID) {
		return fmt.Errorf("%w: the event ID is wrong", ErrOptionInput)
	}
	err := d.discordSend(ctx, http.MethodDelete, discordEventsPath(guildID)+"/"+eventID, nil, nil)
	if discordHTTPStatus(err) == http.StatusNotFound {
		return nil
	}
	return discordEventError(err)
}

func (d *DiscordBotAdapter) ListRoles(ctx context.Context, guildID string) ([]DiscordRole, error) {
	server, err := d.permissionContext(ctx, guildID)
	if err != nil {
		return nil, refusedWhen(err, "The PostMovo bot is no longer in this Discord server. Connect it again.", http.StatusForbidden)
	}
	allowed := discordBasePermissions(server.guild, server.bot)&(discordPermissionAdministrator|discordPermissionManageRoles) != 0
	highest := 0
	for _, role := range server.guild.Roles {
		if slices.Contains(server.bot.Roles, role.ID) {
			highest = max(highest, role.Position)
		}
	}
	slices.SortStableFunc(server.guild.Roles, func(a, b discordRole) int { return b.Position - a.Position })
	roles := []DiscordRole{}
	for _, role := range server.guild.Roles {
		if role.ID == server.guild.ID {
			continue // @everyone
		}
		powers, parsed := discordRolePowers(role)
		entry := DiscordRole{ID: role.ID, Name: role.Name}
		switch {
		case role.Managed:
			entry.Unavailable = "Discord or another app manages this role."
		case !parsed || powers:
			entry.Unavailable = "This role can run the server. Give it in Discord."
		case !allowed:
			entry.Unavailable = "Give the PostMovo bot the permission Manage Roles in Discord."
		case role.Position >= highest:
			entry.Unavailable = "Move the PostMovo bot's role above this one in Discord."
		default:
			entry.Assignable = true
		}
		roles = append(roles, entry)
	}
	return roles, nil
}

// SetMemberRole gives one member a role or takes it away.
func (d *DiscordBotAdapter) SetMemberRole(ctx context.Context, guildID, userID, roleID string, member bool) error {
	if !discordSnowflake.MatchString(userID) {
		return fmt.Errorf("%w: the member ID is wrong", ErrOptionInput)
	}
	roles, err := d.ListRoles(ctx, guildID)
	if err != nil {
		return err
	}
	index := slices.IndexFunc(roles, func(role DiscordRole) bool { return role.ID == roleID })
	if index < 0 {
		return fmt.Errorf("%w: this Discord server has no such role", ErrOptionInput)
	}
	if !roles[index].Assignable {
		return &RefusedError{Message: roles[index].Unavailable}
	}
	method := http.MethodDelete
	if member {
		method = http.MethodPut
	}
	err = d.discordSend(ctx, method, "/guilds/"+url.PathEscape(guildID)+"/members/"+userID+"/roles/"+roleID, nil, nil)
	err = refusedWhen(err, "Discord does not let the PostMovo bot change this member's roles.", http.StatusForbidden)
	return refusedWhen(err, "This Discord server has no such member.", http.StatusNotFound)
}
