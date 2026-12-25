package commands

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"github.com/openpost/cli/internal/api"
)

const workspacePlaceholder = "{workspace_id}"

func newAPICmd() *cobra.Command {
	var parameters []string
	var body, key string
	cmd := &cobra.Command{
		Use: "api <method> <path>", Short: "Send any request to the PostMovo API", Args: cobra.ExactArgs(2),
		Long: "Send any request to the PostMovo API and print the answer. Use it for what has no command of its own.\n" +
			"`postmovo api list` finds the paths. " + workspacePlaceholder + " in the path, a query or the body becomes your workspace's ID.",
		Example: "postmovo api GET /publications -q workspace_id={workspace_id} --all\n" +
			"postmovo api PATCH /webhooks/wh_1 --body '{\"workspace_id\":\"{workspace_id}\",\"enabled\":false}'\n" +
			"postmovo api POST /tags --body @tag.json",
		RunE: func(cmd *cobra.Command, args []string) error {
			method, path, err := apiRequest(args[0], args[1])
			if err != nil {
				return err
			}
			data, err := apiBody(cmd, body)
			if err != nil {
				return err
			}
			all, _ := cmd.Flags().GetBool(allPagesFlag)
			if method == http.MethodGet && data != nil || method != http.MethodGet && all {
				return fmt.Errorf("--body does not go with GET, and --all goes only with GET")
			}
			query := url.Values{}
			for _, parameter := range parameters {
				name, value, found := strings.Cut(parameter, "=")
				if !found || name == "" {
					return fmt.Errorf("--query must be name=value")
				}
				query.Add(name, value)
			}
			cfg, client, err := authenticatedRuntime(cmd)
			if err != nil {
				return err
			}
			if apiNamesWorkspace(path, string(data), query) {
				id, err := activeWorkspaceID(cmd.Context(), cfg, client)
				if err != nil {
					return err
				}
				path = strings.ReplaceAll(path, workspacePlaceholder, url.PathEscape(id))
				if data != nil {
					data = []byte(strings.ReplaceAll(string(data), workspacePlaceholder, id))
				}
				for _, values := range query {
					for i := range values {
						values[i] = strings.ReplaceAll(values[i], workspacePlaceholder, id)
					}
				}
			}
			if len(query) > 0 {
				path += "?" + query.Encode()
			}
			if method == http.MethodDelete {
				ok, err := confirmMutation(cfg, fmt.Sprintf("Send DELETE %s?", path))
				if err != nil {
					return err
				}
				if !ok {
					printerFrom(cfg).Printf("Canceled.")
					return nil
				}
			}
			ctx, _ := listPages(cmd, 0)
			if key != "" {
				ctx = api.WithRequestKey(ctx, key)
			}
			answer, err := client.Raw(ctx, method, path, data)
			if err != nil {
				return err
			}
			if len(answer) > 0 && json.Valid(answer) {
				return printerFrom(cfg).PrintJSON(json.RawMessage(answer))
			}
			_, err = cfg.Stdout.Write(answer)
			return err
		},
	}
	cmd.Flags().StringArrayVarP(&parameters, "query", "q", nil, "query parameter as name=value; repeat for more")
	cmd.Flags().StringVar(&body, "body", "", "JSON to send, @file to read it from a file, or - for stdin")
	cmd.Flags().StringVar(&key, "idempotency-key", "", "name of this request, so a repeat does not write twice where the API supports it")
	addAllPagesFlag(cmd)
	cmd.AddCommand(newAPIListCmd())
	return cmd
}

func apiRequest(method, path string) (string, string, error) {
	method = strings.ToUpper(method)
	if !slices.Contains([]string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete}, method) {
		return "", "", fmt.Errorf("the method must be GET, POST, PUT, PATCH or DELETE")
	}
	for _, prefix := range []string{"/api/v1/", "/v1/"} {
		if rest, found := strings.CutPrefix(path, prefix); found {
			path = "/" + rest
		}
	}
	if !strings.HasPrefix(path, "/") || strings.ContainsAny(path, "?#") {
		return "", "", fmt.Errorf("the path must start with / and take its query from --query, for example /publications -q limit=5")
	}
	if slices.Contains(strings.Split(path, "/"), "..") {
		return "", "", fmt.Errorf("the path cannot go up with .. in it")
	}
	return method, path, nil
}

func apiBody(cmd *cobra.Command, value string) ([]byte, error) {
	var data []byte
	var err error
	switch {
	case value == "":
		return nil, nil
	case value == "-":
		data, err = io.ReadAll(cmd.InOrStdin())
	case strings.HasPrefix(value, "@"):
		data, err = os.ReadFile(value[1:])
	default:
		data = []byte(value)
	}
	if err != nil {
		return nil, err
	}
	data = plainText(data)
	if !json.Valid(data) {
		return nil, fmt.Errorf("--body must be JSON")
	}
	return data, nil
}

func apiNamesWorkspace(path, body string, query url.Values) bool {
	if strings.Contains(path+body, workspacePlaceholder) {
		return true
	}
	for _, values := range query {
		for _, value := range values {
			if strings.Contains(value, workspacePlaceholder) {
				return true
			}
		}
	}
	return false
}

type apiOperation struct {
	Method     string   `json:"method"`
	Path       string   `json:"path"`
	Summary    string   `json:"summary"`
	Parameters []string `json:"query,omitempty"`
}

func newAPIListCmd() *cobra.Command {
	return &cobra.Command{
		Use: "list [words...]", Short: "Find API requests by words of their path or summary",
		Long:    "Find API requests by words of their path or summary. Every word must match; --json also names the query parameters. The full description is in the API reference and in /openapi.json on the server.",
		Example: "postmovo api list webhook",
		RunE: func(cmd *cobra.Command, words []string) error {
			cfg, client, err := authenticatedRuntime(cmd)
			if err != nil {
				return err
			}
			_, spec, err := api.Call[struct {
				Paths map[string]map[string]json.RawMessage `json:"paths"`
			}](cmd.Context(), client, http.MethodGet, "/openapi.json", nil, nil)
			if err != nil {
				return err
			}
			found := []apiOperation{}
			for path, methods := range spec.Paths {
				for method, raw := range methods {
					var operation struct {
						Summary    string `json:"summary"`
						Parameters []struct {
							Name string `json:"name"`
							In   string `json:"in"`
						} `json:"parameters"`
					}
					if json.Unmarshal(raw, &operation) != nil || operation.Summary == "" {
						continue
					}
					entry := apiOperation{Method: strings.ToUpper(method), Path: path, Summary: operation.Summary}
					for _, parameter := range operation.Parameters {
						if parameter.In == "query" {
							entry.Parameters = append(entry.Parameters, parameter.Name)
						}
					}
					text := strings.ToLower(entry.Method + " " + path + " " + operation.Summary)
					if !slices.ContainsFunc(words, func(word string) bool { return !strings.Contains(text, strings.ToLower(word)) }) {
						found = append(found, entry)
					}
				}
			}
			slices.SortFunc(found, func(a, b apiOperation) int {
				return strings.Compare(a.Path+" "+a.Method, b.Path+" "+b.Method)
			})
			return printList(cfg, found, []string{"METHOD", "PATH", "WHAT IT DOES"}, "No request matches.", func(operation apiOperation) []string {
				return []string{operation.Method, operation.Path, operation.Summary}
			})
		},
	}
}
