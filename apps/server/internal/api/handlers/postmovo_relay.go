package handlers

// PostMovo fork: the cloud's half of a self-hosted PostMovo that connects its
// channels with a PostMovo API key instead of network apps of its own. The
// networks' tokens stay here. The other server connects through a connect link,
// publishes through the ordinary API, and asks here for everything else its
// screens show about a channel: one call of the network's adapter at a time,
// from the list in internal/platform/relay.

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/openpost/backend/internal/api/middleware"
	"github.com/openpost/backend/internal/capabilities"
	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/platform"
	"github.com/openpost/backend/internal/platform/relay"
	"github.com/openpost/backend/internal/services/accountavatar"
	"github.com/openpost/backend/internal/services/postmovoplans"
	"github.com/openpost/backend/internal/services/ratelimit"
	"github.com/openpost/backend/internal/services/workspaceaccess"
	"github.com/openpost/backend/internal/settingx"
	"github.com/openpost/backend/internal/youtubepolicy"
)

const (
	// A server reads each recent post's numbers and comments a few times an
	// hour, so the limit is far above what one person's channels need.
	relayCallLimit   = 600
	relayCallWindow  = 15 * time.Minute
	relayCallTimeout = 50 * time.Second
)

// RelayHandler answers self-hosted servers.
type RelayHandler struct {
	channels *DestinationOptionsHandler
	oauth    *OAuthHandler
	limiter  *ratelimit.Limiter
	plans    *postmovoplans.Service
}

// NewRelayHandler uses the channel options' adapters and tokens, and the
// connection handler to end a connection.
func NewRelayHandler(channels *DestinationOptionsHandler, oauth *OAuthHandler) *RelayHandler {
	return &RelayHandler{channels: channels, oauth: oauth, limiter: ratelimit.New()}
}

// WithPlans lets a server without a plan read its channels only.
func (h *RelayHandler) WithPlans(entitlement any) *RelayHandler {
	h.plans = planCounts(entitlement)
	return h
}

type RelayChannelInput struct {
	AccountID string `path:"account_id"`
}

type RelayChannelOutput struct {
	Body relay.ChannelInfo
}

type RelayCallInput struct {
	AccountID string `path:"account_id"`
	Call      string `path:"call"`
	Body      json.RawMessage
}

type RelayCallOutput struct {
	Body relay.CallAnswer
}

func (h *RelayHandler) RegisterRoutes(api huma.API) {
	authenticated := huma.Middlewares{middleware.AuthMiddleware(api, h.channels.auth)}
	huma.Register(api, huma.Operation{
		OperationID: middleware.OperationGetRelayChannel, Method: http.MethodGet, Path: "/relay/accounts/{account_id}",
		Summary: "Describe a channel to a self-hosted PostMovo", Hidden: true, Tags: []string{tagAccounts},
		Middlewares: authenticated, Errors: []int{403, 404, 429},
	}, h.describe)
	huma.Register(api, huma.Operation{
		OperationID: middleware.OperationCallRelayChannel, Method: http.MethodPost, Path: "/relay/accounts/{account_id}/calls/{call}",
		Summary: "Make one network call for a self-hosted PostMovo", Hidden: true, Tags: []string{tagAccounts},
		Middlewares: authenticated, Errors: []int{400, 402, 403, 404, 429},
	}, h.call)
	huma.Register(api, huma.Operation{
		OperationID: middleware.OperationReleaseRelayChannel, Method: http.MethodDelete, Path: "/relay/accounts/{account_id}",
		Summary: "End a connection a self-hosted PostMovo made", Hidden: true, Tags: []string{tagAccounts},
		Middlewares: authenticated, Errors: []int{403, 404, 429, 502},
	}, h.release)
}

// channel loads a connected channel the caller may use at the level.
func (h *RelayHandler) channel(ctx context.Context, accountID string, level workspaceaccess.Level) (models.SocialAccount, error) {
	userID := middleware.GetUserID(ctx)
	if !h.limiter.Allow(userID, relayCallLimit, relayCallWindow) {
		return models.SocialAccount{}, huma.ErrorWithHeaders(
			huma.Error429TooManyRequests("Your server asks for too much at once. Try again in a few minutes."),
			http.Header{"Retry-After": []string{strconv.Itoa(int((relayCallWindow / 5).Seconds()))}},
		)
	}
	var account models.SocialAccount
	if err := h.channels.db.NewSelect().Model(&account).Where("id = ? AND is_active = ?", accountID, true).Scan(ctx); err != nil {
		return account, huma.Error404NotFound("connected account not found")
	}
	return account, requireWorkspaceLevel(ctx, h.channels.db, account.WorkspaceID, userID, level)
}

func (h *RelayHandler) describe(ctx context.Context, input *RelayChannelInput) (*RelayChannelOutput, error) {
	account, err := h.channel(ctx, input.AccountID, workspaceaccess.LevelRead)
	if err != nil {
		return nil, err
	}
	if youtubepolicy.IsYouTube(account.Platform) {
		return nil, huma.Error403Forbidden("YouTube works only with a Google app of your own. Set one up on your server.")
	}
	picture := account.AccountAvatarURL
	if accountavatar.IsCached(picture) {
		picture = h.oauth.frontendURL + picture
	}
	return &RelayChannelOutput{Body: relay.ChannelInfo{
		ID: account.ID, Platform: account.Platform, ExternalID: account.AccountID, Username: account.AccountUsername,
		DisplayName: account.DisplayName, AvatarURL: picture, InstanceURL: account.InstanceURL, GrantedScopes: account.GrantedScopes,
		CapabilityState: accountCapabilityState(account), NeedsReconnect: needsReconnect(account),
	}}, nil
}

