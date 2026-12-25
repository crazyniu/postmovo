package commands

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/spf13/cobra"

	"github.com/openpost/cli/internal/api"
)

type discordEvent struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	StartsAt   string `json:"starts_at"`
	EndsAt     string `json:"ends_at"`
	Location   string `json:"location"`
	ChannelID  string `json:"channel_id"`
	Status     string `json:"status"`
	Interested int    `json:"interested"`
	URL        string `json:"url"`
}

func newDiscordCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use: "discord", Short: "Run the events and member roles of a Discord server",
		Long: "Run the events and member roles of a Discord server. The account must be connected with the PostMovo bot, not with a webhook.",
	}
	event := &cobra.Command{Use: "event", Short: "Create, change and delete events"}
	event.AddCommand(newDiscordEventSaveCmd(false), newDiscordEventSaveCmd(true), newDiscordEventDeleteCmd())
	role := &cobra.Command{Use: "role", Short: "Give a member a role, or take it away"}
	role.AddCommand(newDiscordRoleCmd(true), newDiscordRoleCmd(false))
	cmd.AddCommand(newDiscordEventsCmd(), event, newDiscordRolesCmd(), role)
	return cmd
}

func discordPath(accountID, rest string) string {
	return "/accounts/" + url.PathEscape(accountID) + "/discord/" + rest
}

func newDiscordEventsCmd() *cobra.Command {
	return &cobra.Command{
		Use: "events <account>", Short: "List the coming and running events of a server", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, client, workspaceID, err := workspaceRuntime(cmd)
			if err != nil {
				return err
			}
			accountID, err := resolveAccount(cmd, client, workspaceID, args[0])
			if err != nil {
				return err
			}
			raw, list, err := api.Call[struct {
				Events []discordEvent `json:"events"`
			}](cmd.Context(), client, http.MethodGet, discordPath(accountID, "events"), nil, nil)
			if err != nil {
				return err
			}
			rows := make([][]string, len(list.Events))
			for i, event := range list.Events {
				place := event.Location
				if event.ChannelID != "" {
					place = "channel " + event.ChannelID
				}
				rows[i] = []string{event.ID, event.Name, event.StartsAt, event.Status, strconv.Itoa(event.Interested), emptyDash(place)}
			}
			return printerFrom(cfg).ResultTable(raw, []string{"ID", "NAME", "STARTS", "STATUS", "INTERESTED", "PLACE"}, rows)
		},
	}
}

func newDiscordEventSaveCmd(update bool) *cobra.Command {
	var name, description, start, end, location, channel string
	cmd := &cobra.Command{
		Use: "create <account> <name>", Short: "Create an event", Args: cobra.ExactArgs(2),
		Long: "Create an event that members see at once. Give --location and --end for an event\n" +
			"outside Discord, or --channel for one in a voice or stage channel.",
		Example: "postmovo discord event create community \"Launch party\" --start \"2027-01-15T18:00:00+01:00\" --end \"2027-01-15T20:00:00+01:00\" --location https://example.com/live",
	}
	method := http.MethodPost
	if update {
		method = http.MethodPatch
		cmd.Use, cmd.Short, cmd.Args = "update <account> <event-id>", "Change an event", cobra.ExactArgs(2)
		cmd.Long, cmd.Example = "Change an event. Only what you name changes.", "postmovo discord event update community <event-id> --start \"2027-01-16T18:00:00+01:00\" --end \"2027-01-16T20:00:00+01:00\""
		cmd.Flags().StringVar(&name, "name", "", "new name")
	}
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		cfg, client, workspaceID, settings, err := postRuntime(cmd)
		if err != nil {
			return err
		}
		accountID, err := resolveAccount(cmd, client, workspaceID, args[0])
		if err != nil {
			return err
		}
		body, path := map[string]any{}, discordPath(accountID, "events")
		if update {
			path += "/" + url.PathEscape(args[1])
		} else {
			body["name"] = args[1]
		}
		for flag, field := range map[string]struct{ key, value string }{
			"name": {"name", name}, "description": {"description", description}, "location": {"location", location}, "channel": {"channel_id", channel},
		} {
			if cmd.Flags().Changed(flag) {
				body[field.key] = field.value
			}
		}
		for flag, field := range map[string]struct{ key, value string }{"start": {"starts_at", start}, "end": {"ends_at", end}} {
			if !cmd.Flags().Changed(flag) {
				continue
			}
			moment, label, err := parseScheduleFlag(cmd, client, workspaceID, field.value, settings.Timezone)
			if err != nil {
				return fmt.Errorf("--%s: %w", flag, err)
			}
			// Unlike a post, an event cannot use the draft alias or clear
			// a time by omitting it from an update that explicitly names it.
			if moment == nil {
				return fmt.Errorf("--%s must name an event time", flag)
			}
			if err := confirmNaturalSchedule(cfg.Yes, moment, label); err != nil {
				return err
			}
			body[field.key] = moment.Format(time.RFC3339)
		}
		if len(body) == 0 {
			return errors.New("name something to change, for example --start")
		}
		raw, event, err := api.Call[discordEvent](cmd.Context(), client, method, path, nil, body)
		if err != nil {
			return err
		}
		return printerFrom(cfg).Resultf(raw, "Event %s (%s) starts %s: %s", event.Name, event.ID, event.StartsAt, event.URL)
	}
	cmd.Flags().StringVar(&description, "description", "", "what the event is about, up to 1000 characters")
	cmd.Flags().StringVar(&start, "start", "", "start, as a time or in natural language")
	cmd.Flags().StringVar(&end, "end", "", "end; an event with a location needs one")
	cmd.Flags().StringVar(&location, "location", "", "place or link of an event outside Discord, up to 100 characters")
	cmd.Flags().StringVar(&channel, "channel", "", "ID of the voice or stage channel to hold the event in")
	cmd.MarkFlagsMutuallyExclusive("location", "channel")
	if !update {
		_ = cmd.MarkFlagRequired("start")
	}
	return cmd
}

