package handlers

// PostMovo fork: hosted connect links. An API customer creates a link for
// their end user, or somebody in the app for a client or colleague, who connects a social account to the customer's workspace
// on PostMovo's page without a PostMovo login, then returns to the
// customer's site, if the link names one. The link stands in for the customer's user during the
// OAuth flow; a cookie set when the end user starts binds the provider
// callback to the browser that started it.

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"log"
	"net/http"
	"net/netip"
	"net/url"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"
	"github.com/uptrace/bun"

	"github.com/openpost/backend/internal/api/middleware"
	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/platform"
	"github.com/openpost/backend/internal/services/providerreadiness"
	"github.com/openpost/backend/internal/services/workspaceaccess"
	"github.com/openpost/backend/internal/services/workspacewebhooks"
)

const (
	tagConnectLinks = "Connect links"
	// connectLinkTTL is how long an end user has to finish, unless the link says otherwise.
	connectLinkTTL    = 30 * time.Minute
	connectLinkCookie = "postmovo_connect"
	connectLinksShown = 50

	connectLinkOpen      = "open"
	connectLinkSelecting = "selecting"
	connectLinkConnected = "connected"
	connectLinkFailed    = "failed"
	connectLinkExpired   = "expired"
)

// connectLinkPlatforms are the networks an end user can connect from a hosted
// link: every one that signs in through an OAuth redirect.
var connectLinkPlatforms = []string{
	"dribbble", "facebook", "googlebusiness", "instagram", "kick", "linkedin", "pinterest", "slack", "threads", "tiktok", "tumblr", "twitch", "x", "youtube",
}

// ConnectLinksHandler serves the customer API and the public hosted page.
type ConnectLinksHandler struct {
	db    *bun.DB
	auth  middleware.Authenticator
	oauth *OAuthHandler
	now   func() time.Time
}

func NewConnectLinksHandler(db *bun.DB, auth middleware.Authenticator, oauth *OAuthHandler) *ConnectLinksHandler {
	return &ConnectLinksHandler{db: db, auth: auth, oauth: oauth, now: func() time.Time { return time.Now().UTC() }}
}

