package config

import "strings"

// PostmovoPlansEnv turns on PostMovo's plans (Free, Essentials, Team and the
// claimed trial) and their limits. Unset leaves the instance without limits,
// which is what a self-hosted installation wants.
const PostmovoPlansEnv = "POSTMOVO_PLANS"

func loadPostmovoPlans() bool {
	switch strings.ToLower(strings.TrimSpace(getEnvDefault(PostmovoPlansEnv, ""))) {
	case "on", "true", "1":
		return true
	default:
		return false
	}
}
