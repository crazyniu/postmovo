// Package api is the PostMovo CLI client for /api/v1.
package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/openpost/cli/internal/transport"
)

const defaultVersion = "dev"

var (
	versionMu     sync.RWMutex
	clientVersion = defaultVersion
)

func SetVersion(version string) {
	version = strings.TrimSpace(version)
	if version == "" {
		version = defaultVersion
	}
	versionMu.Lock()
	clientVersion = version
	versionMu.Unlock()
}

func Version() string {
	versionMu.RLock()
	defer versionMu.RUnlock()
	return clientVersion
}

// Client makes authenticated requests to a PostMovo instance.
type Client struct {
	BaseURL   string
	Token     string
	HTTP      *http.Client
	UserAgent string
	// UploadProgress, when set, receives bytes acknowledged and total bytes
	// during multipart media uploads.
	UploadProgress func(sent, total int64)
}

// New returns a client targeting baseURL with the given bearer token.
// Pass an empty token for unauthenticated calls (e.g. /health).
func New(baseURL, token string) *Client {
	return &Client{
		BaseURL:   strings.TrimRight(baseURL, "/"),
		Token:     token,
		HTTP:      &http.Client{Timeout: 60 * time.Second},
		UserAgent: "openpost-cli/" + Version(),
	}
}

// Error reports a failed API request.
type Error struct {
	StatusCode int          `json:"-"`
	Code       string       `json:"code"`
	Title      string       `json:"title"`
	Detail     string       `json:"detail"`
	Message    string       `json:"message"`
	Issues     []ErrorIssue `json:"errors"`
	// RetryAfter is how long the server asks to wait.
	RetryAfter time.Duration `json:"-"`
}

// ErrorIssue names one part of the request the server refused.
type ErrorIssue struct {
	Location string `json:"location,omitempty"`
	Message  string `json:"message"`
}

func (e *Error) Error() string {
	for _, s := range []string{e.Detail, e.Message, e.Title} {
		if s != "" {
			return fmt.Sprintf("HTTP %d: %s", e.StatusCode, s)
		}
	}
	return fmt.Sprintf("HTTP %d", e.StatusCode)
}

func (c *Client) do(ctx context.Context, method, path string, body any, out any) error {
	_, err := c.send(ctx, method, path, body, out)
	return err
}

// responseMeta is the status and headers of a successful response, whose body
// send has already decoded and closed.
type responseMeta struct {
	StatusCode int
	Header     http.Header
}

func (c *Client) send(ctx context.Context, method, path string, body any, out any) (*responseMeta, error) {
	if method == http.MethodGet && allPages(ctx) {
		return c.getAllPages(ctx, path, out)
	}
	for attempt := 1; ; attempt++ {
		meta, err := c.sendOnce(ctx, method, path, body, out)
		if err == nil || attempt == keyedAttempts || requestKey(ctx) == "" || !Interrupted(err) {
			return meta, err
		}
		select {
		case <-ctx.Done():
			return nil, err
		case <-time.After(time.Duration(attempt) * keyedRetryDelay):
		}
	}
}

func (c *Client) sendOnce(ctx context.Context, method, path string, body any, out any) (*responseMeta, error) {
	u, err := url.Parse(c.BaseURL + path)
	if err != nil {
		return nil, fmt.Errorf("invalid URL %s: %w", c.BaseURL+path, err)
	}
	if err := transport.ValidateURL(u); err != nil {
		return nil, err
	}
	var rdr io.Reader
	if body != nil {
		if r, ok := body.(io.Reader); ok {
			rdr = r
		} else if s, ok := body.(string); ok {
			rdr = strings.NewReader(s)
		} else {
			data, err := json.Marshal(body)
			if err != nil {
				return nil, fmt.Errorf("marshal request: %w", err)
			}
			rdr = bytes.NewReader(data)
		}
	}
	req, err := http.NewRequestWithContext(ctx, method, u.String(), rdr)
	if err != nil {
		return nil, err
	}
	if c.Token != "" {
		req.Header.Set("Authorization", "Bearer "+c.Token)
	}
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("User-Agent", c.UserAgent)
	if key := requestKey(ctx); key != "" {
		req.Header.Set("Idempotency-Key", key)
	}

	client := *c.HTTP
	client.CheckRedirect = transport.NoRedirect
	resp, err := client.Do(req)
	if err != nil {
		recordCommandWrite(ctx, method, 0)
		return nil, fmt.Errorf("request failed: %w", err)
	}
	recordCommandWrite(ctx, method, resp.StatusCode)
	defer func() { _ = resp.Body.Close() }()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		// The server sent headers, so retain a known HTTP refusal rather
		// than guessing that every unreadable response was a success.
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			return nil, &Error{StatusCode: resp.StatusCode, Message: fmt.Sprintf("read response: %v", err)}
		}
		return nil, &interruptedResponse{fmt.Errorf("read response: %w", err)}
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		apiErr := &Error{StatusCode: resp.StatusCode}
		_ = json.Unmarshal(respBody, apiErr)
		if seconds, err := strconv.Atoi(resp.Header.Get("Retry-After")); err == nil {
			apiErr.RetryAfter = time.Duration(seconds) * time.Second
		}
		if apiErr.Message == "" && apiErr.Detail == "" {
			apiErr.Message = strings.TrimSpace(string(respBody))
		}
		return nil, apiErr
	}

	meta := &responseMeta{StatusCode: resp.StatusCode, Header: resp.Header}
	if out == nil || len(respBody) == 0 {
		return meta, nil
	}
	if file, ok := out.(*fileBody); ok {
		*file = respBody
		return meta, nil
	}
	if err := json.Unmarshal(respBody, out); err != nil {
		return nil, &interruptedResponse{fmt.Errorf("decode response: %w", err)}
	}
	return meta, nil
}

