package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humaecho"
	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/bun"

	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/platform"
	"github.com/openpost/backend/internal/services/crypto"
	"github.com/openpost/backend/internal/services/providerreadiness"
	"github.com/openpost/backend/internal/testdb"
)

type connectLinkTest struct {
	t  *testing.T
	e  *echo.Echo
	db *bun.DB
}

func newConnectLinkTest(t *testing.T, providerName string, adapter platform.Adapter) *connectLinkTest {
	t.Helper()
	db := newOAuthWorkspaceDB(t)
	e := echo.New()
	api := humaecho.NewV4WithGroup(e, e.Group("/api/v1"), huma.DefaultConfig("Test", "1.0.0"))
	handler := NewOAuthHandler(db, crypto.NewTokenEncryptor("0123456789abcdef0123456789abcdef"),
		map[string]platform.Adapter{providerName: adapter}, testAuthenticator{}, false, "https://app.openpost.test")
	handler.SetProviderReadiness(oauthConnectionReadiness(t,
		&oauthReadinessLedger{control: providerreadiness.RuntimeControlStateEnabled, approved: true},
		platform.AppConfig{Provider: providerName, ClientID: providerName + "-app"},
	))
	handler.Callback(api)
	NewConnectLinksHandler(db, testAuthenticator{}, handler).RegisterRoutes(api)
	return &connectLinkTest{t: t, e: e, db: db}
}

func newOAuthWorkspaceDB(t *testing.T) *bun.DB {
	t.Helper()
	db := testdb.New(t)
	seedOAuthTestWorkspace(t, db)
	seedHandlerUsers(t, db, "user-1")
	_, err := db.NewInsert().Model(&models.WorkspaceMember{WorkspaceID: "ws-1", UserID: "user-1", Role: models.WorkspaceRoleAdmin}).Exec(t.Context())
	require.NoError(t, err)
	return db
}

// request sends a request, signed in as user-1 when authenticated, with the
// connect cookie when cookie is set.
func (c *connectLinkTest) request(method, path string, body any, authenticated bool, cookie string) *httptest.ResponseRecorder {
	c.t.Helper()
	var payload *bytes.Buffer
	if body != nil {
		payload = bytes.NewBuffer(nil)
		require.NoError(c.t, json.NewEncoder(payload).Encode(body))
	}
	var req *http.Request
	if payload != nil {
		req = httptest.NewRequestWithContext(c.t.Context(), method, path, payload)
		req.Header.Set("Content-Type", "application/json")
	} else {
		req = httptest.NewRequestWithContext(c.t.Context(), method, path, nil)
	}
	if authenticated {
		req.Header.Set("Authorization", "Bearer web-token")
	}
	if cookie != "" {
		req.AddCookie(&http.Cookie{Name: connectLinkCookie, Value: cookie})
	}
	rec := httptest.NewRecorder()
	c.e.ServeHTTP(rec, req)
	return rec
}

func (c *connectLinkTest) createLink(platforms ...string) (ConnectLink, string) {
	c.t.Helper()
	rec := c.request(http.MethodPost, "/api/v1/connect-links", map[string]any{
		"workspace_id": "ws-1", "return_url": "https://customer.example/done?ref=7", "platforms": platforms,
	}, true, "")
	require.Equal(c.t, http.StatusOK, rec.Code, rec.Body.String())
	var link ConnectLink
	require.NoError(c.t, json.Unmarshal(rec.Body.Bytes(), &link))
	token, ok := strings.CutPrefix(link.URL, "https://app.openpost.test/connect/")
	require.True(c.t, ok, link.URL)
	return link, token
}

func (c *connectLinkTest) page(token string) ConnectPage {
	c.t.Helper()
	return c.pageIn(token, "")
}

// pageIn reads the page in the browser that holds the cookie.
func (c *connectLinkTest) pageIn(token, cookie string) ConnectPage {
	c.t.Helper()
	rec := c.request(http.MethodGet, "/api/v1/connect/"+token, nil, false, cookie)
	require.Equal(c.t, http.StatusOK, rec.Code, rec.Body.String())
	var page ConnectPage
	require.NoError(c.t, json.Unmarshal(rec.Body.Bytes(), &page))
	return page
}

