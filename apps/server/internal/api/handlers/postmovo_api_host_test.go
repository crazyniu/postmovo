package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humaecho"
	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/require"
)

const (
	testAPIAppURL  = "https://app.openpost.test"
	testAPIHostURL = "https://api.openpost.test"
)

type echoedID struct {
	Body struct {
		ID string `json:"id"`
	}
}

// newAPIHostServer serves the API like production: on the app's /api/v1 and on
// a host of its own, with the web app behind every other path.
func newAPIHostServer() *echo.Echo {
	e := echo.New()
	e.HTTPErrorHandler = ProblemHTTPErrorHandler(e.DefaultHTTPErrorHandler)
	e.Pre(APIHost(testAPIHostURL))
	api := humaecho.NewV4WithGroup(e, e.Group(apiRoute), huma.DefaultConfig("Test", "1.0.0"))
	huma.Get(api, "/things/{id}", func(_ context.Context, in *struct {
		ID string `path:"id"`
	}) (*echoedID, error) {
		out := &echoedID{}
		out.Body.ID = in.ID
		return out, nil
	})
	e.GET("/media/:id", func(c echo.Context) error { return c.String(http.StatusOK, "file "+c.Param("id")) })
	e.GET("/openapi.json", func(c echo.Context) error { return c.String(http.StatusOK, "contract") })
	NewPublicDiscoveryHandler(testAPIAppURL, "", testAPIHostURL, "1.2.3").RegisterRoutes(e)
	e.GET("/*", func(c echo.Context) error { return c.HTML(http.StatusOK, "the web app") })
	return e
}

func askAPIHost(t *testing.T, e *echo.Echo, method, address, accept string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), method, address, nil)
	req.Header.Set("Accept", accept)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	return rec
}

func TestAPIHostIsTheAppsAPIUnderAnotherName(t *testing.T) {
	e := newAPIHostServer()
	for address, id := range map[string]string{
		testAPIAppURL + "/api/v1/things/th_1":        "th_1",
		testAPIHostURL + "/v1/things/th_1":           "th_1",
		testAPIHostURL + "/v1/things/th_1?limit=2":   "th_1",
		testAPIAppURL + "/api/v1/things/a%2Fb":       "a%2Fb",
		testAPIHostURL + "/v1/things/a%2Fb":          "a%2Fb",
		testAPIHostURL + "/api/v1/things/th_1":       "th_1",
		"https://API.openpost.test/v1/things/upper1": "upper1",
	} {
		rec := askAPIHost(t, e, http.MethodGet, address, "*/*")
		require.Equal(t, http.StatusOK, rec.Code, address)
		var body struct {
			ID string `json:"id"`
		}
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body), address)
		require.Equal(t, id, body.ID, address)
	}

	require.Equal(t, "file med_1", askAPIHost(t, e, http.MethodGet, testAPIHostURL+"/media/med_1", "*/*").Body.String())
	require.Equal(t, "contract", askAPIHost(t, e, http.MethodGet, testAPIHostURL+"/openapi.json", "*/*").Body.String())
}

func TestAPIHostShowsNothingElseOfTheApp(t *testing.T) {
	e := newAPIHostServer()
	for _, path := range []string{"/", "/v1", "/login", "/mcp", "/settings"} {
		opened := askAPIHost(t, e, http.MethodGet, testAPIHostURL+path, "text/html,*/*")
		require.Equal(t, http.StatusFound, opened.Code, path)
		require.Equal(t, apiDocsURL, opened.Header().Get("Location"), path)

		called := askAPIHost(t, e, http.MethodGet, testAPIHostURL+path, "application/json")
		require.Equal(t, http.StatusNotFound, called.Code, path)
		require.Contains(t, called.Body.String(), apiHostUnknown, path)
	}
	require.Equal(t, apiHostRobots, askAPIHost(t, e, http.MethodGet, testAPIHostURL+"/robots.txt", "*/*").Body.String())

	require.Equal(t, "the web app", askAPIHost(t, e, http.MethodGet, testAPIAppURL+"/login", "text/html").Body.String())
}

func TestAPICatalogNamesTheAPIHost(t *testing.T) {
	e := newAPIHostServer()
	for _, origin := range []string{testAPIAppURL, testAPIHostURL} {
		rec := askAPIHost(t, e, http.MethodGet, origin+"/.well-known/api-catalog", "*/*")
		require.Equal(t, http.StatusOK, rec.Code)
		require.Contains(t, rec.Body.String(), `"anchor":"https://api.openpost.test/v1"`)
		require.Contains(t, rec.Body.String(), `"href":"https://api.openpost.test/v1/ready"`)
		require.NotContains(t, rec.Body.String(), "/api/v1")
	}
}
