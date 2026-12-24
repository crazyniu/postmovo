package postmovocloud

import (
	"context"
	"encoding/json"
	"errors"
	"maps"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/openpost/backend/internal/platform"
	"github.com/openpost/backend/internal/platform/relay"
	"github.com/openpost/backend/internal/youtubepolicy"
)

const (
	offerTimeout = 5 * time.Second
	offerLasts   = 10 * time.Minute
	offerRetry   = 30 * time.Second
)

var (
	errNoWorkspace = &refusal{reply: reply{status: http.StatusForbidden}, detail: "The account of your PostMovo API key can't connect channels in any workspace."}
	errSignIn      = errors.New("the sign-in page is not the one this server opened")
)

// Cloud is the PostMovo account this server's channels sign in with.
type Cloud struct {
	client *client
	// pauses are the waits between the first looks at a post on its way out.
	pauses []time.Duration

	mu         sync.Mutex
	offer      offer
	offerErr   error
	offerUntil time.Time
}

// offer is what the account can connect, and the workspace it goes to.
type offer struct {
	workspaceID string
	networks    map[string]bool
}

// New prepares the connection to the API at an address, without calling it yet.
func New(address, key string) (*Cloud, error) {
	client, err := newClient(address, key)
	if err != nil {
		return nil, err
	}
	return &Cloud{client: client, pauses: []time.Duration{4 * time.Second, 6 * time.Second, 10 * time.Second}}, nil
}

// Networks lists the networks the account can connect now.
func (c *Cloud) Networks(ctx context.Context) (map[string]bool, error) {
	current, err := c.currentOffer(ctx)
	return current.networks, err
}

// Workspace is the account's workspace new channels are connected in.
func (c *Cloud) Workspace(ctx context.Context) (string, error) {
	current, err := c.currentOffer(ctx)
	return current.workspaceID, err
}

func (c *Cloud) currentOffer(ctx context.Context) (offer, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if time.Now().Before(c.offerUntil) {
		return c.offer, c.offerErr
	}
	// The next page needs the answer too, even when this one was closed.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), offerTimeout)
	defer cancel()
	c.offer, c.offerErr = c.readOffer(ctx)
	lasts := offerLasts
	if c.offerErr != nil {
		lasts = offerRetry
	}
	c.offerUntil = time.Now().Add(lasts)
	return c.offer, c.offerErr
}

func (c *Cloud) readOffer(ctx context.Context) (offer, error) {
	var workspaces []struct {
		ID         string `json:"id"`
		CanConnect bool   `json:"can_connect"`
	}
	if _, err := c.client.do(ctx, request{method: http.MethodGet, path: "/workspaces"}, &workspaces); err != nil {
		return offer{}, err
	}
	current := offer{networks: map[string]bool{}}
	for _, workspace := range workspaces {
		if workspace.CanConnect {
			current.workspaceID = workspace.ID
			break
		}
	}
	if current.workspaceID == "" {
		return offer{}, errNoWorkspace
	}
	var networks []struct {
		Platform string `json:"platform"`
		Status   string `json:"status"`
	}
	path := "/accounts/providers?" + url.Values{"workspace_id": {current.workspaceID}}.Encode()
	if _, err := c.client.do(ctx, request{method: http.MethodGet, path: path}, &networks); err != nil {
		return offer{}, err
	}
	for _, network := range networks {
		// The account connects YouTube in the cloud's own app only.
		if network.Status == "available" && !youtubepolicy.IsYouTube(network.Platform) {
			current.networks[network.Platform] = true
		}
	}
	return current, nil
}

// SignInPage is the cloud's page where a person signs in to one network. It
// sends them back to the return address.
func (c *Cloud) SignInPage(ctx context.Context, workspaceID, network, returnURL string) (string, error) {
	var link struct {
		URL string `json:"url"`
	}
	_, err := c.client.do(ctx, request{method: http.MethodPost, path: "/connect-links", input: map[string]any{
		"workspace_id": workspaceID, "return_url": returnURL, "platforms": []string{network},
	}}, &link)
	if err != nil {
		return "", err
	}
	if page, err := url.Parse(link.URL); err != nil || page.Host == "" || (page.Scheme != "https" && page.Scheme != c.client.address.Scheme) {
		return "", errAnswer
	}
	return link.URL, nil
}