// start begins connecting and returns the OAuth state and the browser cookie.
func (c *connectLinkTest) start(token, platformName string) (string, string) {
	c.t.Helper()
	rec := c.request(http.MethodPost, "/api/v1/connect/"+token+"/start", map[string]any{"platform": platformName}, false, "")
	require.Equal(c.t, http.StatusOK, rec.Code, rec.Body.String())
	var body struct{ URL string }
	require.NoError(c.t, json.Unmarshal(rec.Body.Bytes(), &body))
	parsed, err := url.Parse(body.URL)
	require.NoError(c.t, err)
	var cookie string
	for _, set := range rec.Result().Cookies() {
		if set.Name == connectLinkCookie {
			cookie = set.Value
			require.True(c.t, set.HttpOnly)
		}
	}
	require.NotEmpty(c.t, cookie)
	return parsed.Query().Get("state"), cookie
}

func (c *connectLinkTest) callback(platformName, state, cookie string) string {
	c.t.Helper()
	rec := c.request(http.MethodGet, "/api/v1/accounts/"+platformName+"/callback?code=provider-code&state="+url.QueryEscape(state), nil, false, cookie)
	require.Equal(c.t, http.StatusTemporaryRedirect, rec.Code, rec.Body.String())
	return rec.Header().Get("Location")
}

func TestConnectLinkConnectsWithoutPostMovoLogin(t *testing.T) {
	t.Parallel()
	c := newConnectLinkTest(t, "threads", &directOAuthTestAdapter{})
	ctx := t.Context()
	_, err := c.db.NewInsert().Model(&models.WorkspaceWebhook{
		ID: "hook-1", WorkspaceID: "ws-1", URL: "https://customer.example/hooks", SecretEncrypted: []byte("x"),
		EventTypes: "connection.completed", Enabled: true, CreatedByID: "user-1", CreatedAt: time.Now().UTC(),
	}).Exec(ctx)
	require.NoError(t, err)

	for _, bad := range []map[string]any{
		{"workspace_id": "ws-1", "return_url": "http://customer.example/done"},
		{"workspace_id": "ws-1", "return_url": "https://customer.example/done", "platforms": []string{"discord"}},
	} {
		require.Equal(t, http.StatusBadRequest, c.request(http.MethodPost, "/api/v1/connect-links", bad, true, "").Code)
	}
	require.Equal(t, http.StatusUnauthorized, c.request(http.MethodPost, "/api/v1/connect-links",
		map[string]any{"workspace_id": "ws-1", "return_url": "https://customer.example/done"}, false, "").Code)

	// A self-hosted PostMovo often runs on a home network without a certificate.
	for returnURL, allowed := range map[string]bool{
		"http://localhost:8080/done": true, "http://nas/done": true, "http://nas.local:8080/done": true, "http://192.168.1.20:8080/done": true,
		"http://100.101.102.103/done": true, "http://[fd00::1]:8080/done": true, "http://8.8.8.8/done": false, "http://nas.local.example/done": false,
	} {
		_, err := checkReturnURL(returnURL)
		require.Equal(t, allowed, err == nil, returnURL)
	}

	link, token := c.createLink("threads")
	require.Equal(t, "open", link.Status)
	page := c.page(token)
	require.Equal(t, "OAuth", page.WorkspaceName)
	require.Equal(t, []string{"threads"}, page.Platforms)
	require.Equal(t, "customer.example", page.ReturnHost)
	require.Equal(t, http.StatusNotFound, c.request(http.MethodGet, "/api/v1/connect/not-a-token", nil, false, "").Code)

	state, _ := c.start(token, "threads")
	pageURL := "https://app.openpost.test/connect/" + token

	// Another browser can't finish what this one started.
	require.Equal(t, pageURL, c.callback("threads", state, "someone-else"))
	require.Equal(t, "failed", c.page(token).Status)
	require.Equal(t, "browser_mismatch", c.page(token).Error)
	count, err := c.db.NewSelect().Model((*models.SocialAccount)(nil)).Where("workspace_id = 'ws-1'").Count(ctx)
	require.NoError(t, err)
	require.Zero(t, count)

	state, cookie := c.start(token, "threads")
	require.Equal(t, pageURL, c.callback("threads", state, cookie))
	page = c.page(token)
	require.Equal(t, "connected", page.Status, page.Error)
	require.Len(t, page.Accounts, 1)
	require.Equal(t, "openpost", page.Accounts[0].Username)
	returned, err := url.Parse(page.ReturnURL)
	require.NoError(t, err)
	require.Equal(t, "7", returned.Query().Get("ref"))
	require.Equal(t, "connected", returned.Query().Get("status"))
	require.Equal(t, page.Accounts[0].ID, returned.Query().Get("account_ids"))
	require.Equal(t, link.ID, returned.Query().Get("connect_link_id"))

	// The link is single use; the customer sees the result.
	require.Equal(t, http.StatusConflict, c.request(http.MethodPost, "/api/v1/connect/"+token+"/start", map[string]any{"platform": "threads"}, false, "").Code)
	rec := c.request(http.MethodGet, "/api/v1/connect-links/"+link.ID+"?workspace_id=ws-1", nil, true, "")
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	var stored ConnectLink
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &stored))
	require.Equal(t, "connected", stored.Status)
	require.Equal(t, []string{page.Accounts[0].ID}, stored.AccountIDs)
	require.Empty(t, stored.URL)

	var delivery models.WorkspaceWebhookDelivery
	require.NoError(t, c.db.NewSelect().Model(&delivery).Where("webhook_id = 'hook-1'").Scan(ctx))
	require.Equal(t, "connection.completed", delivery.EventType)
	require.Contains(t, delivery.PayloadJSON, page.Accounts[0].ID)
}

