package config

import (
	"errors"
	"net/url"
	"strings"
)

// PostmovoMCPURLEnv gives the MCP endpoint a host of its own, for example
// https://mcp.postmovo.com, which AI assistants use without a path. The app's
// own /mcp keeps answering, so assistants connected there go on working.
const PostmovoMCPURLEnv = "POSTMOVO_MCP_URL"

// PostmovoAPIURLEnv gives the HTTP API a host of its own, for example
// https://api.postmovo.com, where its version is the first part of the path:
// /v1/workspaces. The app's own /api/v1 keeps answering.
const PostmovoAPIURLEnv = "POSTMOVO_API_URL"

func loadPostmovoHost(env string) string {
	return strings.ToLower(strings.TrimRight(strings.TrimSpace(getEnvDefault(env, "")), "/"))
}

func (c *Config) validatePostmovoHosts() error {
	taken := []string{c.PublicURL, c.FrontendURL, c.UploadURL, c.MediaURL, "https://" + c.LinkSharedHost}
	for _, own := range []struct{ env, url string }{
		{PostmovoMCPURLEnv, c.PostmovoMCPURL},
		{PostmovoAPIURLEnv, c.PostmovoAPIURL},
	} {
		if own.url == "" {
			continue
		}
		origin, err := url.Parse(own.url)
		if err != nil || (origin.Scheme != "https" && origin.Scheme != "http") || origin.Host == "" ||
			origin.Scheme+"://"+origin.Host != own.url {
			return errors.New(own.env + " must be an absolute http(s) origin")
		}
		for _, other := range taken {
			if used, err := url.Parse(other); err == nil && strings.EqualFold(used.Host, origin.Host) {
				return errors.New(own.env + " must name a host that nothing else uses")
			}
		}
		taken = append(taken, own.url)
	}
	return nil
}