// ConnectLink is a link as its creator sees it.
type ConnectLink struct {
	ID          string     `json:"id"`
	WorkspaceID string     `json:"workspace_id"`
	URL         string     `json:"url,omitempty" doc:"The page to send the end user to; returned when the link is created, and in the list while it still works"`
	ReturnURL   string     `json:"return_url" doc:"Empty when the link has no site to go back to"`
	Platforms   []string   `json:"platforms" doc:"Networks the end user can choose from"`
	Status      string     `json:"status" enum:"open,selecting,connected,failed,expired" doc:"failed means the last attempt failed; the end user can try again until the link expires"`
	Platform    string     `json:"platform,omitempty" doc:"The network the end user chose"`
	AccountIDs  []string   `json:"account_ids" doc:"Accounts connected through the link"`
	Error       string     `json:"error,omitempty" doc:"Why the last attempt failed"`
	ExpiresAt   time.Time  `json:"expires_at"`
	CompletedAt *time.Time `json:"completed_at,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
}

type CreateConnectLinkInput struct {
	Body struct {
		WorkspaceID   string   `json:"workspace_id" minLength:"1"`
		ReturnURL     string   `json:"return_url,omitempty" maxLength:"2048" doc:"Where the end user goes when they finish or cancel: an https URL (http only on a private network). PostMovo adds connect_link_id, status (connected or cancelled) and account_ids. Without it the page ends by saying that it can be closed."`
		Platforms     []string `json:"platforms,omitempty" doc:"Limit the networks offered; omit to offer every network available"`
		ExpiresInDays int      `json:"expires_in_days,omitempty" minimum:"1" maximum:"30" doc:"How long the link works; omit for 30 minutes"`
	}
}

type ConnectLinkOutput struct {
	Body ConnectLink
}

type GetConnectLinkInput struct {
	ID          string `path:"id"`
	WorkspaceID string `query:"workspace_id" required:"true" doc:"Workspace ID"`
}

type ListConnectLinksInput struct {
	WorkspaceID string `query:"workspace_id" required:"true" doc:"Workspace ID"`
}

type ConnectLinksOutput struct {
	Body struct {
		Items     []ConnectLink `json:"items" doc:"The newest 50 links"`
		Platforms []string      `json:"platforms" doc:"Networks a new link can offer now"`
	}
}

// ConnectPage is what the hosted page shows. It never carries tokens.
type ConnectPage struct {
	WorkspaceName string                            `json:"workspace_name"`
	Status        string                            `json:"status" enum:"open,selecting,connected,failed,expired"`
	Platforms     []string                          `json:"platforms" doc:"Networks the end user can choose from now"`
	Platform      string                            `json:"platform,omitempty"`
	Options       []platform.AccountSelectionOption `json:"options,omitempty" doc:"Pages, channels or profiles to choose from when status is selecting"`
	Accounts      []ConnectPageAccount              `json:"accounts,omitempty"`
	Error         string                            `json:"error,omitempty"`
	ReturnURL     string                            `json:"return_url" doc:"Where Done or Cancel goes, with the result added; empty when the link has no site"`
	ReturnHost    string                            `json:"return_host" doc:"The customer's site, to name it on the page"`
	ExpiresAt     time.Time                         `json:"expires_at"`
}

type ConnectPageAccount struct {
	ID        string `json:"id"`
	Platform  string `json:"platform"`
	Username  string `json:"username"`
	AvatarURL string `json:"avatar_url,omitempty"`
}

type ConnectPageInput struct {
	Token         string `path:"token"`
	ConnectCookie string `cookie:"postmovo_connect" required:"false"`
}

type ConnectPageOutput struct {
	Body ConnectPage
}

type StartConnectInput struct {
	Token string `path:"token"`
	Body  struct {
		Platform string `json:"platform" minLength:"1"`
	}
}

type StartConnectOutput struct {
	SetCookie http.Cookie `header:"Set-Cookie"`
	Body      struct {
		URL string `json:"url" doc:"The network's sign-in page"`
	}
}

type SelectConnectInput struct {
	Token         string `path:"token"`
	ConnectCookie string `cookie:"postmovo_connect" required:"false"`
	Body          struct {
		SelectionIDs []string `json:"selection_ids" minItems:"1"`
	}
}

func (h *ConnectLinksHandler) RegisterRoutes(api huma.API) {
	authenticated := huma.Middlewares{middleware.AuthMiddleware(api, h.auth)}
	huma.Register(api, huma.Operation{
		OperationID: "create-connect-link", Method: http.MethodPost, Path: "/connect-links", Tags: []string{tagConnectLinks},
		Summary:     "Create a connect link",
		Description: "Creates a page where your end user connects a social account to this workspace without a PostMovo login. The link works once, for 30 minutes unless expires_in_days says longer, and connects one account (or several pages from one sign-in). Send the end user to url; they come back to return_url.",
		Middlewares: authenticated, Errors: []int{400, 403},
	}, h.create)
	huma.Register(api, huma.Operation{
		OperationID: "get-connect-link", Method: http.MethodGet, Path: "/connect-links/{id}", Tags: []string{tagConnectLinks},
		Summary: "Get a connect link", Description: "Shows whether the end user has connected, and which accounts.",
		Middlewares: authenticated, Errors: []int{403, 404},
	}, h.get)
	huma.Register(api, huma.Operation{
		OperationID: "list-connect-links", Method: http.MethodGet, Path: "/connect-links", Tags: []string{tagConnectLinks},
		Summary: "List connect links", Description: "The workspace's newest links with their state, and the networks a new link can offer.",
		Middlewares: authenticated, Errors: []int{403},
	}, h.list)
	huma.Register(api, huma.Operation{
		OperationID: "revoke-connect-link", Method: http.MethodDelete, Path: "/connect-links/{id}", Tags: []string{tagConnectLinks},
		Summary: "Revoke a connect link", Description: "Ends a link that has not been used. It then reads as expired. Accounts connected through a used link are disconnected on their own.",
		Middlewares: authenticated, DefaultStatus: http.StatusNoContent, Errors: []int{403, 404, 409},
	}, h.revoke)
	huma.Register(api, huma.Operation{
		OperationID: "get-connect-page", Method: http.MethodGet, Path: "/connect/{token}", Tags: []string{tagConnectLinks},
		Summary: "Read a hosted connect page", Hidden: true, Errors: []int{404},
	}, h.page)
	huma.Register(api, huma.Operation{
		OperationID: "start-connect-page", Method: http.MethodPost, Path: "/connect/{token}/start", Tags: []string{tagConnectLinks},
		Summary: "Start connecting from a hosted page", Hidden: true, Errors: []int{400, 403, 404, 409},
	}, h.start)
	huma.Register(api, huma.Operation{
		OperationID: "select-connect-page", Method: http.MethodPost, Path: "/connect/{token}/selection", Tags: []string{tagConnectLinks},
		Summary: "Choose pages on a hosted connect page", Hidden: true, Errors: []int{400, 403, 404, 409},
	}, h.selectAccounts)
}

func hashSecret(value string) string {
	sum := sha256.Sum256([]byte(value))
	return hex.EncodeToString(sum[:])
}

func randomSecret() (string, error) {
	value := make([]byte, 32)
	if _, err := rand.Read(value); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(value), nil
}

// checkReturnURL accepts an empty address: such a link ends on its own page.
func checkReturnURL(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", nil
	}
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Host == "" || parsed.User != nil {
		return "", huma.Error400BadRequest("return_url must be an absolute URL")
	}
	if parsed.Scheme != "https" && (parsed.Scheme != "http" || !privateHost(parsed.Hostname())) {
		return "", huma.Error400BadRequest("return_url must use https (http is allowed only on a private network)")
	}
	parsed.Fragment = ""
	return parsed.String(), nil
}

// Address ranges and name endings that only a private network uses.
var (
	carrierGradeNAT  = netip.MustParsePrefix("100.64.0.0/10")
	privateHostNames = []string{".localhost", ".local", ".lan", ".home", ".internal", ".home.arpa"}
)

// privateHost reports whether a host is on the person's own network, where a
// self-hosted PostMovo often answers without a certificate.
func privateHost(host string) bool {
	if address, err := netip.ParseAddr(host); err == nil {
		address = address.Unmap()
		return address.IsLoopback() || address.IsPrivate() || address.IsLinkLocalUnicast() || carrierGradeNAT.Contains(address)
	}
	host = strings.ToLower(strings.TrimSuffix(host, "."))
	return !strings.Contains(host, ".") ||
		slices.ContainsFunc(privateHostNames, func(ending string) bool { return strings.HasSuffix(host, ending) })
}

func checkConnectPlatforms(requested []string) ([]string, error) {
	if len(requested) == 0 {
		return slices.Clone(connectLinkPlatforms), nil
	}
	out := []string{}
	for _, name := range requested {
		name = strings.ToLower(strings.TrimSpace(name))
		if !slices.Contains(connectLinkPlatforms, name) {
			return nil, huma.Error400BadRequest("connect links can't offer " + name + "; use " + strings.Join(connectLinkPlatforms, ", "))
		}
		if !slices.Contains(out, name) {
			out = append(out, name)
		}
	}
	return out, nil
}

func (h *ConnectLinksHandler) create(ctx context.Context, input *CreateConnectLinkInput) (*ConnectLinkOutput, error) {
	userID := middleware.GetUserID(ctx)
	if err := h.oauth.ensureCanStartAccountConnection(ctx, input.Body.WorkspaceID, userID); err != nil {
		return nil, err
	}
	returnURL, err := checkReturnURL(input.Body.ReturnURL)
	if err != nil {
		return nil, err
	}
	platforms, err := checkConnectPlatforms(input.Body.Platforms)
	if err != nil {
		return nil, err
	}
	token, err := randomSecret()
	if err != nil {
		return nil, huma.Error500InternalServerError("failed to create connect link")
	}
	encrypted, err := h.oauth.crypto.Encrypt(token)
	if err != nil {
		return nil, huma.Error500InternalServerError("failed to create connect link")
	}
	now := h.now()
	lifetime := connectLinkTTL
	if days := input.Body.ExpiresInDays; days > 0 {
		lifetime = time.Duration(days) * 24 * time.Hour
	}
	link := models.ConnectLink{
		ID: uuid.NewString(), WorkspaceID: input.Body.WorkspaceID, CreatedByID: userID, TokenHash: hashSecret(token),
		TokenEncrypted: encrypted, ReturnURL: returnURL, Platforms: strings.Join(platforms, " "), Status: connectLinkOpen,
		ExpiresAt: now.Add(lifetime), CreatedAt: now, UpdatedAt: now,
	}
	if _, err := h.db.NewInsert().Model(&link).Exec(ctx); err != nil {
		return nil, huma.Error500InternalServerError("failed to create connect link")
	}
	out := connectLinkResponse(link, now)
	out.URL = h.oauth.connectPageURL(token)
	return &ConnectLinkOutput{Body: out}, nil
}

func (h *ConnectLinksHandler) get(ctx context.Context, input *GetConnectLinkInput) (*ConnectLinkOutput, error) {
	link, err := h.workspaceLink(ctx, input)
	if err != nil {
		return nil, err
	}
	return &ConnectLinkOutput{Body: connectLinkResponse(link, h.now())}, nil
}

func (h *ConnectLinksHandler) workspaceLink(ctx context.Context, input *GetConnectLinkInput) (models.ConnectLink, error) {
	var link models.ConnectLink
	if err := requireWorkspaceLevel(ctx, h.db, input.WorkspaceID, middleware.GetUserID(ctx), workspaceaccess.LevelConnect); err != nil {
		return link, err
	}
	err := h.db.NewSelect().Model(&link).Where("id = ? AND workspace_id = ?", input.ID, input.WorkspaceID).Scan(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return link, huma.Error404NotFound("Connect link not found.")
	}
	if err != nil {
		return link, huma.Error500InternalServerError("failed to load connect link")
	}
	return link, nil
}

// list shows the addresses of links that still work: whoever may read them may
// also make new ones.
func (h *ConnectLinksHandler) list(ctx context.Context, input *ListConnectLinksInput) (*ConnectLinksOutput, error) {
	if err := requireWorkspaceLevel(ctx, h.db, input.WorkspaceID, middleware.GetUserID(ctx), workspaceaccess.LevelConnect); err != nil {
		return nil, err
	}
	var links []models.ConnectLink
	if err := h.db.NewSelect().Model(&links).Where("workspace_id = ?", input.WorkspaceID).
		Order("created_at DESC", "id").Limit(connectLinksShown).Scan(ctx); err != nil {
		return nil, huma.Error500InternalServerError("failed to load connect links")
	}
	now := h.now()
	out := &ConnectLinksOutput{}
	out.Body.Items = make([]ConnectLink, 0, len(links))
	for _, link := range links {
		item := connectLinkResponse(link, now)
		if item.Status != connectLinkExpired && item.Status != connectLinkConnected {
			token, err := h.oauth.crypto.Decrypt(link.TokenEncrypted)
			if err != nil {
				return nil, huma.Error500InternalServerError("failed to load connect links")
			}
			item.URL = h.oauth.connectPageURL(token)
		}
		out.Body.Items = append(out.Body.Items, item)
	}
	out.Body.Platforms = []string{}
	for _, name := range connectLinkPlatforms {
		if h.platformAvailable(ctx, input.WorkspaceID, name) {
			out.Body.Platforms = append(out.Body.Platforms, name)
		}
	}
	return out, nil
}

// revoke lets a link expire now, so everything that asks whether it still works
// answers as for any other expired link.
func (h *ConnectLinksHandler) revoke(ctx context.Context, input *GetConnectLinkInput) (*struct{}, error) {
	link, err := h.workspaceLink(ctx, input)
	if err != nil {
		return nil, err
	}
	now := h.now()
	if _, err := h.db.NewUpdate().Model((*models.ConnectLink)(nil)).
		Set("expires_at = ?", now).Set("updated_at = ?", now).
		Where("id = ? AND status <> ? AND expires_at > ?", link.ID, connectLinkConnected, now).Exec(ctx); err != nil {
		return nil, huma.Error500InternalServerError("failed to revoke connect link")
	}
	link, err = h.workspaceLink(ctx, input)
	if err != nil {
		return nil, err
	}
	if link.Status == connectLinkConnected {
		return nil, huma.Error409Conflict("This link has already been used.")
	}
	return nil, nil
}

func connectLinkStatus(link models.ConnectLink, now time.Time) string {
	if link.Status != connectLinkConnected && !now.Before(link.ExpiresAt) {
		return connectLinkExpired
	}
	return link.Status
}

func connectLinkResponse(link models.ConnectLink, now time.Time) ConnectLink {
	out := ConnectLink{
		ID: link.ID, WorkspaceID: link.WorkspaceID, ReturnURL: link.ReturnURL, Platforms: strings.Fields(link.Platforms),
		Status: connectLinkStatus(link, now), Platform: link.Platform, AccountIDs: strings.Fields(link.AccountIDs),
		Error: link.ErrorReason, ExpiresAt: link.ExpiresAt, CreatedAt: link.CreatedAt,
	}
	if !link.CompletedAt.IsZero() {
		out.CompletedAt = &link.CompletedAt
	}
	return out
}

// loadByToken finds a link from the token in its page URL.
func (h *ConnectLinksHandler) loadByToken(ctx context.Context, token string) (models.ConnectLink, error) {
	var link models.ConnectLink
	err := h.db.NewSelect().Model(&link).Where("token_hash = ?", hashSecret(token)).Scan(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return link, huma.Error404NotFound("This link isn't valid.")
	}
	if err != nil {
		return link, huma.Error500InternalServerError("failed to load connect link")
	}
	return link, nil
}

// openLink loads a link the end user can still act on.
func (h *ConnectLinksHandler) openLink(ctx context.Context, token string) (models.ConnectLink, error) {
	link, err := h.loadByToken(ctx, token)
	if err != nil {
		return link, err
	}
	switch connectLinkStatus(link, h.now()) {
	case connectLinkExpired:
		return link, huma.Error409Conflict("This link has expired. Ask for a new one.")
	case connectLinkConnected:
		return link, huma.Error409Conflict("This link has already been used.")
	}
	return link, nil
}

// startedIn reports whether the browser holding the cookie made the link's
// latest start.
func startedIn(link models.ConnectLink, cookie string) bool {
	return link.BrowserHash != "" && hashSecret(cookie) == link.BrowserHash
}

func (h *ConnectLinksHandler) page(ctx context.Context, input *ConnectPageInput) (*ConnectPageOutput, error) {
	link, err := h.loadByToken(ctx, input.Token)
	if err != nil {
		return nil, err
	}
	var workspace models.Workspace
	if err := h.db.NewSelect().Model(&workspace).Column("name").Where("id = ?", link.WorkspaceID).Scan(ctx); err != nil {
		return nil, huma.Error500InternalServerError("failed to load connect link")
	}
	status := connectLinkStatus(link, h.now())
	if status == connectLinkSelecting && !startedIn(link, input.ConnectCookie) {
		// Only the browser that signed in sees its pages; another one can start over.
		status = connectLinkOpen
	}
	out := ConnectPage{
		WorkspaceName: workspace.Name, Status: status, Platform: link.Platform, Error: link.ErrorReason,
		ReturnURL: connectReturnURL(link), ExpiresAt: link.ExpiresAt, Platforms: []string{},
	}
	if parsed, err := url.Parse(link.ReturnURL); err == nil {
		out.ReturnHost = parsed.Host
	}
	if status == connectLinkExpired || status == connectLinkConnected {
		out.Accounts = h.pageAccounts(ctx, link)
		return &ConnectPageOutput{Body: out}, nil
	}
	linkCtx := connectLinkContext(ctx, link)
	for _, name := range strings.Fields(link.Platforms) {
		if h.platformAvailable(linkCtx, link.WorkspaceID, name) {
			out.Platforms = append(out.Platforms, name)
		}
	}
	if status == connectLinkSelecting {
		pending, err := h.oauth.loadPendingAccountSelection(linkCtx, link.SelectionID, link.CreatedByID)
		if err == nil {
			out.Options, _ = parseAccountSelectionOptions(pending.OptionsJSON)
		} else {
			out.Status, out.Error = connectLinkFailed, "selection_expired"
		}
	}
	return &ConnectPageOutput{Body: out}, nil
}

func (h *ConnectLinksHandler) pageAccounts(ctx context.Context, link models.ConnectLink) []ConnectPageAccount {
	ids := strings.Fields(link.AccountIDs)
	if len(ids) == 0 {
		return nil
	}
	var accounts []models.SocialAccount
	if err := h.db.NewSelect().Model(&accounts).Where("workspace_id = ? AND id IN (?)", link.WorkspaceID, bun.List(ids)).Scan(ctx); err != nil {
		return nil
	}
	out := make([]ConnectPageAccount, 0, len(accounts))
	for _, account := range accounts {
		out = append(out, ConnectPageAccount{ID: account.ID, Platform: account.Platform, Username: account.AccountUsername, AvatarURL: account.AccountAvatarURL})
	}
	return out
}

func (h *ConnectLinksHandler) platformAvailable(ctx context.Context, workspaceID, name string) bool {
	if h.oauth.networkClosed(name, workspaceID) {
		return false
	}
	adapter, err := h.oauth.getProvider(name, "")
	if err != nil {
		return false
	}
	if x, ok := adapter.(*platform.XAdapter); ok && !x.OAuth2Enabled() {
		return false // OAuth 1.0a doesn't carry the link through its state
	}
	return h.oauth.readiness != nil && h.oauth.readiness.DecideConnection(ctx, name, "", providerreadiness.ExecutionIntentProduction).Connectable
}

func (h *ConnectLinksHandler) start(ctx context.Context, input *StartConnectInput) (*StartConnectOutput, error) {
	link, err := h.openLink(ctx, input.Token)
	if err != nil {
		return nil, err
	}
	browser, err := randomSecret()
	if err != nil {
		return nil, huma.Error500InternalServerError("failed to start connecting")
	}
	link.BrowserHash = hashSecret(browser)
	name := strings.ToLower(strings.TrimSpace(input.Body.Platform))
	ctx = connectLinkContext(ctx, link)
	if !slices.Contains(strings.Fields(link.Platforms), name) || !h.platformAvailable(ctx, link.WorkspaceID, name) {
		return nil, huma.Error400BadRequest("This network isn't available here.")
	}
	if err := h.oauth.ensureCanStartAccountConnection(ctx, link.WorkspaceID, link.CreatedByID, name); err != nil {
		return nil, err
	}
	adapter, err := h.oauth.getProvider(name, "")
	if err != nil {
		return nil, huma.Error400BadRequest("This network isn't available here.")
	}
	authInput := &GetAuthURLInput{Platform: name, WorkspaceID: link.WorkspaceID}
	auth, err := h.oauth.generateProviderAuthURL(ctx, authInput, link.CreatedByID, adapter, "", providerreadiness.ExecutionIntentProduction)
	if err != nil {
		return nil, err
	}
	result, err := h.db.NewUpdate().Model((*models.ConnectLink)(nil)).
		Set("platform = ?", name).Set("browser_hash = ?", link.BrowserHash).Set("status = ?", connectLinkOpen).
		Set("selection_id = ''").Set("error_reason = ''").Set("updated_at = ?", h.now()).
		Where("id = ? AND status <> ? AND expires_at > ?", link.ID, connectLinkConnected, h.now()).Exec(ctx)
	if err != nil {
		return nil, huma.Error500InternalServerError("failed to start connecting")
	}
	if rows, err := result.RowsAffected(); err != nil || rows != 1 {
		return nil, huma.Error409Conflict("This link has expired or has already been used.")
	}
	out := &StartConnectOutput{SetCookie: http.Cookie{
		Name: connectLinkCookie, Value: browser, Path: "/", MaxAge: int(connectLinkTTL.Seconds()),
		HttpOnly: true, Secure: strings.HasPrefix(h.oauth.frontendURL, "https://"), SameSite: http.SameSiteLaxMode,
	}}
	out.Body.URL = auth.Body.URL
	return out, nil
}

func (h *ConnectLinksHandler) selectAccounts(ctx context.Context, input *SelectConnectInput) (*ConnectPageOutput, error) {
	link, err := h.openLink(ctx, input.Token)
	if err != nil {
		return nil, err
	}
	if link.Status != connectLinkSelecting {
		return nil, huma.Error409Conflict("There's nothing to choose yet.")
	}
	if !startedIn(link, input.ConnectCookie) {
		return nil, huma.Error403Forbidden("Choose in the browser you signed in with.")
	}
	linkCtx := connectLinkContext(ctx, link)
	selection := &CompleteAccountSelectionInput{ConnectionID: link.SelectionID}
	selection.Body.SelectionIDs = input.Body.SelectionIDs
	completed, err := h.oauth.completeAccountSelection(linkCtx, selection)
	if err != nil {
		return nil, err
	}
	if err := h.oauth.completeConnectLink(ctx, link, completed.Body.AccountIDs); err != nil {
		return nil, huma.Error500InternalServerError("failed to finish connecting")
	}
	return h.page(ctx, &ConnectPageInput{Token: input.Token, ConnectCookie: input.ConnectCookie})
}

// connectReturnURL is the customer's return URL with the result added; empty
// for a link without one.
func connectReturnURL(link models.ConnectLink) string {
	if link.ReturnURL == "" {
		return ""
	}
	parsed, err := url.Parse(link.ReturnURL)
	if err != nil {
		return link.ReturnURL
	}
	query := parsed.Query()
	query.Set("connect_link_id", link.ID)
	if link.Status == connectLinkConnected {
		query.Set("status", "connected")
		query.Set("account_ids", strings.Join(strings.Fields(link.AccountIDs), ","))
	} else {
		query.Set("status", "cancelled")
	}
	parsed.RawQuery = query.Encode()
	return parsed.String()
}

// connectLinkContext acts as the link's creator, scoped to its workspace, the
// way the creator's own API key would.
func connectLinkContext(ctx context.Context, link models.ConnectLink) context.Context {
	ctx = context.WithValue(ctx, middleware.UserIDKey, link.CreatedByID)
	ctx = context.WithValue(ctx, middleware.WorkspaceIDKey, link.WorkspaceID)
	return context.WithValue(ctx, connectLinkKey{}, &connectLinkRun{id: link.ID, attempt: link.BrowserHash})
}

type connectLinkKey struct{}

// connectLinkRun carries a link through an OAuth start or callback and
// collects the accounts the callback saves.
type connectLinkRun struct {
	id string
	// attempt is the browser hash of the start this run belongs to: each start
	// makes a new one, so it also tells an older sign-in from the current one.
	attempt  string
	mu       sync.Mutex
	accounts []string
}

func connectAttemptFromContext(ctx context.Context) (linkID, attempt string) {
	if run, ok := ctx.Value(connectLinkKey{}).(*connectLinkRun); ok {
		return run.id, run.attempt
	}
	return "", ""
}

// recordConnectedAccount notes an account a connect link's callback saved.
func recordConnectedAccount(ctx context.Context, accountID string) {
	if run, ok := ctx.Value(connectLinkKey{}).(*connectLinkRun); ok {
		run.mu.Lock()
		run.accounts = append(run.accounts, accountID)
		run.mu.Unlock()
	}
}

func (h *OAuthHandler) connectPageURL(token string) string {
	return h.frontendURL + "/connect/" + url.PathEscape(token)
}

// connectLinkForCallback returns the link an OAuth callback belongs to and the
// start it came from, if its state came from a hosted link.
func (h *OAuthHandler) connectLinkForCallback(ctx context.Context, input *OAuthCallbackInput) (*models.ConnectLink, string) {
	if input.State == "" || h.oauthStates == nil {
		return nil, ""
	}
	payload, err := h.oauthStates.Peek(ctx, input.State)
	if err != nil || payload.ConnectLinkID == "" {
		return nil, ""
	}
	var link models.ConnectLink
	if err := h.db.NewSelect().Model(&link).Where("id = ?", payload.ConnectLinkID).Scan(ctx); err != nil {
		return nil, ""
	}
	return &link, payload.ConnectAttempt
}

// finishConnectLinkCallback runs the ordinary callback as the link's creator
// and sends the end user back to the hosted page instead of the app.
func (h *OAuthHandler) finishConnectLinkCallback(
	ctx context.Context, link *models.ConnectLink, attempt string, input *OAuthCallbackInput,
	callback func(context.Context, *OAuthCallbackInput) (*huma.StreamResponse, error),
) (*huma.StreamResponse, error) {
	token, tokenErr := h.crypto.Decrypt(link.TokenEncrypted)
	if tokenErr != nil {
		return nil, huma.Error500InternalServerError("failed to finish connecting")
	}
	page := redirectResponse(h.connectPageURL(token))
	if attempt != link.BrowserHash {
		return page, nil // a newer start replaced this one
	}
	if !startedIn(*link, input.ConnectCookie) {
		_ = h.failConnectLink(ctx, *link, "browser_mismatch")
		return page, nil
	}
	if link.Status == connectLinkConnected || !time.Now().UTC().Before(link.ExpiresAt) {
		return page, nil
	}
	ctx = connectLinkContext(ctx, *link)
	resp, err := callback(ctx, input)
	location := ""
	if err == nil && resp != nil {
		capture := &locationCapture{}
		resp.Body(capture)
		location = capture.location
	}
	run, _ := ctx.Value(connectLinkKey{}).(*connectLinkRun)
	switch {
	case len(run.accounts) > 0:
		err = h.completeConnectLink(ctx, *link, run.accounts)
	case strings.Contains(location, "status=selection_required"):
		err = h.selectingConnectLink(ctx, *link, connectLocationParam(location, "connection_id"))
	default:
		reason := connectLocationParam(location, "oauth_reason")
		if reason == "" {
			reason = textOr(connectLocationParam(location, "oauth_status"), "authorization_failed")
		}
		err = h.failConnectLink(ctx, *link, reason)
	}
	if err != nil {
		log.Printf("[Connect link] failed to record callback outcome: %v", err)
	}
	return page, nil
}

func textOr(value, fallback string) string {
	if value == "" {
		return fallback
	}
	return value
}

func connectLocationParam(location, key string) string {
	parsed, err := url.Parse(location)
	if err != nil {
		return ""
	}
	return parsed.Query().Get(key)
}

// locationCapture records the redirect an upstream callback response writes.
// Upstream callback responses only set a Location header and a status.
type locationCapture struct {
	capturedContext
	location string
}

// capturedContext names the embedded huma.Context so its Context method is
// promoted.
type capturedContext = huma.Context

func (c *locationCapture) SetHeader(name, value string) {
	if strings.EqualFold(name, "Location") {
		c.location = value
	}
}

func (c *locationCapture) SetStatus(int) {}

// updateConnectLink records how a sign-in went. It leaves the link alone when
// that sign-in is no longer the one it waits for: a newer start replaced it,
// or the link is choosing, connected or expired by now.
func (h *OAuthHandler) updateConnectLink(ctx context.Context, link models.ConnectLink, status, selectionID, reason string) error {
	now := time.Now().UTC()
	_, err := h.db.NewUpdate().Model((*models.ConnectLink)(nil)).
		Set("status = ?", status).Set("selection_id = ?", selectionID).Set("error_reason = ?", reason).
		Set("updated_at = ?", now).
		Where("id = ? AND browser_hash = ?", link.ID, link.BrowserHash).
		Where("status IN (?, ?) AND expires_at > ?", connectLinkOpen, connectLinkFailed, now).Exec(ctx)
	return err
}

func (h *OAuthHandler) failConnectLink(ctx context.Context, link models.ConnectLink, reason string) error {
	return h.updateConnectLink(ctx, link, connectLinkFailed, "", reason)
}

func (h *OAuthHandler) selectingConnectLink(ctx context.Context, link models.ConnectLink, selectionID string) error {
	if selectionID == "" {
		return h.failConnectLink(ctx, link, "account_selection_failed")
	}
	return h.updateConnectLink(ctx, link, connectLinkSelecting, selectionID, "")
}

// completeConnectLink marks a link used and tells the workspace's webhooks.
// The accounts are saved by now, so it asks only that nothing completed the
// link before: a start or an expiry in the meantime must not hide them.
func (h *OAuthHandler) completeConnectLink(ctx context.Context, link models.ConnectLink, accountIDs []string) error {
	now := time.Now().UTC()
	return h.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		result, err := tx.NewUpdate().Model((*models.ConnectLink)(nil)).
			Set("status = ?", connectLinkConnected).Set("account_ids = ?", strings.Join(accountIDs, " ")).
			Set("selection_id = ''").Set("error_reason = ''").Set("completed_at = ?", now).Set("updated_at = ?", now).
			Where("id = ? AND status <> ?", link.ID, connectLinkConnected).Exec(ctx)
		if err != nil {
			return err
		}
		if rows, _ := result.RowsAffected(); rows == 0 {
			return nil
		}
		return workspacewebhooks.EnqueueConnection(ctx, tx, link.WorkspaceID, link.ID, accountIDs, now)
	})
}