func TestConnectLinkChoosesPagesOnTheHostedPage(t *testing.T) {
	t.Parallel()
	c := newConnectLinkTest(t, "facebook", &selectionTestAdapter{})
	_, token := c.createLink()
	require.Equal(t, []string{"facebook"}, c.page(token).Platforms, "only configured networks are offered")

	state, cookie := c.start(token, "facebook")
	require.Equal(t, "https://app.openpost.test/connect/"+token, c.callback("facebook", state, cookie))
	page := c.pageIn(token, cookie)
	require.Equal(t, "selecting", page.Status, page.Error)
	require.Len(t, page.Options, 2)

	// Another browser neither sees the pages nor chooses among them; it may start over.
	choice := map[string]any{"selection_ids": []string{"page-2"}}
	for _, other := range []string{"", "someone-else"} {
		page = c.pageIn(token, other)
		require.Equal(t, "open", page.Status)
		require.Empty(t, page.Options)
		require.Equal(t, http.StatusForbidden, c.request(http.MethodPost, "/api/v1/connect/"+token+"/selection", choice, false, other).Code)
	}

	rec := c.request(http.MethodPost, "/api/v1/connect/"+token+"/selection", choice, false, cookie)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &page))
	require.Equal(t, "connected", page.Status)
	require.Len(t, page.Accounts, 1)
	require.Equal(t, "studio", page.Accounts[0].Username)
}

func TestConnectLinkConnectsSeveralSlackChannels(t *testing.T) {
	t.Parallel()
	c := newConnectLinkTest(t, "slack", slackTestProvider{platform.NewSlackAdapter("1.2", "app-secret", "https://app.openpost.test/api/v1/accounts/slack/callback")})
	_, token := c.createLink("slack")
	state, cookie := c.start(token, "slack")
	c.callback("slack", state, cookie)
	require.Len(t, c.pageIn(token, cookie).Options, 2)

	rec := c.request(http.MethodPost, "/api/v1/connect/"+token+"/selection", map[string]any{"selection_ids": []string{"C1234567", "C7654321"}}, false, cookie)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	page := c.pageIn(token, cookie)
	require.Equal(t, "connected", page.Status, page.Error)
	require.Len(t, page.Accounts, 2)
}

func TestConnectLinkExpires(t *testing.T) {
	t.Parallel()
	c := newConnectLinkTest(t, "threads", &directOAuthTestAdapter{})
	link, token := c.createLink("threads")
	_, err := c.db.NewUpdate().Model((*models.ConnectLink)(nil)).Set("expires_at = ?", time.Now().UTC().Add(-time.Minute)).
		Where("id = ?", link.ID).Exec(t.Context())
	require.NoError(t, err)
	require.Equal(t, "expired", c.page(token).Status)
	require.Equal(t, http.StatusConflict, c.request(http.MethodPost, "/api/v1/connect/"+token+"/start", map[string]any{"platform": "threads"}, false, "").Code)
}

// interruptedAdapter runs something else in the middle of a sign-in.
type interruptedAdapter struct {
	*selectionTestAdapter
	onStart, onExchange func()
}

func (a *interruptedAdapter) GenerateAuthURL(state string) (string, map[string]string) {
	if a.onStart != nil {
		a.onStart()
	}
	return a.selectionTestAdapter.GenerateAuthURL(state)
}

func (a *interruptedAdapter) ExchangeCode(ctx context.Context, code string, extra map[string]string) (*platform.TokenResult, error) {
	if run := a.onExchange; run != nil {
		a.onExchange = nil
		run()
	}
	return a.selectionTestAdapter.ExchangeCode(ctx, code, extra)
}

