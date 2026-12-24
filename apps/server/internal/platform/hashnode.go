package platform

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"

	"github.com/openpost/backend/internal/providerlimits"
	"github.com/openpost/backend/internal/textutil"
)

// HashnodeAdapter publishes Markdown articles to a Hashnode blog with the
// author's access token. Since May 2026 Hashnode answers its API only for
// blogs on its Pro plan.
type HashnodeAdapter struct {
	BaseAdapter
	apiURL string
}

func NewHashnodeAdapter() *HashnodeAdapter {
	return &HashnodeAdapter{apiURL: "https://gql-beta.hashnode.com"}
}

var hashnodeSlug = regexp.MustCompile(`[^a-z0-9]+`)

func (*HashnodeAdapter) AuthorizationGrantDescriptor() AuthorizationGrantDescriptor {
	return credentialGrantDescriptor(providerHashnode, "hashnode_access_token")
}

func (*HashnodeAdapter) CredentialFields() []CredentialField {
	return []CredentialField{{Key: "access_token", Kind: "password"}}
}

func (*HashnodeAdapter) ExchangeCode(context.Context, string, map[string]string) (*TokenResult, error) {
	return nil, errNoOAuthRedirect("Hashnode")
}

func (*HashnodeAdapter) UploadMedia(context.Context, string, string, string, io.Reader) (string, error) {
	return "", errors.New("hashnode articles take pictures as links in the text")
}

func (h *HashnodeAdapter) ConnectWithCredentials(ctx context.Context, values map[string]string) (*CredentialConnection, error) {
	token := strings.TrimSpace(values["access_token"])
	if token == "" {
		return nil, &CredentialError{Message: "Enter your Hashnode access token."}
	}
	account, err := h.account(ctx, token)
	if err != nil {
		return nil, credentialRequestError(err, "Hashnode refused this access token. Create a new one under Account settings › Developer.")
	}
	if len(account.Publications.Edges) == 0 {
		return nil, &CredentialError{Message: "This Hashnode account has no blog yet. Create one on Hashnode first."}
	}
	return &CredentialConnection{Token: &TokenResult{AccessToken: token, TokenType: tokenTypeBearer}, Profile: account.profile()}, nil
}

type hashnodeAccount struct {
	ID             string `json:"id"`
	Username       string `json:"username"`
	Name           string `json:"name"`
	ProfilePicture string `json:"profilePicture"`
	Publications   struct {
		Edges []struct {
			Node struct {
				ID    string `json:"id"`
				Title string `json:"title"`
			} `json:"node"`
		} `json:"edges"`
	} `json:"publications"`
}

func (a hashnodeAccount) profile() *UserProfile {
	return &UserProfile{ID: a.ID, Username: a.Username, DisplayName: textutil.FirstNonEmpty(a.Name, a.Username), AvatarURL: a.ProfilePicture}
}

// query sends one GraphQL request. GraphQL reports refusals inside a 200
// answer; only the error's code is kept, never its text.
func (h *HashnodeAdapter) query(ctx context.Context, token, query string, variables map[string]any, out any) error {
	body, err := DoJSON(ctx, http.MethodPost, h.apiURL, map[string]any{"query": query, "variables": variables}, map[string]string{
		headerAuthorization: bearerPrefix + token, "User-Agent": credentialNetworkUserAgent,
	})
	if err != nil {
		return err
	}
	var response struct {
		Data   json.RawMessage `json:"data"`
		Errors []struct {
			Extensions struct {
				Code string `json:"code"`
			} `json:"extensions"`
		} `json:"errors"`
	}
	if err := json.Unmarshal(body, &response); err != nil {
		return errors.New("hashnode did not answer with JSON")
	}
	if len(response.Errors) > 0 {
		switch code := response.Errors[0].Extensions.Code; code {
		case "UNAUTHENTICATED":
			return &HTTPError{StatusCode: http.StatusUnauthorized, Code: code}
		case "FORBIDDEN":
			return &HTTPError{StatusCode: http.StatusForbidden, Code: code}
		case "BAD_USER_INPUT", "GRAPHQL_VALIDATION_FAILED", "GRAPHQL_PARSE_FAILED", "NOT_FOUND":
			return &HTTPError{StatusCode: http.StatusUnprocessableEntity, Code: code}
		default:
			return fmt.Errorf("hashnode refused the request (%s)", textutil.FirstNonEmpty(code, "no code"))
		}
	}
	return json.Unmarshal(response.Data, out)
}

