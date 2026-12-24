package mcpoauth

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"strings"

	"github.com/openpost/backend/internal/oauthredirect"
)

const (
	registeredClientPrefix = "mcp_client_"
	maxRegisteredName      = 120
	// The client ID is part of the sign-in address, so it has to stay short.
	maxRegisteredClientBytes = 2 * 1024
)

type registeredClient struct {
	Name         string   `json:"name"`
	RedirectURIs []string `json:"redirect_uris"`
}

// RegisterClient returns a client ID that holds the tool's name and return
// addresses, signed by this server. Nothing is stored: many tools register
// again on every start, and the person still decides on the consent page.
func (s *Service) RegisterClient(name string, redirectURIs []string) (string, error) {
	name = strings.TrimSpace(name)
	if len([]rune(name)) > maxRegisteredName || len(redirectURIs) == 0 {
		return "", ErrInvalidClient
	}
	for _, redirectURI := range redirectURIs {
		if _, ok := oauthredirect.Parse(redirectURI); !ok {
			return "", ErrInvalidClient
		}
	}
	raw, err := json.Marshal(registeredClient{Name: name, RedirectURIs: redirectURIs})
	if err != nil {
		return "", err
	}
	if len(raw) > maxRegisteredClientBytes {
		return "", ErrInvalidClient
	}
	content := base64.RawURLEncoding.EncodeToString(raw)
	return registeredClientPrefix + content + "." + s.signClient(content), nil
}

func (s *Service) resolveRegisteredClient(clientID, redirectURI string) (string, error) {
	content, signature, ok := strings.Cut(strings.TrimPrefix(clientID, registeredClientPrefix), ".")
	if !ok || !hmac.Equal([]byte(signature), []byte(s.signClient(content))) {
		return "", ErrInvalidClient
	}
	raw, err := base64.RawURLEncoding.DecodeString(content)
	if err != nil {
		return "", ErrInvalidClient
	}
	var client registeredClient
	if err := json.Unmarshal(raw, &client); err != nil || !oauthredirect.Registered(client.RedirectURIs, redirectURI) {
		return "", ErrInvalidClient
	}
	if client.Name != "" {
		return client.Name, nil
	}
	return fallbackClientName(redirectURI), nil
}

func (s *Service) signClient(content string) string {
	mac := hmac.New(sha256.New, s.clientKey)
	_, _ = mac.Write([]byte(content))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}
