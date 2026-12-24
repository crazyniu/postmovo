package platform

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/openpost/backend/internal/textutil"
)

// ListmonkAdapter sends a post as an email campaign from the customer's own
// listmonk server to one of its lists.
type ListmonkAdapter struct {
	BaseAdapter
	serverURL string
}

func NewListmonkAdapter(serverURL string) *ListmonkAdapter {
	return &ListmonkAdapter{serverURL: strings.TrimRight(strings.TrimSpace(serverURL), "/")}
}

func (l *ListmonkAdapter) AuthorizationGrantDescriptor() AuthorizationGrantDescriptor {
	return credentialGrantDescriptor(textutil.FirstNonEmpty(l.serverURL, providerListmonk), "listmonk_api_user")
}

func (*ListmonkAdapter) CredentialFields() []CredentialField {
	return []CredentialField{{Key: "site_url", Kind: "url"}, {Key: "username", Kind: "text"}, {Key: "api_token", Kind: "password"}}
}

func (*ListmonkAdapter) ExchangeCode(context.Context, string, map[string]string) (*TokenResult, error) {
	return nil, errNoOAuthRedirect("listmonk")
}

func (*ListmonkAdapter) UploadMedia(context.Context, string, string, string, io.Reader) (string, error) {
	return "", errors.New("listmonk emails take pictures as links in the text")
}

func (*ListmonkAdapter) ConnectWithCredentials(ctx context.Context, values map[string]string) (*CredentialConnection, error) {
	serverURL, err := normalizeSiteURL(values["site_url"], "/admin", "/api")
	if err != nil {
		return nil, err
	}
	username, secret := strings.TrimSpace(values["username"]), strings.TrimSpace(values["api_token"])
	if username == "" || secret == "" {
		return nil, &CredentialError{Message: "Enter the API user's name and its access token."}
	}
	token := base64.StdEncoding.EncodeToString([]byte(username + ":" + secret))
	profile, err := NewListmonkAdapter(serverURL).GetProfile(ctx, token)
	if err != nil {
		return nil, credentialRequestError(err, "listmonk refused the sign-in. The API user needs access to lists and campaigns.")
	}
	return &CredentialConnection{InstanceURL: serverURL, Token: &TokenResult{AccessToken: token, TokenType: "Basic"}, Profile: profile}, nil
}

func (l *ListmonkAdapter) call(ctx context.Context, token, method, path string, payload, out any) error {
	body, err := DoJSON(ctx, method, l.serverURL+"/api"+path, payload, map[string]string{headerAuthorization: "Basic " + token, "User-Agent": credentialNetworkUserAgent})
	if err != nil {
		return err
	}
	wrapped := struct {
		Data any `json:"data"`
	}{Data: out}
	return json.Unmarshal(body, &wrapped)
}

type listmonkNamed struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	Type string `json:"type"`
}

func (l *ListmonkAdapter) lists(ctx context.Context, token string) ([]listmonkNamed, error) {
	var page struct {
		Results []listmonkNamed `json:"results"`
	}
	err := l.call(ctx, token, http.MethodGet, "/lists?per_page=all&minimal=true", nil, &page)
	return page.Results, err
}

func (l *ListmonkAdapter) GetProfile(ctx context.Context, token string) (*UserProfile, error) {
	if _, err := l.lists(ctx, token); err != nil {
		return nil, err
	}
	host := strings.TrimPrefix(l.serverURL, "https://")
	return &UserProfile{ID: host, Username: host, DisplayName: host}, nil
}

func (l *ListmonkAdapter) RefreshAccountMetadata(ctx context.Context, token string, _ AccountMetadataRequest) (*UserProfile, error) {
	return l.GetProfile(ctx, token)
}

func (l *ListmonkAdapter) ListDestinationOptions(ctx context.Context, token string, _ DestinationOptionsInput) (map[string][]DestinationOption, error) {
	lists, err := l.lists(ctx, token)
	if err != nil {
		return nil, err
	}
	options := map[string][]DestinationOption{"listmonk_lists": {}, "listmonk_templates": {}}
	for _, list := range lists {
		options["listmonk_lists"] = append(options["listmonk_lists"], DestinationOption{Value: strconv.FormatInt(list.ID, 10), Label: list.Name})
	}
	// Templates are optional, and an API user may lack access to them.
	var templates []listmonkNamed
	if l.call(ctx, token, http.MethodGet, "/templates?no_body=true", nil, &templates) == nil {
		for _, template := range templates {
			if template.Type == "" || strings.HasPrefix(template.Type, "campaign") {
				options["listmonk_templates"] = append(options["listmonk_templates"], DestinationOption{Value: strconv.FormatInt(template.ID, 10), Label: template.Name})
			}
		}
	}
	return options, nil
}

func (l *ListmonkAdapter) Publish(ctx context.Context, token, _ string, req *PublishRequest) (PublishResult, error) {
	subject := articleTitle(req)
	list, err := strconv.ParseInt(settingString(req.Settings, "list"), 10, 64)
	if err != nil || list <= 0 {
		return PublishResult{}, errors.New("choose the listmonk list that receives this email")
	}
	if subject == "" || strings.TrimSpace(req.Content) == "" {
		return PublishResult{}, errors.New("a listmonk email needs a subject and text")
	}
	campaign := map[string]any{"name": subject, "subject": subject, "lists": []int64{list}, "type": "regular", "content_type": "markdown", "body": keepLineBreaks(req.Content)}
	if template, err := strconv.ParseInt(settingString(req.Settings, "template"), 10, 64); err == nil && template > 0 {
		campaign["template_id"] = template
	}
	prepared := PublishResult{ProviderState: "create_campaign", RetrySafety: PublishRetryNever}
	if err := req.BeginWrite(prepared); err != nil {
		return PublishResult{}, err
	}
	var created listmonkNamed
	if err := l.call(ctx, token, http.MethodPost, "/campaigns", campaign, &created); err != nil {
		return prepared, fmt.Errorf("listmonk campaign: %w", err)
	}
	if created.ID <= 0 {
		return prepared, errors.New("listmonk returned no campaign ID")
	}
	id := strconv.FormatInt(created.ID, 10)
	prepared.ProviderReference = id
	var started json.RawMessage
	if err := l.call(ctx, token, http.MethodPut, "/campaigns/"+id+"/status", map[string]string{"status": "running"}, &started); err != nil {
		return prepared, fmt.Errorf("listmonk saved campaign %s but could not start it: %w", id, err)
	}
	result := AcceptedPublishResult(id)
	result.ExternalURL = l.serverURL + "/admin/campaigns/" + id
	return result, req.Checkpoint(result)
}