// Connected lists the channels a person connected on a sign-in page. The
// browser only names the page, so the rest comes from the cloud: it must be the
// page this server opened with that state.
func (c *Cloud) Connected(ctx context.Context, workspaceID, linkID, state, network string) ([]platform.SelectedAccount, error) {
	var link struct {
		ReturnURL  string   `json:"return_url"`
		Status     string   `json:"status"`
		AccountIDs []string `json:"account_ids"`
	}
	path := "/connect-links/" + url.PathEscape(linkID) + "?" + url.Values{"workspace_id": {workspaceID}}.Encode()
	if _, err := c.client.do(ctx, request{method: http.MethodGet, path: path}, &link); err != nil {
		return nil, err
	}
	page, err := url.Parse(link.ReturnURL)
	if err != nil || state == "" || page.Query().Get("state") != state || link.Status != "connected" || len(link.AccountIDs) == 0 {
		return nil, errSignIn
	}
	channels := make([]platform.SelectedAccount, 0, len(link.AccountIDs))
	for _, accountID := range link.AccountIDs {
		info, err := c.describe(ctx, accountID)
		if err != nil {
			return nil, err
		}
		if info.Platform != network || info.ExternalID == "" {
			return nil, errSignIn
		}
		channels = append(channels, platform.SelectedAccount{
			AccountID: info.ExternalID, AccountUsername: info.Username, DisplayName: info.DisplayName,
			AccountAvatarURL: info.AvatarURL, InstanceURL: info.InstanceURL,
			Token: &platform.TokenResult{
				AccessToken: channelRef{workspaceID: workspaceID, accountID: accountID}.token(),
				TokenType:   platform.ConnectionModePostMovo,
				Extra:       map[string]string{"scope": info.GrantedScopes},
			},
			CapabilityState: throughCloud(info.CapabilityState),
		})
	}
	return channels, nil
}

// channelRef names a channel in the cloud. It is stored where a channel of the
// server's own app has its access token, but it is no secret: without the key
// it opens nothing.
type channelRef struct{ workspaceID, accountID string }

func (r channelRef) token() string { return r.workspaceID + ":" + r.accountID }

// parseChannel refuses anything but two IDs. A channel that was connected with
// an app of this server has a real token there, which must not leave it.
func parseChannel(token string) (channelRef, error) {
	workspaceID, accountID, _ := strings.Cut(token, ":")
	if uuid.Validate(workspaceID) != nil || uuid.Validate(accountID) != nil {
		return channelRef{}, relay.Reconnect().Err()
	}
	return channelRef{workspaceID: workspaceID, accountID: accountID}, nil
}

// throughCloud marks what is stored about a channel, so this server knows
// which way to reach it.
func throughCloud(state map[string]string) map[string]string {
	marked := maps.Clone(state)
	if marked == nil {
		marked = map[string]string{}
	}
	marked[platform.CapabilityStateVia] = platform.ConnectionModePostMovo
	return marked
}

func relayPath(accountID string) string { return "/relay/accounts/" + url.PathEscape(accountID) }

// describe reads what the cloud knows about a connected channel.
func (c *Cloud) describe(ctx context.Context, accountID string) (relay.ChannelInfo, error) {
	var info relay.ChannelInfo
	if _, err := c.client.do(ctx, request{method: http.MethodGet, path: relayPath(accountID)}, &info); err != nil {
		return info, asNetwork(err)
	}
	if info.NeedsReconnect {
		return info, relay.Reconnect().Err()
	}
	return info, nil
}

// Relay makes one call of the network's adapter where the channel is signed in.
func (c *Cloud) Relay(ctx context.Context, accountID, call string, input any) (json.RawMessage, error) {
	var answer relay.CallAnswer
	path := relayPath(accountID) + "/calls/" + url.PathEscape(call)
	if _, err := c.client.do(ctx, request{method: http.MethodPost, path: path, input: input}, &answer); err != nil {
		return nil, asNetwork(err)
	}
	if answer.Failure != nil {
		return nil, answer.Failure.Err()
	}
	return answer.Result, nil
}

// release ends a channel's connection in the cloud. The cloud keeps a channel
// the person also uses there. One the key no longer reaches needs no goodbye.
func (c *Cloud) release(ctx context.Context, accountID string) error {
	_, err := c.client.do(ctx, request{method: http.MethodDelete, path: relayPath(accountID)}, nil)
	var refused *refusal
	if errors.As(err, &refused) {
		switch refused.status {
		case http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound:
			return nil
		}
	}
	return err
}
