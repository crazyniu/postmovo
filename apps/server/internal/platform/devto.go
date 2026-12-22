package platform

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"

	"github.com/openpost/backend/internal/providerlimits"
	"github.com/openpost/backend/internal/textutil"
)

// DevToAdapter publishes Markdown articles to DEV (dev.to) with the author's
// API key.
type DevToAdapter struct {
	BaseAdapter
	apiURL string
}

func NewDevToAdapter() *DevToAdapter { return &DevToAdapter{apiURL: "https://dev.to/api"} }

var devtoTag = regexp.MustCompile(`[^\p{L}\p{N}]+`)

func (*DevToAdapter) AuthorizationGrantDescriptor() AuthorizationGrantDescriptor {
	return credentialGrantDescriptor(providerDevTo, "forem_api_key")
}

func (*DevToAdapter) CredentialFields() []CredentialField {
	return []CredentialField{{Key: "api_key", Kind: "password"}}
}

func (*DevToAdapter) ExchangeCode(context.Context, string, map[string]string) (*TokenResult, error) {
	return nil, errNoOAuthRedirect("DEV")
}

func (*DevToAdapter) UploadMedia(context.Context, string, string, string, io.Reader) (string, error) {
	return "", errors.New("DEV has no upload for pictures; link them in the article text")
}

func (d *DevToAdapter) ConnectWithCredentials(ctx context.Context, values map[string]string) (*CredentialConnection, error) {
	key := strings.TrimSpace(values["api_key"])
	if key == "" {
		return nil, &CredentialError{Message: "Enter your DEV API key."}
	}
	profile, err := d.GetProfile(ctx, key)
	if err != nil {
		return nil, credentialRequestError(err, "DEV refused this API key. Create a new one under Settings › Extensions.")
	}
	return &CredentialConnection{Token: &TokenResult{AccessToken: key, TokenType: "api-key"}, Profile: profile}, nil
}

func (d *DevToAdapter) call(ctx context.Context, key, method, path string, payload, out any) error {
	body, err := DoJSON(ctx, method, d.apiURL+path, payload, map[string]string{
		"api-key": key, "Accept": "application/vnd.forem.api-v1+json", "User-Agent": credentialNetworkUserAgent,
	})
	if err != nil {
		return err
	}
	return json.Unmarshal(body, out)
}

func (d *DevToAdapter) GetProfile(ctx context.Context, key string) (*UserProfile, error) {
	var user struct {
		ID           int64  `json:"id"`
		Username     string `json:"username"`
		Name         string `json:"name"`
		ProfileImage string `json:"profile_image"`
	}
	if err := d.call(ctx, key, http.MethodGet, "/users/me", nil, &user); err != nil {
		return nil, err
	}
	if user.ID <= 0 || user.Username == "" {
		return nil, errors.New("DEV returned no profile")
	}
	return &UserProfile{ID: strconv.FormatInt(user.ID, 10), Username: user.Username, DisplayName: textutil.FirstNonEmpty(user.Name, user.Username), AvatarURL: user.ProfileImage}, nil
}

func (d *DevToAdapter) RefreshAccountMetadata(ctx context.Context, key string, _ AccountMetadataRequest) (*UserProfile, error) {
	return d.GetProfile(ctx, key)
}

func devtoArticle(title string, req *PublishRequest) (map[string]any, error) {
	article := map[string]any{"title": title, "body_markdown": req.Content, "published": settingString(req.Settings, "status") != "draft"}
	tags := make([]string, 0, providerlimits.DevToMaxTags)
	for _, tag := range settingList(req.Settings, "tags") {
		// DEV tags hold only letters and digits.
		if tag = strings.ToLower(devtoTag.ReplaceAllString(tag, "")); tag != "" {
			tags = append(tags, tag)
		}
	}
	if len(tags) > providerlimits.DevToMaxTags {
		return nil, fmt.Errorf("a DEV article takes at most %d tags", providerlimits.DevToMaxTags)
	}
	if len(tags) > 0 {
		article["tags"] = tags
	}
	for setting, field := range map[string]string{"canonical_url": "canonical_url", "cover_url": "main_image", "series": "series", "description": "description"} {
		if value := settingString(req.Settings, setting); value != "" {
			article[field] = value
		}
	}
	return article, nil
}

func (d *DevToAdapter) Publish(ctx context.Context, key, _ string, req *PublishRequest) (PublishResult, error) {
	title := articleTitle(req)
	if title == "" || strings.TrimSpace(req.Content) == "" {
		return PublishResult{}, errors.New("a DEV article needs a title and text")
	}
	if len(req.Media) > 0 || len(req.PlatformMediaIDs) > 0 {
		return PublishResult{}, errors.New("DEV has no upload for pictures; link them in the article text")
	}
	article, err := devtoArticle(title, req)
	if err != nil {
		return PublishResult{}, err
	}
	prepared := PublishResult{ProviderState: "create_article", RetrySafety: PublishRetryNever}
	if err := req.BeginWrite(prepared); err != nil {
		return PublishResult{}, err
	}
	var created struct {
		ID  int64  `json:"id"`
		URL string `json:"url"`
	}
	if err := d.call(ctx, key, http.MethodPost, "/articles", map[string]any{"article": article}, &created); err != nil {
		return prepared, fmt.Errorf("DEV article: %w", err)
	}
	if created.ID <= 0 {
		return prepared, errors.New("DEV returned no article ID")
	}
	result := AcceptedPublishResult(strconv.FormatInt(created.ID, 10))
	if parsed, err := url.Parse(created.URL); err == nil && parsed.Scheme == "https" && parsed.Hostname() == "dev.to" {
		result.ExternalURL = created.URL
	}
	return result, req.Checkpoint(result)
}
