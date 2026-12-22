package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"

	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/require"
)

func TestRootSendsSignedOutVisitorsToSignIn(t *testing.T) {
	e := echo.New()
	handler := spaRequestHandler{webFS: fstest.MapFS{"index.html": {Data: []byte("<html><head></head><body></body></html>")}}}
	e.GET("/*", handler.serve)

	for name, test := range map[string]struct {
		target   string
		cookie   string
		status   int
		location string
	}{
		"signed out":          {target: "/", status: http.StatusFound, location: "/login"},
		"empty session":       {target: "/", cookie: "openpost_session=", status: http.StatusFound, location: "/login"},
		"signed in":           {target: "/", cookie: "openpost_session=token", status: http.StatusOK},
		"return with a query": {target: "/?reauth=1", status: http.StatusOK},
	} {
		t.Run(name, func(t *testing.T) {
			request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, test.target, nil)
			if test.cookie != "" {
				request.Header.Set("Cookie", test.cookie)
			}
			response := httptest.NewRecorder()
			e.ServeHTTP(response, request)
			require.Equal(t, test.status, response.Code)
			require.Equal(t, test.location, response.Header().Get("Location"))
		})
	}
}
