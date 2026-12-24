package mcpoauth

import (
	"context"

	"github.com/openpost/backend/internal/oauthredirect"
)

// ClientPreview is what a consent screen shows about an MCP client before the
// person decides: the client's own name and where the browser returns.
type ClientPreview struct {
	Name         string
	RedirectHost string
	// Local reports that the app runs on this computer.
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
	if parsed, ok := oauthredirect.Parse(redirectURI); ok {
		preview.RedirectHost = parsed.Hostname()
		preview.Local = oauthredirect.OnComputer(parsed)
	}
	return preview, nil
}
