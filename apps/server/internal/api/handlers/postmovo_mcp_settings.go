package handlers

import (
	"cmp"
	"context"
	"fmt"

	"github.com/danielgtaylor/huma/v2"

	"github.com/openpost/backend/internal/capabilities"
	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/platform"
)

const (
	mcpToolChannelSettings = "get_channel_settings"
	mcpToolChannelOptions  = "list_channel_options"
	mcpToolCreateOption    = "create_channel_option"
	// mcpInlineOptions is how many choices of one setting come with the settings;
	// list_channel_options pages through longer lists.
	mcpInlineOptions = 50
)

// SetChannelSettings gives the tools the REST handlers that know what a
// channel accepts. Without them the settings tools report as unavailable.
func (h *MCPHandler) SetChannelSettings(resolver *CapabilityResolverHandler, options *DestinationOptionsHandler) {
	h.channelResolver, h.channelOptions = resolver, options
}

// mcpChannelSetting is one key a post's settings may hold for a network.
type mcpChannelSetting struct {
	Key                  string                           `json:"key" doc:"Key in settings"`
	Label                string                           `json:"label"`
	Type                 string                           `json:"type"`
	Scope                string                           `json:"scope" doc:"destination: settings of the variant; segment: settings of one segment; media_item: settings of one media item"`
	Required             bool                             `json:"required"`
	Default              any                              `json:"default,omitempty"`
	Choices              []string                         `json:"choices,omitempty" doc:"The only values allowed"`
	OptionsSource        string                           `json:"options_source,omitempty" doc:"Pass to list_channel_options to find a value"`
	Constraints          capabilities.SettingConstraint   `json:"constraints"`
	NeedsSettings        []capabilities.SettingCondition  `json:"needs_settings,omitempty" doc:"Applies only while these settings match"`
	RequiredPolicy       string                           `json:"required_policy,omitempty"`
	Conflicts            []capabilities.SettingCondition  `json:"conflicts,omitempty"`
	DisabledWhen         []capabilities.SettingCondition  `json:"disabled_when,omitempty"`
	DisabledReason       string                           `json:"disabled_reason,omitempty"`
	OptionRules          []capabilities.SettingOptionRule `json:"option_rules,omitempty"`
	RequiresAnyOf        []string                         `json:"requires_any_of,omitempty"`
	RequiresAnyOfMessage string                           `json:"requires_any_of_message,omitempty"`
	Parent               string                           `json:"parent,omitempty"`
	Unavailable          string                           `json:"unavailable,omitempty" doc:"Why this channel cannot use it"`
	Help                 string                           `json:"help,omitempty"`
}

type mcpChannelSettings struct {
	AccountID     string                           `json:"account_id"`
	Platform      string                           `json:"platform"`
	PostingAs     string                           `json:"posting_as,omitempty"`
	OutputProfile string                           `json:"output_profile" doc:"Format these limits and settings belong to"`
	Formats       []capabilities.DestinationFormat `json:"formats" doc:"Formats the channel publishes; pass an output_profile to read its settings"`
	TextLimit     int                              `json:"text_limit,omitempty"`
	Content       capabilities.ContentConstraint   `json:"content"`
	Media         capabilities.MediaConstraint     `json:"media"`
	Settings      []mcpChannelSetting              `json:"settings"`
	Notices       []capabilities.SettingNotice     `json:"notices,omitempty"`
	Options       map[string][]capabilities.Option `json:"options,omitempty" doc:"Choices already known, by options_source; at most 50 each"`
}

type mcpChannelOptions struct {
	Options    []platform.DestinationOption `json:"options" doc:"Put value, not label, into the setting"`
	NextCursor string                       `json:"next_cursor,omitempty"`
}

