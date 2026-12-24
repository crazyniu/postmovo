package config

import (
	"errors"
	"strings"
	"time"
)

// PostmovoPlansEnv turns on PostMovo's plans (Essentials, Team, Agency, and
// Free for the organizations that have it) and their limits. Unset leaves the
// instance without limits, which is what a self-hosted installation wants.
const PostmovoPlansEnv = "POSTMOVO_PLANS"

// PostmovoFreePlanEndsEnv is the moment from which a new organization has no
// Free plan and picks a plan for its first post, for example
// 2027-01-15T00:00:00Z. Older ones keep Free. Unset gives Free to everybody,
// and so does an instance that has no payments yet.
const PostmovoFreePlanEndsEnv = "POSTMOVO_FREE_PLAN_ENDS"

func (c *Config) loadPostmovoPlans() {
	switch strings.ToLower(strings.TrimSpace(getEnvDefault(PostmovoPlansEnv, ""))) {
	case "on", "true", "1":
		c.PostmovoPlans = true
	}
	ends := strings.TrimSpace(getEnvDefault(PostmovoFreePlanEndsEnv, ""))
	if ends == "" {
		return
	}
	at, err := time.Parse(time.RFC3339, ends)
	if err != nil {
		c.postmovoPlansError = errors.New(PostmovoFreePlanEndsEnv + " must be a time such as 2027-01-15T00:00:00Z")
	}
	c.PostmovoFreePlanEnds = at.UTC()
}
