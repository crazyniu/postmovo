package config

import "strings"

// PostmovoAdminConsoleOriginEnv names the origin of the separate admin console,
// such as https://admin.example.com. With it set, passkeys work there too, and
// the instance admin API answers only accounts with two-step verification.
const PostmovoAdminConsoleOriginEnv = "POSTMOVO_ADMIN_CONSOLE_ORIGIN"

func loadPostmovoAdminConsoleOrigin() string {
	return strings.TrimRight(strings.TrimSpace(getEnvDefault(PostmovoAdminConsoleOriginEnv, "")), "/")
}
