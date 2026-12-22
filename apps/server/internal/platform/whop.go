package platform

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/openpost/backend/internal/textutil"
)

// WhopAdapter posts to the forums of the business behind an account API key.
type WhopAdapter struct {
	BaseAdapter
	apiURL string
}

// whopAPIVersion pins the dated version these requests were written for.
const whopAPIVersion = "2026-12-19"

const whopRejected = "Whop refused this API key. It needs the permissions company:basic:read, forum:read and forum:post:create."

func NewWhopAdapter() *WhopAdapter { return &WhopAdapter{apiURL: "https://api.whop.com/api/v1"} }

func (*WhopAdapter) AuthorizationGrantDescriptor() AuthorizationGrantDescriptor {
	return credentialGrantDescriptor(providerWhop, "whop_api_key")
}

func (*WhopAdapter) CredentialFields() []CredentialField {
	return []CredentialField{{Key: "api_key", Kind: "password"}}
}

func (*WhopAdapter) ExchangeCode(context.Context, string, map[string]string) (*TokenResult, error) {
	return nil, errNoOAuthRedirect(providerWhop)
}

func (w *WhopAdapter) ConnectWithCredentials(ctx context.Context, values map[string]string) (*CredentialConnection, error) {
	key := strings.TrimSpace(values["api_key"])
	if key == "" {
		return nil, &CredentialError{Message: "Enter your Whop API key."}
	}
	profile, err := w.GetProfile(ctx, key)
	if err == nil {
		// A key without forum access would connect and then fail to post.
		_, err = w.forums(ctx, key, profile.ID)
	}
	if err != nil {
		return nil, credentialRequestError(err, whopRejected)
	}
	return &CredentialConnection{Token: &TokenResult{AccessToken: key, TokenType: tokenTypeBearer}, Profile: profile}, nil
}

func (w *WhopAdapter) call(ctx context.Context, key, method, path string, payload, out any) error {
	headers := bearerHeaders(key)
	headers["Api-Version-Date"] = whopAPIVersion
	headers["User-Agent"] = credentialNetworkUserAgent
	var body []byte
	var err error
	if payload == nil {
		body, err = DoRequest(ctx, method, w.apiURL+path, nil, headers)
	} else {
		body, err = DoJSON(ctx, method, w.apiURL+path, payload, headers)
	}
	if err != nil {
		return err
	}
	if json.Unmarshal(body, out) != nil {
		return errors.New("whop did not answer with JSON")
	}
	return nil
}

func (w *WhopAdapter) GetProfile(ctx context.Context, key string) (*UserProfile, error) {
	var account struct {
		ID      string `json:"id"`
		Title   string `json:"title"`
		Route   string `json:"route"`
		LogoURL string `json:"logo_url"`
	}
	if err := w.call(ctx, key, http.MethodGet, "/accounts/me", nil, &account); err != nil {
		return nil, err
	}
	return oauthProfile(account.ID, textutil.FirstNonEmpty(account.Route, account.ID), account.Title, account.LogoURL)
}

func (w *WhopAdapter) RefreshAccountMetadata(ctx context.Context, key string, _ AccountMetadataRequest) (*UserProfile, error) {
	return w.GetProfile(ctx, key)
}

func (w *WhopAdapter) ListDestinationOptions(ctx context.Context, key string, _ DestinationOptionsInput) (map[string][]DestinationOption, error) {
	account, err := w.GetProfile(ctx, key)
	if err != nil {
		return nil, err
	}
	forums, err := w.forums(ctx, key, account.ID)
	return map[string][]DestinationOption{"whop_forums": forums}, err
}

func (w *WhopAdapter) forums(ctx context.Context, key, accountID string) ([]DestinationOption, error) {
	var response struct {
		Data []struct {
			Experience struct {
				ID   string `json:"id"`
				Name string `json:"name"`
			} `json:"experience"`
		} `json:"data"`
	}
	if err := w.call(ctx, key, http.MethodGet, "/forums?first=50&account_id="+url.QueryEscape(accountID), nil, &response); err != nil {
		return nil, err
	}
	forums := make([]DestinationOption, 0, len(response.Data))
	for _, forum := range response.Data {
		forums = append(forums, DestinationOption{Value: forum.Experience.ID, Label: forum.Experience.Name})
	}
	return forums, nil
}

// UploadMedia creates a file and sends its bytes to the address Whop returns.
func (w *WhopAdapter) UploadMedia(ctx context.Context, key, _ string, mimeType string, reader io.Reader) (string, error) {
	var file struct {
		ID            string            `json:"id"`
		UploadURL     string            `json:"upload_url"`
		UploadHeaders map[string]string `json:"upload_headers"`
	}
	payload := map[string]string{"filename": "postmovo" + wordpressExtension(mimeType)}
	if err := w.call(ctx, key, http.MethodPost, "/files", payload, &file); err != nil {
		return "", fmt.Errorf("whop media upload: %w", err)
	}
	if file.ID == "" || !IsSafeContentURL(file.UploadURL) {
		return "", errors.New("whop returned no upload address")
	}
	data, err := io.ReadAll(reader)
	if err != nil {
		return "", fmt.Errorf("reading Whop media: %w", err)
	}
	headers := map[string]string{headerContentType: mimeType}
	for name, value := range file.UploadHeaders {
		headers[name] = value
	}
	if _, err := DoRequestNoRedirect(ctx, http.MethodPut, file.UploadURL, strings.NewReader(string(data)), headers); err != nil {
		return "", fmt.Errorf("whop media upload: %w", err)
	}
	return file.ID, nil
}

func (w *WhopAdapter) Publish(ctx context.Context, key, _ string, req *PublishRequest) (PublishResult, error) {
	forum := settingString(req.Settings, "forum")
	if forum == "" {
		return PublishResult{}, errors.New("choose the Whop forum for this post")
	}
	post := map[string]any{"experience_id": forum, "content": req.Content}
	if title := communityTitle(req.Title, req.Settings); title != "" {
		post["title"] = title
	}
	if len(req.PlatformMediaIDs) > 0 {
		files := make([]map[string]string, 0, len(req.PlatformMediaIDs))
		for _, id := range req.PlatformMediaIDs {
			files = append(files, map[string]string{"id": id})
		}
		post["attachments"] = files
	}
	if settingBoolDefault(req.Settings, "pinned", false) {
		post["pinned"] = true
	}
	return executePublishWrite(req, "create_forum_post", func() (string, error) {
		var created struct {
			ID string `json:"id"`
		}
		if err := w.call(ctx, key, http.MethodPost, "/forum_posts", post, &created); err != nil {
			return "", fmt.Errorf("whop forum post: %w", err)
		}
		if created.ID == "" {
			return "", errors.New("whop returned no post ID")
		}
		return created.ID, nil
	})
}
