package workspacewebhooks

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/openpost/backend/internal/services/externalwebhooks"
)

func header(name, value string) WebhookHeader { return WebhookHeader{Name: name, Value: &value} }

// headerTestService is a service whose test brings its own server.
func headerTestService(t *testing.T) *Service {
	t.Helper()
	service, db, _, _ := newTestService(t, http.StatusNoContent)
	require.NotNil(t, db)
	return service
}

func TestEndpointHeadersGoWithEveryRequestAndStayHidden(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	service := headerTestService(t)
	var got http.Header
	server := httptest.NewTLSServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) { got = r.Header }))
	defer server.Close()
	service.httpClient = server.Client()

	webhook, _, err := service.Create(ctx, "ws-1", "user-1", Endpoint{
		Name: " Shop ", URL: server.URL, Events: []string{"post.published"},
		Headers: []WebhookHeader{header("authorization", "Bearer first"), header("X-Team", "one")},
	})
	require.NoError(t, err)
	require.Equal(t, "Shop", webhook.Name)
	require.NotContains(t, string(webhook.HeadersEncrypted), "Bearer first")
	names, err := service.HeaderNames(webhook)
	require.NoError(t, err)
	require.Equal(t, []string{"Authorization", "X-Team"}, names)
	_, err = service.Test(ctx, "ws-1", webhook.ID)
	require.NoError(t, err)
	require.Equal(t, "Bearer first", got.Get("Authorization"))

	// A header without a value keeps the one it has; one that is left out goes.
	_, err = service.Update(ctx, "ws-1", webhook.ID, Update{Headers: []WebhookHeader{{Name: "Authorization"}, header("X-New", "two")}})
	require.NoError(t, err)
	_, err = service.Test(ctx, "ws-1", webhook.ID)
	require.NoError(t, err)
	require.Equal(t, "Bearer first", got.Get("Authorization"))
	require.Equal(t, "two", got.Get("X-New"))
	require.Empty(t, got.Get("X-Team"))

	// Another change leaves them alone, an empty list takes them away.
	name := "Blog"
	webhook, err = service.Update(ctx, "ws-1", webhook.ID, Update{Name: &name})
	require.NoError(t, err)
	require.NotEmpty(t, webhook.HeadersEncrypted)
	webhook, err = service.Update(ctx, "ws-1", webhook.ID, Update{Headers: []WebhookHeader{}})
	require.NoError(t, err)
	names, err = service.HeaderNames(webhook)
	require.NoError(t, err)
	require.Empty(t, names)
	require.Equal(t, "Blog", webhook.Name)
}

func TestHeaderValuesStayWithTheURLTheyWereEnteredFor(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	service := headerTestService(t)
	first, second := "https://one.example.test/hook", "https://two.example.test/hook"
	webhook, _, err := service.Create(ctx, "ws-1", "user-1", Endpoint{
		URL: first, Events: []string{"post.published"}, Headers: []WebhookHeader{header("X-Key", "one")},
	})
	require.NoError(t, err)
	kept := []WebhookHeader{{Name: "X-Key"}}

	for reason, change := range map[string]Update{
		"no headers named":  {URL: &second},
		"a value left out":  {URL: &second, Headers: kept},
		"only some renewed": {URL: &second, Headers: append([]WebhookHeader{header("X-Team", "a")}, kept...)},
	} {
		_, err = service.Update(ctx, "ws-1", webhook.ID, change)
		require.ErrorIs(t, err, ErrInvalid, reason)
	}
	webhook, err = service.Get(ctx, "ws-1", webhook.ID)
	require.NoError(t, err)
	require.Equal(t, first, webhook.URL)

	_, err = service.Update(ctx, "ws-1", webhook.ID, Update{URL: &first, Headers: kept})
	require.NoError(t, err)
	webhook, err = service.Update(ctx, "ws-1", webhook.ID, Update{URL: &second, Headers: []WebhookHeader{header("X-Key", "two")}})
	require.NoError(t, err)
	headers, err := service.headers(webhook)
	require.NoError(t, err)
	require.Equal(t, map[string]string{"X-Key": "two"}, headers)
	webhook, err = service.Update(ctx, "ws-1", webhook.ID, Update{URL: &first, Headers: []WebhookHeader{}})
	require.NoError(t, err)
	require.Equal(t, first, webhook.URL)
	require.Empty(t, webhook.HeadersEncrypted)
}

