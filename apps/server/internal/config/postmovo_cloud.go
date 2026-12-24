package config

import (
	"errors"
	"net/url"
	"strings"
	"unicode"
)

// PostmovoAPIKeyEnv connects a self-hosted server to a PostMovo account: its
// networks then sign in with PostMovo's own apps, within that account's plan.
// A network with app keys of its own keeps using those.
const PostmovoAPIKeyEnv = "POSTMOVO_API_KEY"

// PostmovoCloudURLEnv names another address for that account's API.
const PostmovoCloudURLEnv = "POSTMOVO_CLOUD_URL"

const postmovoCloudURL = "https://api.postmovo.com/v1"

func (c *Config) loadPostmovoCloud() {
	c.PostmovoAPIKey = strings.TrimSpace(getEnvDefault(PostmovoAPIKeyEnv, ""))
	c.PostmovoCloudURL = strings.TrimRight(strings.TrimSpace(getEnvDefault(PostmovoCloudURLEnv, postmovoCloudURL)), "/")
}

func (c *Config) validatePostmovoCloud() error {
	if c.PostmovoAPIKey == "" {
		return nil
	}
	if strings.ContainsFunc(c.PostmovoAPIKey, unicode.IsSpace) {
		return errors.New(PostmovoAPIKeyEnv + " must be one key without spaces")
	}
	address, err := url.Parse(c.PostmovoCloudURL)
	if err != nil || address.Host == "" || (address.Scheme != "https" && address.Scheme != "http") {
		return errors.New(PostmovoCloudURLEnv + " must be an absolute http(s) address")
	}
	return nil
}
