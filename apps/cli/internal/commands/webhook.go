package commands

import (
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/openpost/cli/internal/api"
)

type webhook struct {
	ID             string   `json:"id"`
	Name           string   `json:"name"`
	URL            string   `json:"url"`
	Events         []string `json:"events"`
	Enabled        bool     `json:"enabled"`
	Failing        bool     `json:"failing"`
	LastDeliveryAt string   `json:"last_delivery_at"`
	Secret         string   `json:"secret"`
}

var webhookHeader = []string{"ID", "NAME", "ENABLED", "FAILING", "EVENTS", "URL"}

func (w webhook) row() []string {
	return []string{w.ID, emptyDash(w.Name), yesNo(w.Enabled), yesNo(w.Failing), strings.Join(w.Events, ","), w.URL}
}

func newWebhookCmd() *cobra.Command {
	cmd := &cobra.Command{Use: "webhook", Short: "Send events to your own server"}
	cmd.AddCommand(newWebhookListCmd(), newWebhookCreateCmd(), newWebhookUpdateCmd(),
		newWorkspaceDeleteCmd("delete <webhook-id>", "Delete a webhook", "webhook", "webhooks", nil),
		newWebhookDeliveriesCmd(), newWebhookResendCmd(), newWebhookTestCmd(), newWebhookSecretCmd())
	return cmd
}

func newWebhookListCmd() *cobra.Command {
	return &cobra.Command{
		Use: "list", Short: "List webhooks and the events they can receive", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			cfg, client, workspaceID, err := workspaceRuntime(cmd)
			if err != nil {
				return err
			}
			raw, list, err := api.Call[struct {
				Events   []string  `json:"events"`
				Webhooks []webhook `json:"webhooks"`
			}](cmd.Context(), client, http.MethodGet, "/webhooks", url.Values{"workspace_id": {workspaceID}}, nil)
			if err != nil {
				return err
			}
			rows := make([][]string, len(list.Webhooks))
			for i, hook := range list.Webhooks {
				rows[i] = hook.row()
			}
			p := printerFrom(cfg)
			if err := p.ResultTable(raw, webhookHeader, rows); err != nil {
				return err
			}
			if !cfg.AsJSON {
				p.Printf("Events: %s", strings.Join(list.Events, ", "))
			}
			return nil
		},
	}
}

func newWebhookCreateCmd() *cobra.Command {
	var name string
	var events []string
	cmd := &cobra.Command{
		Use: "create <url>", Short: "Create a webhook and show its signing secret once", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, client, workspaceID, err := workspaceRuntime(cmd)
			if err != nil {
				return err
			}
			raw, hook, err := api.Call[webhook](cmd.Context(), client, http.MethodPost, "/webhooks", nil, map[string]any{"workspace_id": workspaceID, "name": name, "url": args[0], "events": events})
			if err != nil {
				return err
			}
			return printerFrom(cfg).Resultf(raw, "Created webhook %s.\nSigning secret, shown only now: %s", hook.ID, hook.Secret)
		},
	}
	cmd.Flags().StringVar(&name, "name", "", "what to call it")
	cmd.Flags().StringSliceVar(&events, "events", nil, "comma-separated events from 'webhook list'")
	_ = cmd.MarkFlagRequired("events")
	return cmd
}

func newWebhookUpdateCmd() *cobra.Command {
	var address, name string
	var events []string
	var enable, disable bool
	cmd := &cobra.Command{
		Use: "update <webhook-id>", Short: "Change, enable or disable a webhook", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if !anyChanged(cmd, "name", "url", "events", "enable", "disable") {
				return fmt.Errorf("at least one update flag is required")
			}
			cfg, client, workspaceID, err := workspaceRuntime(cmd)
			if err != nil {
				return err
			}
			body := map[string]any{"workspace_id": workspaceID}
			if cmd.Flags().Changed("name") {
				body["name"] = name
			}
			if address != "" {
				body["url"] = address
			}
			if len(events) > 0 {
				body["events"] = events
			}
			if enable || disable {
				body["enabled"] = enable
			}
			raw, hook, err := api.Call[webhook](cmd.Context(), client, http.MethodPatch, workspaceItemPath("webhooks", args[0]), nil, body)
			if err != nil {
				return err
			}
			return printerFrom(cfg).ResultTable(raw, webhookHeader, [][]string{hook.row()})
		},
	}
	cmd.Flags().StringVar(&name, "name", "", "new name")
	cmd.Flags().StringVar(&address, "url", "", "new address")
	cmd.Flags().StringSliceVar(&events, "events", nil, "comma-separated events; replaces the present ones")
	cmd.Flags().BoolVar(&enable, "enable", false, "send events again")
	cmd.Flags().BoolVar(&disable, "disable", false, "stop sending events")
	cmd.MarkFlagsMutuallyExclusive("enable", "disable")
	return cmd
}

