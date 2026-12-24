// Package oauthredirect decides where the browser may go back to after an
// OAuth sign-in: a website, or an app on the person's own computer.
package oauthredirect

import (
	"net"
	"net/url"
	"slices"
	"strings"
)

// editorSchemes are the links editors and terminals register on a computer to
// get a sign-in back without a local port: Cursor, extensions of VS Code such as
// Cline, and Warp. Others, such as javascript:, never leave here.
var editorSchemes = []string{"cursor", "vscode", "warp"}

// Parse accepts an HTTPS address, an HTTP address on this computer and the
// link of a known editor, without credentials or a fragment.
func Parse(raw string) (*url.URL, bool) {
	parsed, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || parsed.Host == "" || parsed.Fragment != "" || parsed.User != nil {
		return nil, false
	}
	return parsed, parsed.Scheme == "https" || OnComputer(parsed)
}

// OnComputer reports whether the address belongs to an app on the person's own
// computer.
func OnComputer(address *url.URL) bool {
	if address.Scheme == "http" || address.Scheme == "https" {
		return loopbackHost(address.Hostname())
	}
	return slices.Contains(editorSchemes, address.Scheme)
}

// Registered reports whether a client registered the requested address. A
// loopback redirect matches on any port (RFC 8252, section 7.3): native clients
// such as Claude Code listen on a port the system picks, and their metadata
// lists the address without one. Scheme, host, path and query must still match
// exactly.
func Registered(registered []string, requested string) bool {
	if slices.Contains(registered, requested) {
		return true
	}
	want, ok := loopback(requested)
	if !ok {
		return false
	}
	for _, raw := range registered {
		listed, ok := loopback(raw)
		if ok && strings.EqualFold(listed.Hostname(), want.Hostname()) &&
			listed.EscapedPath() == want.EscapedPath() && listed.RawQuery == want.RawQuery {
			return true
		}
	}
	return false
}

func loopback(raw string) (*url.URL, bool) {
	parsed, ok := Parse(raw)
	return parsed, ok && parsed.Scheme == "http"
}

func loopbackHost(host string) bool {
	host = strings.Trim(strings.ToLower(host), "[]")
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}
