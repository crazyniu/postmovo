package platform

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync/atomic"

	"github.com/openpost/backend/internal/textutil"
)

// WordPressAdapter publishes articles to one self-hosted WordPress site
// through its REST API with an application password. The stored token is the
// Basic credential pair, so it never leaves the site it was made for.
type WordPressAdapter struct {
	BaseAdapter
	siteURL string
	// restRoot is where the site takes REST calls, once it is known.
	restRoot atomic.Pointer[string]
}

func NewWordPressAdapter(siteURL string) *WordPressAdapter {
	return &WordPressAdapter{siteURL: strings.TrimRight(strings.TrimSpace(siteURL), "/")}
}

const wordpressRejected = "WordPress refused the sign-in. Check the username and the application password, and that no security plugin blocks the REST API."

func (w *WordPressAdapter) AuthorizationGrantDescriptor() AuthorizationGrantDescriptor {
	return credentialGrantDescriptor(textutil.FirstNonEmpty(w.siteURL, providerWordPress), "wordpress_application_password")
}

func (*WordPressAdapter) CredentialFields() []CredentialField {
	return []CredentialField{{Key: "site_url", Kind: "url"}, {Key: "username", Kind: "text"}, {Key: "application_password", Kind: "password"}}
}

func (*WordPressAdapter) ExchangeCode(context.Context, string, map[string]string) (*TokenResult, error) {
	return nil, errNoOAuthRedirect("WordPress")
}

func (*WordPressAdapter) ConnectWithCredentials(ctx context.Context, values map[string]string) (*CredentialConnection, error) {
	siteURL, err := normalizeSiteURL(values["site_url"], "/wp-admin", "/wp-login.php", "/wp-json")
	if err != nil {
		return nil, err
	}
	username, password := strings.TrimSpace(values["username"]), strings.TrimSpace(values["application_password"])
	if username == "" || password == "" {
		return nil, &CredentialError{Message: "Enter the WordPress username and an application password."}
	}
	siteURL, err = wordpressHome(ctx, siteURL)
	if err != nil {
		return nil, err
	}
	token := base64.StdEncoding.EncodeToString([]byte(username + ":" + password))
	profile, err := NewWordPressAdapter(siteURL).GetProfile(ctx, token)
	if err != nil {
		var known *CredentialError
		if errors.As(err, &known) {
			return nil, err
		}
		return nil, credentialRequestError(err, wordpressRejected)
	}
	return &CredentialConnection{InstanceURL: siteURL, Token: &TokenResult{AccessToken: token, TokenType: "Basic"}, Profile: profile}, nil
}

var wordpressRESTLink = regexp.MustCompile(`<https?://([^>]+?)/(?:wp-json|index\.php|\?rest_route)[^>]*>;\s*rel="https://api\.w\.org/"`)

// wordpressHome is the address the site itself uses. People type example.com
// for a site at www.example.com, or the address of one of its pages, and a
// request that carries a password never follows a redirect. WordPress names
// its REST address in a header of every page.
func wordpressHome(ctx context.Context, siteURL string) (string, error) {
	page, header, err := openSite(ctx, siteURL+"/")
	if err != nil {
		return siteURL, nil //nolint:nilerr // Signing in reports what is wrong with the address.
	}
	typed, err := url.Parse(siteURL)
	if err != nil {
		return "", err
	}
	home := page.Host + typed.EscapedPath()
	if link := wordpressRESTLink.FindStringSubmatch(strings.Join(header.Values("Link"), ", ")); link != nil {
		home = link[1]
	}
	host, _, _ := strings.Cut(strings.ToLower(home), "/")
	if strings.TrimPrefix(host, "www.") != strings.TrimPrefix(strings.ToLower(typed.Host), "www.") {
		// The password goes only where the person means it to go.
		return "", &CredentialError{Message: "This address leads to " + host + ". Enter that address if it is your site."}
	}
	return normalizeSiteURL(home)
}

