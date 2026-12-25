package commands

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/openpost/cli/internal/api"
)

type channelOption struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

type channelSetting struct {
	Key           string   `json:"key"`
	Type          string   `json:"type"`
	Scope         string   `json:"scope"`
	Required      bool     `json:"required"`
	Legacy        bool     `json:"legacy"`
	Options       []string `json:"options"`
	OptionsSource string   `json:"options_source"`
}

type channelCapability struct {
	AccountID        string `json:"account_id"`
	Provider         string `json:"provider"`
	OutputProfile    string `json:"output_profile"`
	TextLimit        int    `json:"text_limit"`
	AvailableFormats []struct {
		OutputProfile string `json:"output_profile"`
	} `json:"available_formats"`
	SettingGroups []struct {
		Settings []channelSetting `json:"settings"`
	} `json:"setting_groups"`
}

func newAccountSettingsCmd() *cobra.Command {
	var format, media string
	cmd := &cobra.Command{
		Use: "settings <account>", Short: "Show the formats, limits and settings an account accepts", Args: cobra.ExactArgs(1),
		Long: "Show what one account accepts: its formats, its text limit and every key that\n" +
			"`settings` of a variant may hold. VALUES lists the only values allowed; where it\n" +
			"names a source, find the value with `account options <account> <source>`.\n" +
			"SCOPE says where the key belongs: destination is the variant, segment is one part\n" +
			"of its text, media_item is one file.",
		Example: "postmovo account settings my-pinterest --format pinterest.image_pin",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, client, workspaceID, err := workspaceRuntime(cmd)
			if err != nil {
				return err
			}
			accountID, err := resolveAccount(cmd, client, workspaceID, args[0])
			if err != nil {
				return err
			}
			attached := []map[string]string{}
			for _, id := range splitCSV(media) {
				attached = append(attached, map[string]string{"media_id": id})
			}
			request := map[string]any{
				"account_ids": []string{accountID},
				"segments":    []map[string]any{{"id": "draft", "media": attached}},
			}
			if format != "" {
				request["requested_output_profiles"] = map[string]string{accountID: format}
			}
			_, resolved, err := api.Call[struct {
				Accounts []json.RawMessage `json:"accounts"`
			}](api.WithoutWriteTrace(cmd.Context()), client, http.MethodPost, "/capabilities/resolve", nil, request)
			if err != nil {
				return err
			}
			if len(resolved.Accounts) == 0 {
				return fmt.Errorf("account %q was not found", args[0])
			}
			var capability channelCapability
			if err := json.Unmarshal(resolved.Accounts[0], &capability); err != nil {
				return fmt.Errorf("decode response: %w", err)
			}
			formats := make([]string, len(capability.AvailableFormats))
			for i, available := range capability.AvailableFormats {
				formats[i] = available.OutputProfile
			}
			if format != "" && capability.OutputProfile != format {
				return fmt.Errorf("%s has no format %s; it has %s", args[0], format, strings.Join(formats, ", "))
			}
			p := printerFrom(cfg)
			if cfg.AsJSON {
				return p.PrintJSON(resolved.Accounts[0])
			}
			p.Printf("Format %s (all: %s)", capability.OutputProfile, strings.Join(formats, ", "))
			if capability.TextLimit > 0 {
				p.Printf("Text limit %d", capability.TextLimit)
			}
			rows := [][]string{}
			for _, group := range capability.SettingGroups {
				for _, setting := range group.Settings {
					if setting.Legacy {
						continue
					}
					values := strings.Join(setting.Options, ", ")
					if setting.OptionsSource != "" {
						values = "source " + setting.OptionsSource
					}
					rows = append(rows, []string{setting.Key, setting.Type, setting.Scope, yesNo(setting.Required), emptyDash(values)})
				}
			}
			p.Table([]string{"KEY", "TYPE", "SCOPE", "REQUIRED", "VALUES"}, rows)
			return nil
		},
	}
	cmd.Flags().StringVar(&format, "format", "", "format to show, for example instagram.reel; the account's usual one when omitted")
	cmd.Flags().StringVar(&media, "media", "", "comma-separated media IDs the post will carry, to pick the format that fits them")
	return cmd
}

