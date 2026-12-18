package mcpoauth

import (
	"context"
	"net/url"
)

// ClientPreview is what a consent screen shows about an MCP client before the
// person decides: the client's own name and where the browser returns.
type ClientPreview struct {
	Name         string
	RedirectHost string
	// Local reports a loopback redirect: the app runs on this computer.
	Local bool
}

// PreviewClient resolves an MCP client the same way authorization does, so a
// consent screen never names a client the authorization step would reject.
func (s *Service) PreviewClient(ctx context.Context, clientID, redirectURI, scope string) (ClientPreview, error) {
	name, err := s.resolveClient(ctx, clientID, redirectURI, scope)
	if err != nil {
		return ClientPreview{}, err
	}
	preview := ClientPreview{Name: name}
	if parsed, err := url.Parse(redirectURI); err == nil {
		preview.RedirectHost = parsed.Hostname()
		preview.Local = parsed.Scheme == "http" && isLoopbackHost(parsed.Hostname())
	}
	return preview, nil
}