// root is where the site takes REST calls. With "plain" permalinks WordPress
// answers /wp-json with a web page and only listens at index.php. This is
// settled before the first call, since a write must reach the site only once.
func (w *WordPressAdapter) root(ctx context.Context) string {
	if known := w.restRoot.Load(); known != nil {
		return *known
	}
	roots := []string{w.siteURL + "/wp-json/wp/v2", w.siteURL + "/index.php?rest_route=/wp/v2"}
	for _, root := range roots {
		body, _, _ := sendProviderRequest(ctx, httpClient, http.MethodGet, root+"/types/post", nil, map[string]string{"User-Agent": credentialNetworkUserAgent})
		if json.Valid(body) {
			w.restRoot.Store(&root)
			return root
		}
	}
	return roots[0]
}

func (w *WordPressAdapter) address(ctx context.Context, path string) string {
	root := w.root(ctx)
	if strings.Contains(root, "?") {
		path = strings.Replace(path, "?", "&", 1)
	}
	return root + path
}

func wordpressHeaders(token string) map[string]string {
	return map[string]string{headerAuthorization: "Basic " + token, "User-Agent": credentialNetworkUserAgent}
}

func (w *WordPressAdapter) call(ctx context.Context, token, method, path string, payload, out any) error {
	body, err := DoJSON(ctx, method, w.address(ctx, path), payload, wordpressHeaders(token))
	if err != nil {
		return err
	}
	if out == nil {
		return nil
	}
	if err := json.Unmarshal(body, out); err != nil {
		return errors.New("WordPress did not answer with JSON; a security plugin may block its REST API")
	}
	return nil
}

func (w *WordPressAdapter) GetProfile(ctx context.Context, token string) (*UserProfile, error) {
	var user struct {
		ID           int64             `json:"id"`
		Name         string            `json:"name"`
		Username     string            `json:"username"`
		AvatarURLs   map[string]string `json:"avatar_urls"`
		Capabilities map[string]any    `json:"capabilities"`
	}
	if err := w.call(ctx, token, http.MethodGet, "/users/me?context=edit", nil, &user); err != nil {
		return nil, err
	}
	if user.ID <= 0 {
		return nil, &CredentialError{Message: wordpressRejected}
	}
	if allowed, _ := user.Capabilities["publish_posts"].(bool); !allowed {
		return nil, &CredentialError{Message: "This WordPress user can't publish posts. Use an author, editor or administrator."}
	}
	site := strings.TrimPrefix(w.siteURL, "https://")
	return &UserProfile{
		ID: site + ":" + strconv.FormatInt(user.ID, 10), Username: site,
		DisplayName: textutil.FirstNonEmpty(user.Name, user.Username, site), AvatarURL: user.AvatarURLs["96"],
	}, nil
}

func (w *WordPressAdapter) RefreshAccountMetadata(ctx context.Context, token string, _ AccountMetadataRequest) (*UserProfile, error) {
	return w.GetProfile(ctx, token)
}

type wordpressTerm struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

func (w *WordPressAdapter) ListDestinationOptions(ctx context.Context, token string, _ DestinationOptionsInput) (map[string][]DestinationOption, error) {
	var terms []wordpressTerm
	if err := w.call(ctx, token, http.MethodGet, "/categories?per_page=100&orderby=name", nil, &terms); err != nil {
		return nil, err
	}
	options := make([]DestinationOption, 0, len(terms))
	for _, term := range terms {
		options = append(options, DestinationOption{Value: strconv.FormatInt(term.ID, 10), Label: html.UnescapeString(term.Name)})
	}
	return map[string][]DestinationOption{"wordpress_categories": options}, nil
}

