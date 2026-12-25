package commands

import (
	"encoding/json"
	"slices"
	"strconv"
	"strings"

	"github.com/openpost/cli/internal/api"
	"github.com/spf13/cobra"
)

func newProviderCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "provider",
		Short: "Inspect provider availability and publishing support",
	}
	cmd.AddCommand(newProviderListCmd())
	cmd.AddCommand(newProviderReadinessCmd())
	cmd.AddCommand(newProviderCapabilitiesCmd())
	return cmd
}

func newProviderListCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List social providers available on the instance",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			cfg, client, err := authenticatedRuntime(cmd)
			if err != nil {
				return err
			}
			providers, err := client.ListAccountProviders(cmd.Context())
			if err != nil {
				return err
			}
			return printList(cfg, providers, []string{"PROVIDER", "NAME", "AUTH", "CONFIGURED", "STATUS"}, "No social providers are available on this instance.", func(provider api.ProviderInfo) []string {
				return []string{
					provider.Platform,
					emptyDash(provider.DisplayName),
					emptyDash(provider.AuthMode),
					yesNo(provider.Configured),
					emptyDash(provider.Status),
				}
			})
		},
	}
}

func newProviderReadinessCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "readiness",
		Short: "Inspect provider setup and blocking issues",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			cfg, client, workspaceID, err := workspaceRuntime(cmd)
			if err != nil {
				return err
			}
			providers, err := client.GetProviderReadiness(cmd.Context(), workspaceID)
			if err != nil {
				return err
			}
			return printList(cfg, providers, []string{"PROVIDER", "STATE", "APP", "ACCOUNTS", "BLOCKERS", "NEXT ACTION"}, "", func(provider api.ProviderReadiness) []string {
				return []string{
					provider.Provider,
					provider.State,
					provider.ConfiguredAppState,
					strconv.Itoa(provider.ConnectedAccounts),
					emptyDash(strings.Join(provider.BlockingIssues, ", ")),
					emptyDash(strings.Join(providerReadinessActions(provider), "; ")),
				}
			})
		},
	}
}

func providerReadinessActions(provider api.ProviderReadiness) []string {
	actions := make([]string, 0, 2)
	if provider.ConfiguredAppState == "missing" || slices.Contains(provider.BlockingIssues, "missing_configuration") {
		actions = append(actions, "Configure provider credentials for "+provider.Provider)
	}
	if slices.Contains(provider.BlockingIssues, "reconnect_required") ||
		slices.Contains(provider.BlockingIssues, "authorization_expired") ||
		slices.Contains(provider.BlockingIssues, "missing_scope") {
		actions = append(actions, "Reconnect the affected "+provider.Provider+" account")
	}
	if slices.Contains(provider.BlockingIssues, "disabled") {
		actions = append(actions, "Ask an instance administrator to re-enable "+provider.Provider)
	}
	if slices.Contains(provider.BlockingIssues, "readiness_evidence_unavailable") {
		actions = append(actions, "Retry after readiness evidence is available")
	}
	return actions
}

func newProviderCapabilitiesCmd() *cobra.Command {
	var (
		providerFilter string
		profileFilter  string
	)
	cmd := &cobra.Command{
		Use:   "capabilities",
		Short: "List provider publishing capabilities",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			cfg, client, err := authenticatedRuntime(cmd)
			if err != nil {
				return err
			}
			raw, catalog, err := client.ListCapabilities(cmd.Context())
			if err != nil {
				return err
			}
			filtered := catalog.Capabilities[:0]
			selected := make([]int, 0, len(catalog.Capabilities))
			for i, capability := range catalog.Capabilities {
				if providerFilter != "" && capability.Provider != providerFilter {
					continue
				}
				if profileFilter != "" && capability.Profile != profileFilter && capability.OutputProfile != profileFilter {
					continue
				}
				filtered = append(filtered, capability)
				selected = append(selected, i)
			}
			catalog.Capabilities = filtered

			p := printerFrom(cfg)
			if cfg.AsJSON {
				if providerFilter == "" && profileFilter == "" {
					return p.PrintJSON(raw)
				}
				document, err := filterCapabilityJSON(raw, selected)
				if err != nil {
					return err
				}
				return p.PrintJSON(document)
			}
			if len(catalog.Capabilities) == 0 {
				p.Printf("No publishing capabilities match the selected filters.")
				return nil
			}
			rows := make([][]string, 0, len(catalog.Capabilities))
			for _, capability := range catalog.Capabilities {
				rows = append(rows, []string{
					capability.Provider,
					capability.Profile,
					capability.OutputProfile,
					strings.Join(capability.Intents, ","),
					strings.Join(capability.MediaShapes, ","),
					formatOptionalInt(capability.TextLimit),
					strconv.Itoa(capability.Media.MaxCount),
					strconv.Itoa(len(capability.Settings)),
				})
			}
			p.Table([]string{"PROVIDER", "PROFILE", "OUTPUT", "INTENTS", "MEDIA", "TEXT LIMIT", "MAX MEDIA", "SETTINGS"}, rows)
			return nil
		},
	}
	cmd.Flags().StringVar(&providerFilter, "provider", "", "filter by provider key")
	cmd.Flags().StringVar(&profileFilter, "content-profile", "", "filter by input or output content profile")
	return cmd
}

// Preserve the full wire document for script callers, changing only the list
// of capabilities they selected. Typed table views know only a few columns.
func filterCapabilityJSON(raw json.RawMessage, selected []int) (map[string]json.RawMessage, error) {
	var document map[string]json.RawMessage
	if err := json.Unmarshal(raw, &document); err != nil {
		return nil, err
	}
	var items []json.RawMessage
	if err := json.Unmarshal(document["capabilities"], &items); err != nil {
		return nil, err
	}
	filtered := make([]json.RawMessage, 0, len(selected))
	for _, i := range selected {
		filtered = append(filtered, items[i])
	}
	encoded, err := json.Marshal(filtered)
	if err != nil {
		return nil, err
	}
	document["capabilities"] = encoded
	return document, nil
}

func formatOptionalInt(value int) string {
	if value == 0 {
		return "-"
	}
	return strconv.Itoa(value)
}