func accountCapabilityState(account models.SocialAccount) map[string]string {
	return settingx.ReadPersistedStrings(account.CapabilityState, account.Platform+" account capability state")
}

func (h *RelayHandler) call(ctx context.Context, input *RelayCallInput) (*RelayCallOutput, error) {
	changes, known := relay.Writes(input.Call)
	if !known {
		// Not 404: that tells the other server the channel is gone.
		return nil, huma.Error400BadRequest("PostMovo's cloud has no such call. Update your server.")
	}
	level := workspaceaccess.LevelRead
	if changes {
		level = workspaceaccess.LevelEdit
	}
	account, err := h.channel(ctx, input.AccountID, level)
	if err != nil {
		return nil, err
	}
	if changes {
		if err := requirePublishingPlan(ctx, h.plans, h.channels.db, account.WorkspaceID); err != nil {
			return nil, err
		}
	}
	// X bills every read and write, so its numbers and comments stay in the
	// cloud app, which budgets them. YouTube does not allow passing it on.
	adapter := h.channels.adapterForDestinationAccount(account)
	if adapter == nil || h.channels.tokenSource == nil || account.Platform == capabilities.ProviderX || youtubepolicy.IsYouTube(account.Platform) {
		return relayFailed(relay.FailureFrom(relay.ErrUnsupported)), nil
	}
	ctx, cancel := context.WithTimeout(ctx, relayCallTimeout)
	defer cancel()
	token, err := h.channels.tokenSource.GetValidAccessToken(ctx, account.ID)
	if err != nil {
		return relayFailed(relaySignInFailure(err)), nil
	}
	result, err := relay.Run(ctx, input.Call, adapter, relay.Channel{
		AccessToken: token, WorkspaceID: account.WorkspaceID, ExternalID: account.AccountID,
		GrantedScopes: account.GrantedScopes, CapabilityState: accountCapabilityState(account),
	}, input.Body)
	if errors.Is(err, relay.ErrInput) {
		return nil, huma.Error400BadRequest("PostMovo's cloud can't read the call. Update your server.")
	}
	if err != nil {
		log.Printf("relay call=%s account=%s provider=%s failed: %v", input.Call, account.ID, account.Platform, err)
		return relayFailed(relay.FailureFrom(err, token)), nil
	}
	encoded, err := json.Marshal(result)
	if err != nil {
		return nil, huma.Error500InternalServerError("failed to answer the call")
	}
	return &RelayCallOutput{Body: relay.CallAnswer{Result: encoded}}, nil
}

func relayFailed(failure relay.CallFailure) *RelayCallOutput {
	return &RelayCallOutput{Body: relay.CallAnswer{Failure: &failure}}
}

// relaySignInFailure tells a network that is briefly out of reach from a
// sign-in that no longer works.
func relaySignInFailure(err error) relay.CallFailure {
	if platform.IsNetworkError(err) || platform.IsCanceledRequest(err) {
		return relay.FailureFrom(&platform.HTTPError{StatusCode: http.StatusServiceUnavailable})
	}
	var provider *platform.HTTPError
	if errors.As(err, &provider) && (provider.StatusCode == http.StatusTooManyRequests || provider.StatusCode >= http.StatusInternalServerError) {
		return relay.FailureFrom(provider)
	}
	return relay.Reconnect()
}

// release ends a connection a self-hosted server made with a connect link. A
// channel the person also uses here stays: one they had connected before, or
// one with posts waiting in its schedule.
func (h *RelayHandler) release(ctx context.Context, input *RelayChannelInput) (*struct{}, error) {
	account, err := h.channel(ctx, input.AccountID, workspaceaccess.LevelEdit)
	if err != nil {
		return nil, err
	}
	keep, err := h.usedHere(ctx, account)
	if err != nil {
		return nil, huma.Error500InternalServerError("failed to check the channel")
	}
	if keep {
		return nil, nil
	}
	_, err = h.oauth.disconnectAccount(ctx, &DisconnectAccountInput{AccountID: account.ID})
	var status huma.StatusError
	if errors.As(err, &status) && status.GetStatus() == http.StatusConflict {
		// The sign-in belongs to this channel alone, so it ends too.
		return h.oauth.revokeAccountGrant(ctx, &RevokeAccountGrantInput{AccountID: account.ID})
	}
	return nil, err
}

func (h *RelayHandler) usedHere(ctx context.Context, account models.SocialAccount) (bool, error) {
	byLink, err := h.channels.db.NewSelect().Model((*models.ConnectLink)(nil)).
		Where("workspace_id = ? AND created_by_id = ?", account.WorkspaceID, middleware.GetUserID(ctx)).
		Where("? = ANY(string_to_array(account_ids, ' '))", account.ID).
		Where("created_at <= ?", account.CreatedAt).Exists(ctx)
	if err != nil || !byLink {
		return true, err
	}
	return h.channels.db.NewSelect().Model((*models.Rendition)(nil)).
		Where("social_account_id = ? AND status = ?", account.ID, models.RenditionStatusScheduled).Exists(ctx)
}
