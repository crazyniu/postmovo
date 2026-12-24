package platform

// PostMovo fork: networks a person connects by typing a key, a token or an
// application password. Each one lists the fields its connect form needs and
// checks them against the network, so one endpoint and one dialog serve all.

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/openpost/backend/internal/textutil"
)

// CredentialField is one value a connect form asks for.
type CredentialField struct {
	Key  string `json:"key" doc:"Name of the value in the connect request"`
	Kind string `json:"kind" enum:"text,url,password" doc:"How the form treats the value; password values are never shown"`
}

// CredentialConnection is a verified connection. InstanceURL is set for
// networks where every account lives on its own site.
type CredentialConnection struct {
	InstanceURL string
	Token       *TokenResult
	Profile     *UserProfile
}

// CredentialConnector is an adapter whose accounts connect with typed values.
type CredentialConnector interface {
	Adapter
	CredentialFields() []CredentialField
	ConnectWithCredentials(ctx context.Context, values map[string]string) (*CredentialConnection, error)
}

// CredentialError explains to the person connecting what to change. Its text
// is shown as is, so it never contains a submitted value.
type CredentialError struct{ Message string }

func (e *CredentialError) Error() string { return e.Message }

// credentialNetworkUserAgent names the app to sites that refuse requests
// without a user agent, such as DEV and many WordPress firewalls.
const credentialNetworkUserAgent = "PostMovo/1.0 (+https://postmovo.com)"

func credentialGrantDescriptor(project, protocol string) AuthorizationGrantDescriptor {
	return AuthorizationGrantDescriptor{
		ProjectID:     project,
		ExecutionMode: ConnectionModeAppPassword,
		Evidence:      map[string]string{"protocol": protocol, "exchange": "credential"},
	}
}

func errNoOAuthRedirect(provider string) error {
	return fmt.Errorf("%s connects with typed credentials, not an OAuth redirect", provider)
}

// normalizeSiteURL accepts what people paste for their own site: with or
// without a scheme, with a trailing slash, or the admin page's address.
func normalizeSiteURL(raw string, adminPaths ...string) (string, error) {
	invalid := &CredentialError{Message: "Enter your site's address, such as https://example.com."}
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", invalid
	}
	if !strings.Contains(trimmed, "://") {
		trimmed = "https://" + trimmed
	}
	parsed, err := url.Parse(trimmed)
	if err != nil || parsed.Hostname() == "" || !strings.Contains(parsed.Hostname(), ".") {
		return "", invalid
	}
	if parsed.Scheme != "https" {
		return "", &CredentialError{Message: "The site must use https, or its password would travel unprotected."}
	}
	path := parsed.EscapedPath()
	for _, admin := range adminPaths {
		if index := strings.Index(path, admin); index >= 0 {
			path = path[:index]
		}
	}
	return "https://" + strings.ToLower(parsed.Host) + strings.TrimRight(path, "/"), nil
}

// openSite loads a public page the way a browser does, redirects included, and
// tells where it ended. It never carries a credential.
func openSite(ctx context.Context, address string) (*url.URL, http.Header, error) {
	client := *httpClient
	client.CheckRedirect = func(next *http.Request, via []*http.Request) error {
		if len(via) >= 5 || next.URL.Scheme != "https" {
			return http.ErrUseLastResponse
		}
		return nil
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, http.NoBody)
	if err != nil {
		return nil, nil, err
	}
	req.Header.Set("User-Agent", credentialNetworkUserAgent)
	resp, err := client.Do(req)
	if err != nil {
		return nil, nil, sanitizeTransportError(err)
	}
	defer resp.Body.Close()
	return resp.Request.URL, resp.Header, nil
}

// credentialRequestError turns a failed sign-in into advice. Other failures
// name the site as the problem without repeating its answer.
func credentialRequestError(err error, rejected string) error {
	var httpErr *HTTPError
	if errors.As(err, &httpErr) {
		switch httpErr.StatusCode {
		case http.StatusUnauthorized, http.StatusForbidden:
			return &CredentialError{Message: rejected}
		case http.StatusNotFound:
			return &CredentialError{Message: "This address has no API to connect to. Check it and try again."}
		case http.StatusTooManyRequests:
			return &CredentialError{Message: "The network is limiting requests. Try again in a few minutes."}
		}
	}
	return &CredentialError{Message: "Could not reach the network. Check the details and try again."}
}

// InstanceSignInAdvice says what to check after a failed sign-in with a
// username and password on a server the user named.
func InstanceSignInAdvice(err error) string {
	const refused = "The server refused this username or password."
	var httpErr *HTTPError
	if errors.As(err, &httpErr) && httpErr.StatusCode == http.StatusBadRequest {
		return refused
	}
	return credentialRequestError(err, refused).Error()
}

// articleTitle is the title an article network publishes: the one written for
// the network, else the post's title, else the first line of the text.
func articleTitle(req *PublishRequest) string {
	if title := textutil.FirstNonEmpty(settingString(req.Settings, CommunitySettingTitle), req.Title); title != "" {
		return title
	}
	return plainFirstLine(req.Content)
}

// optionalTitle is the title of a post that may go out without one: the one
// written for the network, else the post's own title. A title PostMovo took
// from the text is left out, or the post would open with the same line twice.
func optionalTitle(req *PublishRequest) string {
	if title := settingString(req.Settings, CommunitySettingTitle); title != "" {
		return title
	}
	title := strings.TrimSpace(req.Title)
	start := strings.TrimRight(title, "….")
	if strings.HasPrefix(strings.TrimSpace(req.Content), start) || strings.HasPrefix(plainFirstLine(req.Content), start) {
		return ""
	}
	return title
}

// tagList reads the tags setting, stored as a list or as separated text.
func tagList(settings map[string]interface{}) []string {
	var raw []string
	switch value := settings["tags"].(type) {
	case []string:
		raw = value
	case []interface{}:
		for _, item := range value {
			if text, ok := item.(string); ok {
				raw = append(raw, text)
			}
		}
	case string:
		raw = strings.FieldsFunc(value, func(r rune) bool { return r == ',' || r == '\n' })
	}
	out := make([]string, 0, len(raw))
	seen := map[string]bool{}
	for _, item := range raw {
		item = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(item), "#"))
		if key := strings.ToLower(item); item != "" && !seen[key] {
			seen[key] = true
			out = append(out, item)
		}
	}
	return out
}