type webhookDelivery struct {
	ID             string `json:"id"`
	EventType      string `json:"event_type"`
	Status         string `json:"status"`
	AttemptCount   int    `json:"attempt_count"`
	ResponseStatus int    `json:"response_status"`
	CreatedAt      string `json:"created_at"`
	LastError      string `json:"last_error"`
}

func newWebhookDeliveriesCmd() *cobra.Command {
	var webhookID string
	var limit int
	cmd := &cobra.Command{
		Use: "deliveries", Short: "List events sent and what your server answered", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			cfg, client, workspaceID, err := workspaceRuntime(cmd)
			if err != nil {
				return err
			}
			query := url.Values{"workspace_id": {workspaceID}, "limit": {strconv.Itoa(limit)}}
			if webhookID != "" {
				query.Set("webhook_id", webhookID)
			}
			raw, list, err := api.Call[struct {
				Deliveries []webhookDelivery `json:"deliveries"`
			}](cmd.Context(), client, http.MethodGet, "/webhooks/deliveries", query, nil)
			if err != nil {
				return err
			}
			rows := make([][]string, len(list.Deliveries))
			for i, delivery := range list.Deliveries {
				answer := "-"
				if delivery.ResponseStatus > 0 {
					answer = strconv.Itoa(delivery.ResponseStatus)
				}
				rows[i] = []string{delivery.ID, delivery.CreatedAt, delivery.EventType, delivery.Status, strconv.Itoa(delivery.AttemptCount), answer, emptyDash(preview(delivery.LastError, 60))}
			}
			return printerFrom(cfg).ResultTable(raw, []string{"ID", "CREATED", "EVENT", "STATUS", "ATTEMPTS", "ANSWER", "ERROR"}, rows)
		},
	}
	cmd.Flags().StringVar(&webhookID, "webhook-id", "", "only this webhook")
	cmd.Flags().IntVar(&limit, "limit", 20, "deliveries to list, from 1 to 100")
	return cmd
}

func newWebhookResendCmd() *cobra.Command {
	return &cobra.Command{
		Use: "resend <delivery-id>", Short: "Send an event again", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, client, workspaceID, err := workspaceRuntime(cmd)
			if err != nil {
				return err
			}
			raw, delivery, err := api.Call[webhookDelivery](cmd.Context(), client, http.MethodPost, "/webhooks/deliveries/"+url.PathEscape(args[0])+"/resend", nil, map[string]string{"workspace_id": workspaceID})
			if err != nil {
				return err
			}
			return printerFrom(cfg).Resultf(raw, "%s\t%s", delivery.ID, delivery.Status)
		},
	}
}

func newWebhookTestCmd() *cobra.Command {
	return &cobra.Command{
		Use: "test <webhook-id>", Short: "Send a signed test event now and show what your server answered", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, client, workspaceID, err := workspaceRuntime(cmd)
			if err != nil {
				return err
			}
			raw, delivery, err := api.Call[webhookDelivery](cmd.Context(), client, http.MethodPost, workspaceItemPath("webhooks", args[0])+"/test", nil, map[string]string{"workspace_id": workspaceID})
			if err != nil {
				return err
			}
			if delivery.Status != "delivered" {
				return fmt.Errorf("the test event did not arrive: %s", firstNonEmpty(delivery.LastError, delivery.Status))
			}
			return printerFrom(cfg).Resultf(raw, "Your server answered with status %d.", delivery.ResponseStatus)
		},
	}
}

func newWebhookSecretCmd() *cobra.Command {
	return &cobra.Command{
		Use: "new-secret <webhook-id>", Short: "Replace the signing secret and show the new one once", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, client, workspaceID, err := workspaceRuntime(cmd)
			if err != nil {
				return err
			}
			raw, hook, err := api.Call[webhook](cmd.Context(), client, http.MethodPost, workspaceItemPath("webhooks", args[0])+"/secret", nil, map[string]string{"workspace_id": workspaceID})
			if err != nil {
				return err
			}
			return printerFrom(cfg).Resultf(raw, "New signing secret, shown only now: %s\nThe old one no longer signs requests.", hook.Secret)
		},
	}
}