// UploadMedia adds a file to the site's media library. Its ID and address
// travel together: the post needs the ID for a featured image and the
// address for everything shown in the text.
func (w *WordPressAdapter) UploadMedia(ctx context.Context, token, _ string, mimeType string, reader io.Reader) (string, error) {
	data, err := io.ReadAll(reader)
	if err != nil {
		return "", fmt.Errorf("reading WordPress media: %w", err)
	}
	headers := wordpressHeaders(token)
	headers[headerContentType] = mimeType
	headers["Content-Disposition"] = `attachment; filename="postmovo` + wordpressExtension(mimeType) + `"`
	body, err := DoRequest(ctx, http.MethodPost, w.address(ctx, "/media"), bytes.NewReader(data), headers)
	if err != nil {
		return "", fmt.Errorf("WordPress media upload: %w", err)
	}
	var media struct {
		ID        int64  `json:"id"`
		SourceURL string `json:"source_url"`
	}
	if json.Unmarshal(body, &media) != nil || media.ID <= 0 || !strings.HasPrefix(media.SourceURL, "http") {
		return "", errors.New("WordPress returned no media file")
	}
	return strconv.FormatInt(media.ID, 10) + "|" + media.SourceURL, nil
}

func wordpressExtension(mimeType string) string {
	switch strings.ToLower(mimeType) {
	case "image/png":
		return ".png"
	case "image/webp":
		return ".webp"
	case "image/gif":
		return ".gif"
	case videoTypeMP4:
		return ".mp4"
	default:
		return ".jpg"
	}
}

// wordpressPost is the post without its tags, which need requests of their own.
func wordpressPost(req *PublishRequest) (map[string]any, error) {
	title := articleTitle(req)
	if title == "" {
		return nil, errors.New("a WordPress post needs a title")
	}
	content, err := markdownToHTML(req.Content)
	if err != nil {
		return nil, err
	}
	payload := map[string]any{"title": title, "status": textutil.FirstNonEmpty(settingString(req.Settings, "status"), "publish")}
	for index, media := range req.PlatformMediaIDs {
		id, source, _ := strings.Cut(media, "|")
		mediaID, parseErr := strconv.ParseInt(id, 10, 64)
		if parseErr != nil {
			return nil, errors.New("a WordPress media file is invalid")
		}
		video := index < len(req.Media) && strings.HasPrefix(req.Media[index].MimeType, "video/")
		if index == 0 && !video && settingBoolDefault(req.Settings, "featured_image", true) {
			payload["featured_media"] = mediaID
			continue
		}
		alt := ""
		if index < len(req.MediaAltTexts) {
			alt = req.MediaAltTexts[index]
		}
		content += wordpressMediaBlock(mediaID, source, alt, video)
	}
	payload["content"] = content
	for _, key := range []string{"slug", "excerpt"} {
		if value := settingString(req.Settings, key); value != "" {
			payload[key] = value
		}
	}
	if category, err := strconv.ParseInt(settingString(req.Settings, "category"), 10, 64); err == nil && category > 0 {
		payload["categories"] = []int64{category}
	}
	return payload, nil
}

func (w *WordPressAdapter) Publish(ctx context.Context, token, _ string, req *PublishRequest) (PublishResult, error) {
	payload, err := wordpressPost(req)
	if err != nil {
		return PublishResult{}, err
	}
	// Tags and the picture's description can be set again without harm, so
	// they come before the write that must happen only once.
	if names := tagList(req.Settings); len(names) > 0 {
		tags, err := w.tagIDs(ctx, token, names)
		if err != nil {
			return PublishResult{}, err
		}
		payload["tags"] = tags
	}
	if err := w.describeFeaturedImage(ctx, token, payload["featured_media"], req.MediaAltTexts); err != nil {
		return PublishResult{}, err
	}
	prepared := PublishResult{ProviderState: "create_post", RetrySafety: PublishRetryNever}
	if err := req.BeginWrite(prepared); err != nil {
		return PublishResult{}, err
	}
	var post struct {
		ID   int64  `json:"id"`
		Link string `json:"link"`
	}
	if err := w.call(ctx, token, http.MethodPost, "/posts", payload, &post); err != nil {
		return prepared, fmt.Errorf("WordPress post: %w", err)
	}
	if post.ID <= 0 {
		return prepared, errors.New("WordPress returned no post ID")
	}
	result := AcceptedPublishResult(strconv.FormatInt(post.ID, 10))
	if IsSafeContentURL(post.Link) {
		result.ExternalURL = post.Link
	}
	return result, req.Checkpoint(result)
}