func newAccountOptionsCmd() *cobra.Command {
	var search, parent, region, language, cursor string
	var limit int
	cmd := &cobra.Command{
		Use: "options <account> <source>", Short: "Find boards, playlists, categories and other values from a network", Args: cobra.ExactArgs(2),
		Long:    "Find the values of a setting that only the network knows. The sources are in `account settings <account>`.",
		Example: "postmovo account options my-pinterest pinterest_boards --search recipes",
		RunE: func(cmd *cobra.Command, args []string) error {
			if limit < 1 || limit > 100 {
				return fmt.Errorf("--limit must be from 1 to 100")
			}
			cfg, client, workspaceID, err := workspaceRuntime(cmd)
			if err != nil {
				return err
			}
			accountID, err := resolveAccount(cmd, client, workspaceID, args[0])
			if err != nil {
				return err
			}
			ctx, size := listPages(cmd, limit)
			query := url.Values{"limit": {strconv.Itoa(size)}}
			for name, value := range map[string]string{"search": search, "context": parent, "region": region, "locale": language, "cursor": cursor} {
				if value != "" {
					query.Set(name, value)
				}
			}
			raw, page, err := api.Call[struct {
				Options    []channelOption `json:"options"`
				NextCursor string          `json:"next_cursor"`
			}](ctx, client, http.MethodGet, "/accounts/"+url.PathEscape(accountID)+"/publishing-options/"+url.PathEscape(args[1]), query, nil)
			if err != nil {
				return err
			}
			rows := make([][]string, len(page.Options))
			for i, option := range page.Options {
				rows[i] = []string{option.Value, option.Label}
			}
			if err := printerFrom(cfg).ResultTable(raw, []string{"VALUE", "LABEL"}, rows); err != nil {
				return err
			}
			if !cfg.AsJSON && page.NextCursor != "" {
				printerFrom(cfg).Printf("Next page: --cursor %s", page.NextCursor)
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&search, "search", "", "words the label contains")
	cmd.Flags().StringVar(&parent, "context", "", "value of the setting this one depends on, such as the board of a section")
	cmd.Flags().StringVar(&region, "region", "", "two-letter country code; US when omitted")
	cmd.Flags().StringVar(&language, "language", "", "language of the labels; en when omitted")
	cmd.Flags().IntVar(&limit, "limit", 25, "values to return, from 1 to 100")
	cmd.Flags().StringVar(&cursor, "cursor", "", "continue after the previous page")
	addAllPagesFlag(cmd)
	return cmd
}

func newAccountCreateOptionCmd() *cobra.Command {
	var board, description string
	var secret bool
	cmd := &cobra.Command{
		Use: "create-option <account> <source> <name>", Short: "Create a Pinterest board or a section of one", Args: cobra.ExactArgs(3),
		Long:    "Create a Pinterest board, or a section of one, on the network at once. The source is pinterest_boards or pinterest_sections. The answer has the value for a post's settings. Delete it on Pinterest; PostMovo can't.",
		Example: "postmovo account create-option my-pinterest pinterest_boards \"Winter recipes\"\npostmovo account create-option my-pinterest pinterest_sections Soups --board 549755885175",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, client, workspaceID, err := workspaceRuntime(cmd)
			if err != nil {
				return err
			}
			accountID, err := resolveAccount(cmd, client, workspaceID, args[0])
			if err != nil {
				return err
			}
			body := map[string]any{"name": args[2]}
			for name, value := range map[string]string{"context": board, "description": description} {
				if value != "" {
					body[name] = value
				}
			}
			if secret {
				body["secret"] = true
			}
			raw, option, err := api.Call[channelOption](cmd.Context(), client, http.MethodPost, "/accounts/"+url.PathEscape(accountID)+"/publishing-options/"+url.PathEscape(args[1]), nil, body)
			if err != nil {
				return err
			}
			return printerFrom(cfg).ResultTable(raw, []string{"VALUE", "LABEL"}, [][]string{{option.Value, option.Label}})
		},
	}
	cmd.Flags().StringVar(&board, "board", "", "ID of the board a section belongs to")
	cmd.Flags().StringVar(&description, "description", "", "text about a board")
	cmd.Flags().BoolVar(&secret, "secret", false, "make a board only its owner can see")
	return cmd
}
