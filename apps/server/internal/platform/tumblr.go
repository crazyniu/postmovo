package platform

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/openpost/backend/internal/providerlimits"
	"github.com/openpost/backend/internal/textutil"
)

// TumblrAdapter posts to any blog of the connected Tumblr user in Tumblr's
// block format (NPF).
type TumblrAdapter struct {
	oauthNetworkApp
	apiURL string
}

var (
	tumblrBlogName = regexp.MustCompile(`^[A-Za-z0-9-]{1,64}$`)
	tumblrLink     = regexp.MustCompile(`https?://[^\s<>"]+`)
)

func NewTumblrAdapter(clientID, clientSecret, redirectURI string) *TumblrAdapter {
	return &TumblrAdapter{
		oauthNetworkApp: oauthNetworkApp{
			name: providerTumblr, clientID: clientID, clientSecret: clientSecret, redirectURI: redirectURI,
			authorizeURL: "https://www.tumblr.com/oauth2/authorize", tokenURL: "https://api.tumblr.com/v2/oauth2/token",
			scopes: []string{"basic", "write", "offline_access"},
		},
		apiURL: "https://api.tumblr.com/v2",
	}
}

type tumblrBlog struct {
	Name    string `json:"name"`
	Title   string `json:"title"`
	Primary bool   `json:"primary"`
	Avatar  []struct {
		Width int    `json:"width"`
		URL   string `json:"url"`
	} `json:"avatar"`
}

func (t *TumblrAdapter) blogs(ctx context.Context, token string) ([]tumblrBlog, error) {
	body, err := DoRequest(ctx, http.MethodGet, t.apiURL+"/user/info", nil, bearerHeaders(token))
	if err != nil {
		return nil, fmt.Errorf("tumblr profile: %w", err)
	}
	var response struct {
		Response struct {
			User struct {
				Blogs []tumblrBlog `json:"blogs"`
			} `json:"user"`
		} `json:"response"`
	}
	if json.Unmarshal(body, &response) != nil || len(response.Response.User.Blogs) == 0 {
		return nil, errors.New("tumblr returned no blog")
	}
	return response.Response.User.Blogs, nil
}

// GetProfile names the connection after the user's primary blog, which is
// also where posts go unless the post picks another blog.
func (t *TumblrAdapter) GetProfile(ctx context.Context, token string) (*UserProfile, error) {
	blogs, err := t.blogs(ctx, token)
	if err != nil {
		return nil, err
	}
	blog := blogs[0]
	for _, candidate := range blogs {
		if candidate.Primary {
			blog = candidate
			break
		}
	}
	avatar := ""
	if len(blog.Avatar) > 0 {
		avatar = blog.Avatar[0].URL
	}
	return oauthProfile(blog.Name, blog.Name, blog.Title, avatar)
}

func (t *TumblrAdapter) RefreshAccountMetadata(ctx context.Context, token string, _ AccountMetadataRequest) (*UserProfile, error) {
	return t.GetProfile(ctx, token)
}

func (t *TumblrAdapter) ListDestinationOptions(ctx context.Context, token string, _ DestinationOptionsInput) (map[string][]DestinationOption, error) {
	blogs, err := t.blogs(ctx, token)
	if err != nil {
		return nil, err
	}
	options := make([]DestinationOption, 0, len(blogs))
	for _, blog := range blogs {
		options = append(options, DestinationOption{Value: blog.Name, Label: textutil.FirstNonEmpty(blog.Title, blog.Name)})
	}
	return map[string][]DestinationOption{"tumblr_blogs": options}, nil
}

// tumblrTextBlocks turns every paragraph into a block with live links.
func tumblrTextBlocks(text string) []map[string]any {
	blocks := []map[string]any{}
	for _, paragraph := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n\n") {
		runes := []rune(strings.TrimSpace(paragraph))
		for len(runes) > 0 {
			size := min(len(runes), providerlimits.TumblrBlockTextLimit)
			block := map[string]any{"type": "text", "text": string(runes[:size])}
			if links := tumblrLinks(string(runes[:size])); len(links) > 0 {
				block["formatting"] = links
			}
			blocks = append(blocks, block)
			runes = runes[size:]
		}
	}
	return blocks
}

// tumblrLinks marks web addresses; Tumblr counts positions in code points.
func tumblrLinks(text string) []map[string]any {
	spans := tumblrLink.FindAllStringIndex(text, -1)
	links := make([]map[string]any, 0, len(spans))
	for _, span := range spans {
		address := trimAddress(text[span[0]:span[1]])
		start := utf8.RuneCountInString(text[:span[0]])
		links = append(links, map[string]any{"type": "link", "url": address, "start": start, "end": start + utf8.RuneCountInString(address)})
	}
	return links
}

// trimAddress drops the punctuation that follows a web address in a sentence.
// A closing bracket stays when the address itself opened it.
func trimAddress(address string) string {
	for address != "" {
		last := address[len(address)-1]
		if last == ')' && strings.Count(address, "(") >= strings.Count(address, ")") {
			return address
		}
		if !strings.ContainsRune(".,!?;:)'", rune(last)) {
			return address
		}
		address = address[:len(address)-1]
	}
	return address
}

func tumblrMediaBlock(index int, item UploadMediaRequest, alt string) map[string]any {
	media := map[string]any{"type": item.MimeType, "identifier": tumblrPart(index)}
	if item.Width > 0 && item.Height > 0 {
		media["width"], media["height"] = item.Width, item.Height
	}
	if isVideoMime(item.MimeType) {
		return map[string]any{"type": "video", "media": media}
	}
	block := map[string]any{"type": "image", "media": []map[string]any{media}}
	if alt = strings.TrimSpace(alt); alt != "" {
		block["alt_text"] = alt
	}
	return block
}

