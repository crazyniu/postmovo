package mcpoauth

import (
	"net/url"
	"slices"
	"strings"
)

// redirectURIRegistered reports whether client metadata lists the requested
// redirect URI. A loopback redirect matches on any port (RFC 8252, section
// 7.3): native clients such as Claude Code listen on a port the system picks,
// and their metadata lists the address without one. Scheme, host, path and
// query must still match exactly.
func redirectURIRegistered(registered []string, requested string) bool {
	if slices.Contains(registered, requested) {
		return true
	}
	want, ok := loopbackRedirect(requested)
	if !ok {
		return false
	}
	for _, raw := range registered {
		listed, ok := loopbackRedirect(raw)
		if ok && strings.EqualFold(listed.Hostname(), want.Hostname()) &&
			listed.EscapedPath() == want.EscapedPath() && listed.RawQuery == want.RawQuery {
			return true
		}
	}
	return false
}

func loopbackRedirect(raw string) (*url.URL, bool) {
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Scheme != "http" || parsed.User != nil || parsed.Fragment != "" || !isLoopbackHost(parsed.Hostname()) {
		return nil, false
	}
	return parsed, true
}