func TestConnectLinkKeepsItsEndWhenAStartArrivesLate(t *testing.T) {
	t.Parallel()
	for status, end := range map[string]string{
		"connected": "status = 'connected', account_ids = 'account-1', completed_at = now()",
		"expired":   "expires_at = now() - interval '1 minute'",
	} {
		t.Run(status, func(t *testing.T) {
			t.Parallel()
			adapter := &interruptedAdapter{selectionTestAdapter: &selectionTestAdapter{}}
			c := newConnectLinkTest(t, "facebook", adapter)
			link, token := c.createLink()
			adapter.onStart = func() {
				_, err := c.db.ExecContext(t.Context(), "UPDATE connect_links SET "+end+" WHERE id = ?", link.ID)
				require.NoError(t, err)
			}
			rec := c.request(http.MethodPost, "/api/v1/connect/"+token+"/start", map[string]any{"platform": "facebook"}, false, "")
			require.Equal(t, http.StatusConflict, rec.Code, rec.Body.String())
			require.Empty(t, rec.Header().Get("Set-Cookie"))
			require.Equal(t, status, c.page(token).Status)
		})
	}
}

func TestConnectLinkIgnoresAnAttemptAnotherStartReplaced(t *testing.T) {
	t.Parallel()
	c := newConnectLinkTest(t, "facebook", &selectionTestAdapter{})
	_, token := c.createLink()

	// The first browser comes back after a second one signed in and is choosing.
	firstState, firstCookie := c.start(token, "facebook")
	state, cookie := c.start(token, "facebook")
	c.callback("facebook", state, cookie)
	require.Equal(t, "selecting", c.pageIn(token, cookie).Status)
	c.callback("facebook", firstState, firstCookie)
	page := c.pageIn(token, cookie)
	require.Equal(t, "selecting", page.Status, page.Error)
	require.Len(t, page.Options, 2)
}

func TestConnectLinkIgnoresASignInReplacedWhileItFinishes(t *testing.T) {
	t.Parallel()
	adapter := &interruptedAdapter{selectionTestAdapter: &selectionTestAdapter{}}
	c := newConnectLinkTest(t, "facebook", adapter)
	_, token := c.createLink()
	state, cookie := c.start(token, "facebook")
	var newCookie string
	adapter.onExchange = func() { _, newCookie = c.start(token, "facebook") }
	c.callback("facebook", state, cookie)
	require.NotEmpty(t, newCookie)
	require.Equal(t, "open", c.pageIn(token, newCookie).Status)
}

func TestConnectLinkMadeInTheApp(t *testing.T) {
	t.Parallel()
	c := newConnectLinkTest(t, "threads", &directOAuthTestAdapter{})
	body := map[string]any{"workspace_id": "ws-1", "platforms": []string{"threads"}, "expires_in_days": 7}
	create := func() (ConnectLink, string) {
		rec := c.request(http.MethodPost, "/api/v1/connect-links", body, true, "")
		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		var link ConnectLink
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &link))
		return link, strings.TrimPrefix(link.URL, "https://app.openpost.test/connect/")
	}
	list := func() (links []ConnectLink, platforms []string) {
		rec := c.request(http.MethodGet, "/api/v1/connect-links?workspace_id=ws-1", nil, true, "")
		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		var out ConnectLinksOutput
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &out.Body))
		return out.Body.Items, out.Body.Platforms
	}

	used, token := create()
	require.WithinDuration(t, time.Now().Add(7*24*time.Hour), used.ExpiresAt, time.Minute)
	state, cookie := c.start(token, "threads")
	c.callback("threads", state, cookie)
	page := c.page(token)
	require.Equal(t, "connected", page.Status, page.Error)
	require.Empty(t, page.ReturnURL, "there is no site to go back to")
	require.Empty(t, page.ReturnHost)

	open, openToken := create()
	links, platforms := list()
	require.Equal(t, []string{"threads"}, platforms, "only networks that can be connected now")
	require.Len(t, links, 2)
	require.Equal(t, []string{open.ID, open.URL, "open"}, []string{links[0].ID, links[0].URL, links[0].Status}, "an open link can be copied again")
	require.Equal(t, []string{used.ID, "", "connected"}, []string{links[1].ID, links[1].URL, links[1].Status})

	revoke := func(id string, authenticated bool) int {
		return c.request(http.MethodDelete, "/api/v1/connect-links/"+id+"?workspace_id=ws-1", nil, authenticated, "").Code
	}
	require.Equal(t, http.StatusUnauthorized, revoke(open.ID, false))
	require.Equal(t, http.StatusConflict, revoke(used.ID, true))
	require.Equal(t, http.StatusNotFound, revoke("no-such-link", true))

	// Somebody already signing in does not get through once the link is revoked.
	state, cookie = c.start(openToken, "threads")
	require.Equal(t, http.StatusNoContent, revoke(open.ID, true))
	c.callback("threads", state, cookie)
	require.Equal(t, "expired", c.page(openToken).Status)
	require.Equal(t, http.StatusConflict, c.request(http.MethodPost, "/api/v1/connect/"+openToken+"/start", map[string]any{"platform": "threads"}, false, "").Code)
	links, _ = list()
	require.Equal(t, []string{"expired", ""}, []string{links[0].Status, links[0].URL})
}

