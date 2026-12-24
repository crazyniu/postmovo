// Package postmovocloud connects a self-hosted PostMovo to PostMovo's cloud
// with the API key of a PostMovo account. Its channels then sign in with
// PostMovo's own network apps: the cloud keeps their tokens, publishes their
// posts and answers what this server asks about them. All this server holds is
// the key and the names of the channels.
package postmovocloud

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/openpost/backend/internal/platform"
)

const (
	userAgent   = "PostMovo/1.0 (+https://postmovo.com)"
	callTimeout = time.Minute
	answerLimit = 16 << 20
)

// errAnswer is an answer in another form than this version expects.
var errAnswer = &refusal{detail: "This server can't read the answer of PostMovo's cloud. Update your server."}

// client speaks the cloud's public API with the key.
type client struct {
	address *url.URL
	key     string
	http    *http.Client
}

func newClient(address, key string) (*client, error) {
	parsed, err := url.Parse(address)
	if err != nil {
		return nil, fmt.Errorf("the address of PostMovo's cloud: %w", err)
	}
	return &client{address: parsed, key: key, http: &http.Client{
		// The key must never follow a redirect to another host.
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}}, nil
}

// request is one call of the API. A call repeated with the same replay key
// answers with what the first one did.
type request struct {
	method string
	path   string
	replay string
	input  any
}

// reply is what an answer says beside its body.
type reply struct {
	status     int
	retryAfter time.Duration
}

func (c *client) do(ctx context.Context, call request, answer any) (reply, error) {
	ctx, cancel := context.WithTimeout(ctx, callTimeout)
	defer cancel()
	var body io.Reader
	if call.input != nil {
		encoded, err := json.Marshal(call.input)
		if err != nil {
			return reply{}, fmt.Errorf("writing a request to PostMovo's cloud: %w", err)
		}
		body = bytes.NewReader(encoded)
	}
	req, err := http.NewRequestWithContext(ctx, call.method, c.address.String()+call.path, body)
	if err != nil {
		return reply{}, fmt.Errorf("writing a request to PostMovo's cloud: %w", err)
	}
	c.authorize(req)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if call.replay != "" {
		req.Header.Set("Idempotency-Key", call.replay)
	}
	return c.send(req, answer)
}

func (c *client) authorize(req *http.Request) {
	req.Header.Set("Authorization", "Bearer "+c.key)
}

func (c *client) send(req *http.Request, answer any) (reply, error) {
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", userAgent)
	resp, err := c.http.Do(req)
	if err != nil {
		return reply{}, newUnreachable(err)
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, answerLimit+1))
	if err != nil {
		return reply{}, newUnreachable(err)
	}
	result := reply{status: resp.StatusCode}
	if seconds, err := strconv.Atoi(resp.Header.Get("Retry-After")); err == nil && seconds > 0 {
		result.retryAfter = time.Duration(seconds) * time.Second
	}
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return result, newRefusal(result, data)
	}
	if answer != nil && (len(data) > answerLimit || json.Unmarshal(data, answer) != nil) {
		return result, errAnswer
	}
	return result, nil
}

// uploadTarget is where the cloud wants a file: its own API, or its storage
// through an address signed for this one upload.
type uploadTarget struct {
	Method  string            `json:"method"`
	URL     string            `json:"url"`
	Headers map[string]string `json:"headers"`
}

func (c *client) sendFile(ctx context.Context, target uploadTarget, file platform.UploadMediaRequest) error {
	address, err := c.address.Parse(target.URL)
	if err != nil || target.Method == "" || (address.Scheme != "https" && address.Scheme != c.address.Scheme) {
		return errAnswer
	}
	req, err := http.NewRequestWithContext(ctx, target.Method, address.String(), io.NopCloser(file.Reader))
	if err != nil {
		return errAnswer
	}
	req.ContentLength = file.Size
	for name, value := range target.Headers {
		req.Header.Set(name, value)
	}
	if address.Host == c.address.Host {
		c.authorize(req)
	}
	_, err = c.send(req, nil)
	return err
}