func (h *HashnodeAdapter) account(ctx context.Context, token string) (hashnodeAccount, error) {
	var data struct {
		Me hashnodeAccount `json:"me"`
	}
	err := h.query(ctx, token, `query { me { id username name profilePicture publications(first: 50) { edges { node { id title } } } } }`, nil, &data)
	if err == nil && data.Me.ID == "" {
		err = errors.New("hashnode returned no account")
	}
	return data.Me, err
}

func (h *HashnodeAdapter) GetProfile(ctx context.Context, token string) (*UserProfile, error) {
	account, err := h.account(ctx, token)
	if err != nil {
		return nil, err
	}
	return account.profile(), nil
}

func (h *HashnodeAdapter) RefreshAccountMetadata(ctx context.Context, token string, _ AccountMetadataRequest) (*UserProfile, error) {
	return h.GetProfile(ctx, token)
}

func (h *HashnodeAdapter) ListDestinationOptions(ctx context.Context, token string, _ DestinationOptionsInput) (map[string][]DestinationOption, error) {
	account, err := h.account(ctx, token)
	if err != nil {
		return nil, err
	}
	blogs := make([]DestinationOption, 0, len(account.Publications.Edges))
	for _, edge := range account.Publications.Edges {
		blogs = append(blogs, DestinationOption{Value: edge.Node.ID, Label: edge.Node.Title})
	}
	return map[string][]DestinationOption{"hashnode_publications": blogs}, nil
}

func (h *HashnodeAdapter) Publish(ctx context.Context, token, _ string, req *PublishRequest) (PublishResult, error) {
	title := articleTitle(req)
	if title == "" || strings.TrimSpace(req.Content) == "" {
		return PublishResult{}, errors.New("a Hashnode article needs a title and text")
	}
	blog := settingString(req.Settings, "publication")
	if blog == "" {
		return PublishResult{}, errors.New("choose the Hashnode blog for this article")
	}
	input := map[string]any{"publicationId": blog, "title": title, "contentMarkdown": keepLineBreaks(req.Content)}
	tags := []map[string]string{}
	for _, name := range tagList(req.Settings) {
		if slug := strings.Trim(hashnodeSlug.ReplaceAllString(strings.ToLower(name), "-"), "-"); slug != "" {
			tags = append(tags, map[string]string{"slug": slug, "name": name})
		}
	}
	if len(tags) > providerlimits.HashnodeMaxTags {
		return PublishResult{}, fmt.Errorf("a Hashnode article takes at most %d tags", providerlimits.HashnodeMaxTags)
	}
	if len(tags) > 0 {
		input["tags"] = tags
	}
	if canonical := settingString(req.Settings, "canonical_url"); canonical != "" {
		input["originalArticleURL"] = canonical
	}
	prepared := PublishResult{ProviderState: "publish_post", RetrySafety: PublishRetryNever}
	if err := req.BeginWrite(prepared); err != nil {
		return PublishResult{}, err
	}
	var data struct {
		PublishPost struct {
			Post struct {
				ID  string `json:"id"`
				URL string `json:"url"`
			} `json:"post"`
		} `json:"publishPost"`
	}
	err := h.query(ctx, token, `mutation Publish($input: PublishPostInput!) { publishPost(input: $input) { post { id url } } }`, map[string]any{"input": input}, &data)
	if err != nil {
		return prepared, fmt.Errorf("hashnode article: %w", err)
	}
	post := data.PublishPost.Post
	if post.ID == "" {
		return prepared, errors.New("hashnode returned no article ID")
	}
	result := AcceptedPublishResult(post.ID)
	if IsSafeContentURL(post.URL) {
		result.ExternalURL = post.URL
	}
	return result, req.Checkpoint(result)
}