// interruptedSignIn runs something else between a network's answer and the save.
type interruptedSignIn struct {
	*directOAuthTestAdapter
	beforeSave func()
}

func (a *interruptedSignIn) GetProfile(ctx context.Context, accessToken string) (*platform.UserProfile, error) {
	a.beforeSave()
	return a.directOAuthTestAdapter.GetProfile(ctx, accessToken)
}

// Whoever revokes a link is told that it has ended: a sign-in under way at that
// moment must not add a channel afterwards, and neither must one whose link
// somebody else has used by then.
func TestConnectLinkThatEndsDuringASignInSavesNothing(t *testing.T) {
	t.Parallel()
	revoke := func(c *connectLinkTest, id string) {
		rec := c.request(http.MethodDelete, "/api/v1/connect-links/"+id+"?workspace_id=ws-1", nil, true, "")
		require.Equal(c.t, http.StatusNoContent, rec.Code, rec.Body.String())
	}
	use := func(c *connectLinkTest, id string) {
		_, err := c.db.ExecContext(c.t.Context(), "UPDATE connect_links SET status = 'connected', completed_at = now() WHERE id = ?", id)
		require.NoError(c.t, err)
	}
	ended := func(c *connectLinkTest, token, status string) {
		require.Equal(c.t, status, c.page(token).Status)
		count, err := c.db.NewSelect().Model((*models.SocialAccount)(nil)).Where("workspace_id = 'ws-1'").Count(c.t.Context())
		require.NoError(c.t, err)
		require.Zero(c.t, count)
	}
	for status, end := range map[string]func(*connectLinkTest, string){"expired": revoke, "connected": use} {
		t.Run(status+" while signing in", func(t *testing.T) {
			t.Parallel()
			adapter := &interruptedSignIn{directOAuthTestAdapter: &directOAuthTestAdapter{}}
			c := newConnectLinkTest(t, "threads", adapter)
			link, token := c.createLink("threads")
			adapter.beforeSave = func() { end(c, link.ID) }
			state, cookie := c.start(token, "threads")
			c.callback("threads", state, cookie)
			ended(c, token, status)
		})
		t.Run(status+" while choosing pages", func(t *testing.T) {
			t.Parallel()
			adapter := &selectionTestAdapter{}
			c := newConnectLinkTest(t, "facebook", adapter)
			link, token := c.createLink("facebook")
			state, cookie := c.start(token, "facebook")
			c.callback("facebook", state, cookie)
			adapter.onSelect = func() { end(c, link.ID) }
			rec := c.request(http.MethodPost, "/api/v1/connect/"+token+"/selection", map[string]any{"selection_ids": []string{"page-2"}}, false, cookie)
			require.Equal(t, http.StatusConflict, rec.Code, rec.Body.String())
			ended(c, token, status)
		})
	}
}

func TestConnectLinksNeedTheRightToConnect(t *testing.T) {
	t.Parallel()
	c := newConnectLinkTest(t, "threads", &directOAuthTestAdapter{})
	link, _ := c.createLink("threads")
	_, err := c.db.NewUpdate().Model((*models.WorkspaceMember)(nil)).Set("role = ?", models.WorkspaceRoleViewer).
		Where("workspace_id = 'ws-1' AND user_id = 'user-1'").Exec(t.Context())
	require.NoError(t, err)
	require.Equal(t, http.StatusForbidden, c.request(http.MethodGet, "/api/v1/connect-links?workspace_id=ws-1", nil, true, "").Code)
	require.Equal(t, http.StatusForbidden, c.request(http.MethodDelete, "/api/v1/connect-links/"+link.ID+"?workspace_id=ws-1", nil, true, "").Code)
}