func mcpChannelSettingsTools() []mcpPostMovoTool {
	account := mcpTextProperty("Channel to read, by its ID from list_accounts.")
	return []mcpPostMovoTool{
		{
			name: mcpToolChannelSettings, title: "Get channel settings", mode: mcpOperationQuery, openWorld: true,
			description: "Read what one channel accepts before writing a variant for it: its formats, text and media limits, and every settings key with its allowed values and the rules between settings, such as a Pinterest board, YouTube category or TikTok privacy level. Returns the settings of one format; without output_profile that is the channel's usual one. Where a setting has an options_source, find its value with list_channel_options.",
			status:      mcpToolStatus{Invoking: "Loading channel settings", Invoked: "Channel settings loaded"},
			properties: map[string]any{
				"account_id":     account,
				"output_profile": mcpTextProperty("Format to read, from formats of an earlier answer, for example instagram.reel."),
				"media_ids":      mcpIDListProperty(20, "Media the post will carry, from list_media. The channel then picks the format that fits it."),
			},
			required: []string{"account_id"},
			output:   mcpAuthoringSchema[mcpChannelSettings],
			run:      (*MCPHandler).readMCPChannelSettings,
		},
		{
			name: mcpToolChannelOptions, title: "List channel options", mode: mcpOperationQuery, openWorld: true,
			description: "Find the values of a setting that only the network knows: Pinterest boards and sections, YouTube playlists and categories, Discord channels and roles, locations and others. Returns each value with its label. Take source from options_source in get_channel_settings. Never guess a value.",
			status:      mcpToolStatus{Invoking: "Loading channel options", Invoked: "Channel options loaded"},
			properties: map[string]any{
				"account_id": account,
				"source":     mcpTextProperty("options_source of the setting, for example pinterest_boards."),
				"search":     map[string]any{"type": "string", "maxLength": 200, "description": "Words the label contains. Location searches need it."},
				"context":    mcpTextProperty("Value of the setting this one depends on, for example the board ID for pinterest_sections."),
				"region":     mcpTextProperty("Two-letter country code. Defaults to US."),
				"language":   mcpTextProperty("Language of the labels, such as en or zh-TW. Defaults to en."),
				"limit":      map[string]any{"type": "integer", "minimum": 1, "maximum": 100, "description": "Values to return. Defaults to 25."},
				"cursor":     mcpTextProperty("next_cursor of the previous answer. Repeat the other arguments unchanged."),
			},
			required: []string{"account_id", "source"},
			output:   mcpAuthoringSchema[mcpChannelOptions],
			run:      (*MCPHandler).listMCPChannelOptions,
		},
		{
			name: mcpToolCreateOption, title: "Create channel option", mode: mcpOperationExecute, openWorld: true,
			description: "Create a board on a Pinterest channel, or a section of a board. It exists on Pinterest at once and PostMovo cannot delete it, so ask the person first. Returns the value to put in a variant's settings. Look with list_channel_options first; use it again before repeating a call that failed.",
			status:      mcpToolStatus{Invoking: "Creating on the network", Invoked: "Created on the network"},
			properties: map[string]any{
				"account_id":  account,
				"source":      map[string]any{"type": "string", "enum": []string{"pinterest_boards", "pinterest_sections"}, "description": "What to create."},
				"name":        map[string]any{"type": "string", "minLength": 1, "maxLength": 180, "description": "Name people see: up to 50 characters for a board, 180 for a section."},
				"description": map[string]any{"type": "string", "maxLength": 500, "description": "Text about a board."},
				"secret":      map[string]any{"type": "boolean", "description": "Make a board only its owner can see. Defaults to false."},
				"context":     mcpTextProperty("Board ID a section belongs to."),
			},
			required: []string{"account_id", "source", "name"},
			output:   mcpAuthoringSchema[platform.DestinationOption],
			run:      (*MCPHandler).createMCPChannelOption,
		},
	}
}

func (h *MCPHandler) readMCPChannelSettings(ctx context.Context, args map[string]any) (any, string, error) {
	input, err := mcpToolInput[struct {
		WorkspaceID   string   `json:"workspace_id"`
		AccountID     string   `json:"account_id"`
		OutputProfile string   `json:"output_profile"`
		MediaIDs      []string `json:"media_ids"`
	}](args)
	if err != nil {
		return nil, "", err
	}
	if h.channelResolver == nil {
		return nil, "", errMCPChannelSettingsUnavailable()
	}
	if err := h.requireMCPChannel(ctx, input.WorkspaceID, input.AccountID); err != nil {
		return nil, "", err
	}
	request := &ResolveCapabilitiesInput{}
	request.Body.AccountIDs = []string{input.AccountID}
	segment := ResolveCapabilitySegmentInput{ID: "draft"}
	for _, id := range input.MediaIDs {
		segment.Media = append(segment.Media, ResolveCapabilityMediaInput{MediaID: id})
	}
	request.Body.Segments = []ResolveCapabilitySegmentInput{segment}
	if input.OutputProfile != "" {
		request.Body.RequestedOutputProfiles = map[string]string{input.AccountID: input.OutputProfile}
	}
	out, err := h.channelResolver.resolveCapabilities(ctx, request)
	if err != nil {
		return nil, "", err
	}
	if len(out.Body.Accounts) == 0 {
		return nil, "", huma.Error404NotFound("connected account not found")
	}
	settings := mcpSettingsFromCapability(out.Body.Accounts[0])
	if input.OutputProfile != "" && settings.OutputProfile != input.OutputProfile {
		return nil, "", huma.Error400BadRequest("This channel has no format " + input.OutputProfile + ". Read formats without output_profile.")
	}
	return settings, fmt.Sprintf("%d setting(s) for %s.", len(settings.Settings), settings.OutputProfile), nil
}