// Call sends a request and returns the whole response beside the fields T
// reads from it, so --json keeps fields this version does not know.
func Call[T any](ctx context.Context, c *Client, method, path string, query url.Values, body any) (json.RawMessage, *T, error) {
	if len(query) > 0 {
		path += "?" + query.Encode()
	}
	var raw json.RawMessage
	if err := c.do(ctx, method, "/api/v1"+path, body, &raw); err != nil {
		return nil, nil, err
	}
	var view T
	if len(raw) == 0 {
		return json.RawMessage("{}"), &view, nil
	}
	if err := json.Unmarshal(raw, &view); err != nil {
		return nil, nil, fmt.Errorf("decode response: %w", err)
	}
	return raw, &view, nil
}

// fileBody receives a response that is a file, not JSON.
type fileBody []byte

// Download returns the bytes of a file the API makes.
func (c *Client) Download(ctx context.Context, path string) ([]byte, error) {
	var file fileBody
	err := c.do(ctx, http.MethodGet, path, nil, &file)
	return file, err
}

// Raw sends one request below /api/v1 and returns the answer as it came. An
// answer may be a file, such as an export.
func (c *Client) Raw(ctx context.Context, method, path string, body []byte) ([]byte, error) {
	var payload any
	if body != nil {
		payload = string(body)
	}
	if allPages(ctx) {
		var list json.RawMessage
		err := c.do(ctx, method, "/api/v1"+path, payload, &list)
		return list, err
	}
	var file fileBody
	err := c.do(ctx, method, "/api/v1"+path, payload, &file)
	return file, err
}

func (c *Client) GetJSON(ctx context.Context, path string, out any) error {
	return c.do(ctx, http.MethodGet, path, nil, out)
}

func (c *Client) PostJSON(ctx context.Context, path string, body, out any) error {
	return c.do(ctx, http.MethodPost, path, body, out)
}

func (c *Client) DeleteJSON(ctx context.Context, path string, out any) error {
	return c.do(ctx, http.MethodDelete, path, nil, out)
}

func doJSON[Resp any](ctx context.Context, c *Client, method, path string, body any) (*Resp, error) {
	var out Resp
	if err := c.do(ctx, method, path, body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func listQuery(limit, offset int, filters map[string]string) url.Values {
	query := url.Values{}
	for name, value := range filters {
		if value != "" {
			query.Set(name, value)
		}
	}
	if limit > 0 {
		query.Set("limit", strconv.Itoa(limit))
	}
	if offset > 0 {
		query.Set("offset", strconv.Itoa(offset))
	}
	return query
}

func getList[T any](ctx context.Context, c *Client, path string, query url.Values) ([]T, error) {
	if len(query) > 0 {
		path += "?" + query.Encode()
	}
	var out []T
	if err := c.GetJSON(ctx, path, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// ErrAuthRequired is returned when a call needs a token and none is set.
var ErrAuthRequired = errors.New("not logged in: run `postmovo auth login` or set POSTMOVO_TOKEN")

func (c *Client) CheckToken() error {
	if c.Token == "" {
		return ErrAuthRequired
	}
	return nil
}

// Health is the public /api/v1/health probe.
func (c *Client) Health(ctx context.Context) error {
	var out struct {
		Status string `json:"status"`
	}
	if err := c.GetJSON(ctx, "/api/v1/health", &out); err != nil {
		return err
	}
	if out.Status != "ok" {
		return fmt.Errorf("health: unexpected status %q", out.Status)
	}
	return nil
}

type Readiness struct {
	Status   string `json:"status"`
	Database string `json:"database"`
}

// Ready is the public /api/v1/ready dependency probe.
func (c *Client) Ready(ctx context.Context) (*Readiness, error) {
	var out Readiness
	if err := c.GetJSON(ctx, "/api/v1/ready", &out); err != nil {
		return nil, err
	}
	if out.Status != "ready" {
		return nil, fmt.Errorf("readiness: unexpected status %q", out.Status)
	}
	if out.Database != "ok" {
		return nil, fmt.Errorf("readiness: unexpected database status %q", out.Database)
	}
	return &out, nil
}