func newDiscordEventDeleteCmd() *cobra.Command {
	return &cobra.Command{
		Use: "delete <account> <event-id>", Short: "Delete an event for good", Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, client, workspaceID, err := workspaceRuntime(cmd)
			if err != nil {
				return err
			}
			accountID, err := resolveAccount(cmd, client, workspaceID, args[0])
			if err != nil {
				return err
			}
			ok, err := confirmMutation(cfg, fmt.Sprintf("Delete event %s from Discord for good?", args[1]))
			if err != nil {
				return err
			}
			if !ok {
				printerFrom(cfg).Printf("Canceled.")
				return nil
			}
			if _, _, err := api.Call[struct{}](cmd.Context(), client, http.MethodDelete, discordPath(accountID, "events/"+url.PathEscape(args[1])), nil, nil); err != nil {
				return err
			}
			return printerFrom(cfg).Resultf(map[string]string{"id": args[1], "status": "deleted"}, "Deleted event %s.", args[1])
		},
	}
}

func newDiscordRolesCmd() *cobra.Command {
	return &cobra.Command{
		Use: "roles <account>", Short: "List the roles of a server and which ones PostMovo can give", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, client, workspaceID, err := workspaceRuntime(cmd)
			if err != nil {
				return err
			}
			accountID, err := resolveAccount(cmd, client, workspaceID, args[0])
			if err != nil {
				return err
			}
			raw, list, err := api.Call[struct {
				Roles []struct {
					ID          string `json:"id"`
					Name        string `json:"name"`
					Assignable  bool   `json:"assignable"`
					Unavailable string `json:"unavailable"`
				} `json:"roles"`
			}](cmd.Context(), client, http.MethodGet, discordPath(accountID, "roles"), nil, nil)
			if err != nil {
				return err
			}
			rows := make([][]string, len(list.Roles))
			for i, role := range list.Roles {
				rows[i] = []string{role.ID, role.Name, yesNo(role.Assignable), emptyDash(role.Unavailable)}
			}
			return printerFrom(cfg).ResultTable(raw, []string{"ID", "NAME", "CAN GIVE", "WHY NOT"}, rows)
		},
	}
}

func newDiscordRoleCmd(add bool) *cobra.Command {
	cmd := &cobra.Command{
		Use: "add <account> <member-id> <role-id>", Short: "Give a member a role", Args: cobra.ExactArgs(3),
		Long: "Give a member a role. It needs a workspace admin. Find the member with\n`account options <account> discord_members --search <name>` and the role with `discord roles`.",
	}
	method, done := http.MethodPut, "Member %s now has role %s."
	if !add {
		cmd.Use, cmd.Short, cmd.Long = "remove <account> <member-id> <role-id>", "Take a role from a member", "Take a role from a member. It needs a workspace admin."
		method, done = http.MethodDelete, "Member %s no longer has role %s."
	}
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		cfg, client, workspaceID, err := workspaceRuntime(cmd)
		if err != nil {
			return err
		}
		accountID, err := resolveAccount(cmd, client, workspaceID, args[0])
		if err != nil {
			return err
		}
		path := discordPath(accountID, "members/"+url.PathEscape(args[1])+"/roles/"+url.PathEscape(args[2]))
		if _, _, err := api.Call[struct{}](cmd.Context(), client, method, path, nil, nil); err != nil {
			return err
		}
		return printerFrom(cfg).Resultf(map[string]any{"user_id": args[1], "role_id": args[2], "member": add}, done, args[1], args[2])
	}
	return cmd
}