func tumblrPart(index int) string { return "file-" + strconv.Itoa(index) }

// tumblrPost builds the request body: pictures first, as Tumblr's own app
// does, then the title and text.
func tumblrPost(req *PublishRequest, media []UploadMediaRequest) (map[string]any, error) {
	content := make([]map[string]any, 0, len(media)+4)
	for index, item := range media {
		alt := ""
		if index < len(req.MediaAltTexts) {
			alt = req.MediaAltTexts[index]
		}
		content = append(content, tumblrMediaBlock(index, item, alt))
	}
	if title := optionalTitle(req); title != "" {
		content = append(content, map[string]any{"type": "text", "subtype": "heading1", "text": title})
	}
	content = append(content, tumblrTextBlocks(req.Content)...)
	if len(content) == 0 {
		return nil, errors.New("a Tumblr post needs text or media")
	}
	post := map[string]any{"content": content, "state": textutil.FirstNonEmpty(settingString(req.Settings, "status"), "published")}
	if tags := tagList(req.Settings); len(tags) > 0 {
		post["tags"] = strings.Join(tags, ",")
	}
	if source := settingString(req.Settings, "source_url"); source != "" {
		post["source_url"] = source
	}
	return post, nil
}

func (t *TumblrAdapter) Publish(ctx context.Context, token, accountID string, req *PublishRequest) (PublishResult, error) {
	return t.PublishWithMedia(ctx, token, accountID, req, nil)
}

func (t *TumblrAdapter) PublishWithMedia(ctx context.Context, token, accountID string, req *PublishRequest, media []UploadMediaRequest) (PublishResult, error) {
	blog := textutil.FirstNonEmpty(settingString(req.Settings, "blog"), accountID)
	if !tumblrBlogName.MatchString(blog) {
		return PublishResult{}, errors.New("choose the Tumblr blog for this post")
	}
	post, err := tumblrPost(req, media)
	if err != nil {
		return PublishResult{}, err
	}
	payload, err := json.Marshal(post)
	if err != nil {
		return PublishResult{}, err
	}
	postID := ""
	result, err := executePublishWrite(req, "create_post", func() (string, error) {
		body, err := t.send(ctx, token, blog, payload, media)
		if err != nil {
			return "", fmt.Errorf("tumblr post: %w", err)
		}
		var created struct {
			Response struct {
				ID json.Number `json:"id"`
			} `json:"response"`
		}
		if json.Unmarshal(body, &created) != nil || created.Response.ID == "" {
			return "", errors.New("tumblr returned no post ID")
		}
		postID = created.Response.ID.String()
		return blog + ":" + postID, nil
	})
	if err == nil {
		result.ExternalURL = "https://www.tumblr.com/" + blog + "/" + postID
	}
	return result, err
}

func (t *TumblrAdapter) send(ctx context.Context, token, blog string, payload []byte, media []UploadMediaRequest) ([]byte, error) {
	endpoint := t.apiURL + "/blog/" + url.PathEscape(blog) + "/posts"
	if len(media) == 0 {
		return DoJSON(ctx, http.MethodPost, endpoint, json.RawMessage(payload), bearerHeaders(token))
	}
	return streamMultipart(ctx, endpoint, bearerHeaders(token), func(form *multipart.Writer) error {
		if err := writeFormPart(form, "json", "", contentTypeJSON, strings.NewReader(string(payload))); err != nil {
			return err
		}
		for index, item := range media {
			if err := writeFormPart(form, tumblrPart(index), discordFilename(item.Filename, index), item.MimeType, item.Reader); err != nil {
				return err
			}
		}
		return nil
	})
}

// streamMultipart sends a form while it is written, so a video never sits in
// memory as a whole.
func streamMultipart(ctx context.Context, endpoint string, headers map[string]string, write func(*multipart.Writer) error) ([]byte, error) {
	reader, writer := io.Pipe()
	form := multipart.NewWriter(writer)
	headers[headerContentType] = form.FormDataContentType()
	go func() {
		err := write(form)
		if closeErr := form.Close(); err == nil {
			err = closeErr
		}
		_ = writer.CloseWithError(err)
	}()
	defer func() { _ = reader.Close() }()
	return doUploadNoRedirect(ctx, http.MethodPost, endpoint, reader, headers)
}

func writeFormPart(form *multipart.Writer, field, filename, mimeType string, content io.Reader) error {
	disposition := `form-data; name="` + field + `"`
	if filename != "" {
		disposition += `; filename="` + strings.NewReplacer(`"`, "", "\\", "", "\r", "", "\n", "").Replace(filename) + `"`
	}
	part, err := form.CreatePart(textproto.MIMEHeader{"Content-Disposition": {disposition}, headerContentType: {mimeType}})
	if err != nil {
		return err
	}
	_, err = io.Copy(part, content)
	return err
}

func (t *TumblrAdapter) DeletePublishedPost(ctx context.Context, token, _ string, externalID string) error {
	blog, id, ok := strings.Cut(externalID, ":")
	if !ok || !tumblrBlogName.MatchString(blog) || !numericContent.MatchString(id) {
		return errors.New("tumblr delete post: invalid post ID")
	}
	_, err := DoFormURLEncoded(ctx, http.MethodPost, t.apiURL+"/blog/"+blog+"/post/delete", map[string]string{"id": id}, bearerHeaders(token))
	return deletedOrGone(providerTumblr, err)
}