func TestTwoChangesAtOnceAreBothKept(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	service := headerTestService(t)
	webhook, _, err := service.Create(ctx, "ws-1", "user-1", Endpoint{URL: "https://one.example.test/hook", Events: []string{"post.published"}})
	require.NoError(t, err)

	// While one change looks its URL up, somebody else gives the endpoint a name.
	name, address := "Shop", "https://two.example.test/hook"
	service.validateURL = func(ctx context.Context, _ *url.URL) error {
		_, err := service.Update(ctx, "ws-1", webhook.ID, Update{Name: &name})
		return err
	}
	webhook, err = service.Update(ctx, "ws-1", webhook.ID, Update{URL: &address})
	require.NoError(t, err)
	require.Equal(t, name, webhook.Name)
	require.Equal(t, address, webhook.URL)
}

func TestEndpointHeadersPostMovoRefuses(t *testing.T) {
	t.Parallel()
	for reason, headers := range map[string][]WebhookHeader{
		"its own signature":  {header("x-postmovo-signature", "v1=forged")},
		"the content type":   {header("Content-Type", "text/plain")},
		"not a name":         {header("Two Words", "a")},
		"a second line":      {header("X-Key", "a\r\nX-Other: b")},
		"the same one twice": {header("X-Key", "a"), header("x-key", "b")},
		"no value yet":       {{Name: "X-Key"}},
	} {
		_, err := checkHeaders(headers, map[string]string{})
		require.ErrorIs(t, err, ErrInvalid, reason)
	}
}

func TestRedirectToAnotherHostLeavesTheHeadersBehind(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	service := headerTestService(t)
	var got http.Header
	other := httptest.NewTLSServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) { got = r.Header }))
	defer other.Close()
	first := httptest.NewTLSServer(http.RedirectHandler(other.URL, http.StatusTemporaryRedirect))
	defer first.Close()
	service.httpClient = other.Client()
	service.httpClient.CheckRedirect = keepHeadersHome(nil)

	webhook, _, err := service.Create(ctx, "ws-1", "user-1", Endpoint{
		URL: first.URL, Events: []string{"post.published"}, Headers: []WebhookHeader{header("X-Key", "secret")},
	})
	require.NoError(t, err)
	delivery, err := service.Test(ctx, "ws-1", webhook.ID)
	require.NoError(t, err)
	require.Equal(t, StatusDelivered, delivery.Status, delivery.LastError)
	require.Empty(t, got.Get("X-Key"))
	require.NotEmpty(t, got.Get("X-PostMovo-Signature"))
}

func TestNewSecretSignsWhatIsSentFromThenOn(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	service, _, server, got := newTestService(t, http.StatusNoContent)
	webhook, first, err := service.Create(ctx, "ws-1", "user-1", Endpoint{URL: server.URL, Events: []string{"post.published"}})
	require.NoError(t, err)
	_, _, err = service.RenewSecret(ctx, "ws-2", webhook.ID)
	require.ErrorIs(t, err, ErrNotFound)

	_, second, err := service.RenewSecret(ctx, "ws-1", webhook.ID)
	require.NoError(t, err)
	require.NotEqual(t, first, second)
	require.True(t, strings.HasPrefix(second, "whsec_"))
	_, err = service.Test(ctx, "ws-1", webhook.ID)
	require.NoError(t, err)
	require.Len(t, *got, 1)
	sent := (*got)[0]
	require.Equal(t, "v1="+externalwebhooks.Signature(second, sent.timestamp, sent.body), sent.signature)
}
