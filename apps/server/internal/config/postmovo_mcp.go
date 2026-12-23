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

func loadPostmovoMCPURL() string {
	return strings.ToLower(strings.TrimRight(strings.TrimSpace(getEnvDefault(PostmovoMCPURLEnv, "")), "/"))
}

func (c *Config) validatePostmovoMCPURL() error {
	if c.PostmovoMCPURL == "" {
		return nil
	}
	endpoint, err := url.Parse(c.PostmovoMCPURL)
	if err != nil || (endpoint.Scheme != "https" && endpoint.Scheme != "http") || endpoint.Host == "" ||
		endpoint.Scheme+"://"+endpoint.Host != c.PostmovoMCPURL {
		return errors.New(PostmovoMCPURLEnv + " must be an absolute http(s) origin")
	}
	for _, other := range []string{c.PublicURL, c.FrontendURL, c.UploadURL, c.MediaURL, "https://" + c.LinkSharedHost} {
		if taken, err := url.Parse(other); err == nil && strings.EqualFold(taken.Host, endpoint.Host) {
			return errors.New(PostmovoMCPURLEnv + " must name a host that nothing else uses")
		}
	}
	return nil
}