// describeFeaturedImage writes the alt text of the featured image, always the
// post's first picture, to the media library: themes read it from there. A
// site that refuses the change still gets its post.
func (w *WordPressAdapter) describeFeaturedImage(ctx context.Context, token string, featured any, altTexts []string) error {
	mediaID, ok := featured.(int64)
	if !ok || len(altTexts) == 0 || strings.TrimSpace(altTexts[0]) == "" {
		return nil
	}
	err := w.call(ctx, token, http.MethodPost, "/media/"+strconv.FormatInt(mediaID, 10), map[string]string{"alt_text": strings.TrimSpace(altTexts[0])}, nil)
	if err == nil {
		return nil
	}
	var refused *HTTPError
	if errors.As(err, &refused) && (refused.StatusCode == http.StatusForbidden || refused.StatusCode == http.StatusNotFound) {
		return nil
	}
	return fmt.Errorf("WordPress picture description: %w", err)
}

func wordpressMediaBlock(id int64, source, alt string, video bool) string {
	src := html.EscapeString(source)
	if video {
		return fmt.Sprintf("\n<!-- wp:video {\"id\":%d} -->\n<figure class=\"wp-block-video\"><video controls src=\"%s\"></video></figure>\n<!-- /wp:video -->\n", id, src)
	}
	return fmt.Sprintf("\n<!-- wp:image {\"id\":%d} -->\n<figure class=\"wp-block-image\"><img src=\"%s\" alt=\"%s\" class=\"wp-image-%d\"/></figure>\n<!-- /wp:image -->\n", id, src, html.EscapeString(alt), id)
}

// tagIDs finds the site's tags by name and adds the missing ones.
func (w *WordPressAdapter) tagIDs(ctx context.Context, token string, names []string) ([]int64, error) {
	ids := make([]int64, 0, len(names))
	for _, name := range names {
		var found []wordpressTerm
		if err := w.call(ctx, token, http.MethodGet, "/tags?per_page=100&search="+url.QueryEscape(name), nil, &found); err != nil {
			return nil, fmt.Errorf("WordPress tags: %w", err)
		}
		id := int64(0)
		for _, term := range found {
			if strings.EqualFold(html.UnescapeString(term.Name), name) {
				id = term.ID
				break
			}
		}
		if id == 0 {
			var created wordpressTerm
			if err := w.call(ctx, token, http.MethodPost, "/tags", map[string]string{"name": name}, &created); err != nil {
				return nil, fmt.Errorf("WordPress tag %q: %w", name, err)
			}
			id = created.ID
		}
		if id > 0 {
			ids = append(ids, id)
		}
	}
	return ids, nil
}

// DeletePublishedPost moves the post to the site's trash.
func (w *WordPressAdapter) DeletePublishedPost(ctx context.Context, token, _ string, externalID string) error {
	id, err := strconv.ParseInt(strings.TrimSpace(externalID), 10, 64)
	if err != nil || id <= 0 {
		return errors.New("wordpress delete post: invalid post ID")
	}
	err = w.call(ctx, token, http.MethodDelete, "/posts/"+strconv.FormatInt(id, 10), nil, nil)
	var httpErr *HTTPError
	if errors.As(err, &httpErr) {
		switch httpErr.StatusCode {
		case http.StatusNotFound, http.StatusGone:
			return nil
		case http.StatusUnauthorized, http.StatusForbidden:
			return fmt.Errorf("wordpress delete post: %w", ErrPostDeletePermission)
		}
	}
	return err
}
