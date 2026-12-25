package workspacewebhooks

import (
	"encoding/json"
	"fmt"
	"maps"
	"net/http"
	"slices"
	"strings"

	"golang.org/x/net/http/httpguts"

	"github.com/openpost/backend/internal/models"
)

// MaxHeaders bounds the headers an endpoint adds to its requests.
const (
	MaxHeaders     = 10
	maxHeaderValue = 2048
)

// WebhookHeader is one header the workspace adds to an endpoint's requests, such as
// the key its server asks for. Values are never shown again: a header without
// one keeps the value it has, as long as the endpoint keeps its URL.
type WebhookHeader struct {
	Name  string  `json:"name" minLength:"1" maxLength:"100" doc:"Header name, such as Authorization"`
	Value *string `json:"value,omitempty" maxLength:"2048" doc:"Leave it out to keep the present value; a new URL needs it again"`
}

const ownHeaderPrefix = "X-Postmovo-"

// What PostMovo or the connection itself writes.
var reservedHeaders = []string{
	"Connection", "Content-Length", "Content-Type", "Host", "Keep-Alive", "Proxy-Authorization",
	"Proxy-Connection", "Te", "Trailer", "Transfer-Encoding", "Upgrade", "User-Agent",
}

func checkHeaders(headers []WebhookHeader, present map[string]string) (map[string]string, error) {
	if len(headers) > MaxHeaders {
		return nil, fmt.Errorf("%w: an endpoint can have up to %d headers", ErrInvalid, MaxHeaders)
	}
	out := make(map[string]string, len(headers))
	for _, header := range headers {
		name := http.CanonicalHeaderKey(strings.TrimSpace(header.Name))
		if !httpguts.ValidHeaderFieldName(name) {
			return nil, fmt.Errorf("%w: the header name %s is not valid", ErrInvalid, header.Name)
		}
		if slices.Contains(reservedHeaders, name) || strings.HasPrefix(name, ownHeaderPrefix) {
			return nil, fmt.Errorf("%w: PostMovo sets the header %s itself", ErrInvalid, name)
		}
		if _, twice := out[name]; twice {
			return nil, fmt.Errorf("%w: the header %s is there twice", ErrInvalid, name)
		}
		value := present[name]
		if header.Value != nil {
			value = strings.TrimSpace(*header.Value)
		}
		if value == "" {
			return nil, fmt.Errorf("%w: enter a value for the header %s", ErrInvalid, name)
		}
		if len(value) > maxHeaderValue || !httpguts.ValidHeaderFieldValue(value) {
			return nil, fmt.Errorf("%w: the value of the header %s cannot be sent", ErrInvalid, name)
		}
		out[name] = value
	}
	return out, nil
}

// keepsValue reports whether a change of the headers relies on a stored value.
func keepsValue(headers []WebhookHeader) bool {
	return headers == nil || slices.ContainsFunc(headers, func(header WebhookHeader) bool { return header.Value == nil })
}

// applyHeaders changes the headers of an endpoint that still has its present URL:
// a stored value goes only to the address it was entered for.
func (s *Service) applyHeaders(webhook *models.WorkspaceWebhook, change Update) error {
	moved := change.URL != nil && *change.URL != webhook.URL
	if moved && len(webhook.HeadersEncrypted) > 0 && keepsValue(change.Headers) {
		return fmt.Errorf("%w: enter the header values again for the new URL", ErrInvalid)
	}
	if change.Headers == nil {
		return nil
	}
	present, err := s.headers(*webhook)
	if err != nil {
		return err
	}
	headers, err := checkHeaders(change.Headers, present)
	if err != nil {
		return err
	}
	webhook.HeadersEncrypted, err = s.sealHeaders(headers)
	return err
}

func (s *Service) sealHeaders(headers map[string]string) ([]byte, error) {
	if len(headers) == 0 {
		return nil, nil
	}
	plain, err := json.Marshal(headers)
	if err != nil {
		return nil, err
	}
	return s.encryptor.Encrypt(string(plain))
}

func (s *Service) headers(webhook models.WorkspaceWebhook) (map[string]string, error) {
	if len(webhook.HeadersEncrypted) == 0 {
		return nil, nil
	}
	plain, err := s.encryptor.Decrypt(webhook.HeadersEncrypted)
	if err != nil {
		return nil, err
	}
	headers := map[string]string{}
	return headers, json.Unmarshal([]byte(plain), &headers)
}

// HeaderNames lists the headers an endpoint adds, without their values.
func (s *Service) HeaderNames(webhook models.WorkspaceWebhook) ([]string, error) {
	headers, err := s.headers(webhook)
	return slices.Sorted(maps.Keys(headers)), err
}

// keepHeadersHome takes the workspace's own headers off a request that a
// redirect sends to another host: they may hold a key meant for the first one.
func keepHeadersHome(next func(*http.Request, []*http.Request) error) func(*http.Request, []*http.Request) error {
	return func(req *http.Request, via []*http.Request) error {
		if len(via) > 0 && req.URL.Host != via[0].URL.Host {
			for name := range req.Header {
				if name != "Content-Type" && name != "User-Agent" && !strings.HasPrefix(name, ownHeaderPrefix) {
					req.Header.Del(name)
				}
			}
		}
		if next == nil {
			return nil
		}
		return next(req, via)
	}
}