func mcpSettingsFromCapability(resolved ResolvedAccountCapability) mcpChannelSettings {
	settings := mcpChannelSettings{
		AccountID: resolved.AccountID, Platform: resolved.Provider, PostingAs: resolved.PostingAs,
		OutputProfile: resolved.OutputProfile, Formats: resolved.AvailableFormats,
		TextLimit: resolved.TextLimit, Content: resolved.Content, Media: resolved.Media,
		Settings: []mcpChannelSetting{}, Notices: resolved.Notices,
	}
	if settings.Formats == nil {
		settings.Formats = []capabilities.DestinationFormat{}
	}
	for _, group := range resolved.SettingGroups {
		for _, setting := range group.Settings {
			if setting.Legacy {
				continue
			}
			settings.Settings = append(settings.Settings, mcpChannelSetting{
				Key: setting.Key, Label: setting.Label, Type: setting.Type, Scope: setting.Scope, Required: setting.Required,
				Default: setting.Default, Choices: setting.Options, OptionsSource: setting.OptionsSource,
				Constraints: setting.Constraints, NeedsSettings: setting.Dependencies,
				Unavailable: setting.UnavailableReason, Help: setting.Help,
				RequiredPolicy: setting.RequiredPolicy, Conflicts: setting.Conflicts,
				DisabledWhen: setting.DisabledWhen, DisabledReason: setting.DisabledReason,
				OptionRules: setting.OptionRules, RequiresAnyOf: setting.RequiresAnyOf,
				RequiresAnyOfMessage: setting.RequiresAnyOfMessage, Parent: setting.Parent,
			})
		}
	}
	for source, options := range resolved.DynamicOptions {
		if settings.Options == nil {
			settings.Options = map[string][]capabilities.Option{}
		}
		settings.Options[source] = options[:min(len(options), mcpInlineOptions)]
	}
	return settings
}

func (h *MCPHandler) listMCPChannelOptions(ctx context.Context, args map[string]any) (any, string, error) {
	input, err := mcpToolInput[struct {
		WorkspaceID string `json:"workspace_id"`
		AccountID   string `json:"account_id"`
		Source      string `json:"source"`
		Search      string `json:"search"`
		Context     string `json:"context"`
		Region      string `json:"region"`
		Language    string `json:"language"`
		Limit       int    `json:"limit"`
		Cursor      string `json:"cursor"`
	}](args)
	if err != nil {
		return nil, "", err
	}
	if h.channelOptions == nil {
		return nil, "", errMCPChannelSettingsUnavailable()
	}
	if err := h.requireMCPChannel(ctx, input.WorkspaceID, input.AccountID); err != nil {
		return nil, "", err
	}
	out, err := h.channelOptions.searchPublishingOptions(ctx, &PublishingOptionsInput{
		AccountID: input.AccountID, Source: input.Source, Search: input.Search, Context: input.Context,
		Region: cmp.Or(input.Region, "US"), Locale: cmp.Or(input.Language, "en"), Limit: input.Limit, Cursor: input.Cursor,
	})
	if err != nil {
		return nil, "", err
	}
	list := mcpChannelOptions{Options: out.Body.Options, NextCursor: out.Body.NextCursor}
	if list.Options == nil {
		list.Options = []platform.DestinationOption{}
	}
	return list, fmt.Sprintf("%d option(s).", len(list.Options)), nil
}

func (h *MCPHandler) createMCPChannelOption(ctx context.Context, args map[string]any) (any, string, error) {
	input, err := mcpToolInput[struct {
		WorkspaceID string `json:"workspace_id"`
		AccountID   string `json:"account_id"`
		Source      string `json:"source"`
		Name        string `json:"name"`
		Description string `json:"description"`
		Secret      bool   `json:"secret"`
		Context     string `json:"context"`
	}](args)
	if err != nil {
		return nil, "", err
	}
	if h.channelOptions == nil {
		return nil, "", errMCPChannelSettingsUnavailable()
	}
	if err := h.requireMCPChannel(ctx, input.WorkspaceID, input.AccountID); err != nil {
		return nil, "", err
	}
	request := &CreatePublishingOptionInput{AccountID: input.AccountID, Source: input.Source}
	request.Body.Name, request.Body.Description = input.Name, input.Description
	request.Body.Secret, request.Body.Context = input.Secret, input.Context
	out, err := h.channelOptions.createPublishingOption(ctx, request)
	if err != nil {
		return nil, "", err
	}
	return out.Body, fmt.Sprintf("Created %s.", out.Body.Label), nil
}

// requireMCPChannel keeps a call inside the workspace it names; the REST
// handlers then check what the person may do there.
func (h *MCPHandler) requireMCPChannel(ctx context.Context, workspaceID, accountID string) error {
	found, err := h.db.NewSelect().Model((*models.SocialAccount)(nil)).
		Where("id = ? AND workspace_id = ?", accountID, workspaceID).Exists(ctx)
	if err != nil {
		return huma.Error500InternalServerError("failed to load the channel")
	}
	if !found {
		return huma.Error404NotFound("This workspace has no such channel. Take the ID from list_accounts.")
	}
	return nil
}

func errMCPChannelSettingsUnavailable() error {
	return huma.Error503ServiceUnavailable("Channel settings are unavailable.")
}
