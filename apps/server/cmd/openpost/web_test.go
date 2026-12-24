package main

import (
	"context"
	"encoding/json"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"testing/fstest"

	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/require"
)

func registerSpaRoutes(e *echo.Echo, webFS fs.FS) {
	routes, _ := loadSpaRouteManifest(webFS)
	registerSpaRoutesWithMatcher(e, webFS, "", routes)
}

func withAppRoutes(webFS fstest.MapFS, routes ...string) fstest.MapFS {
	type routeManifest struct {
		SchemaVersion int      `json:"schema_version"`
		Routes        []string `json:"routes"`
	}
	data, err := json.Marshal(routeManifest{SchemaVersion: 1, Routes: routes})
	if err != nil {
		panic(err)
	}
	webFS[spaRouteManifestPath] = &fstest.MapFile{Data: data}
	return webFS
}

func TestPWAControlFilesRevalidate(t *testing.T) {
	for _, asset := range []string{"sw.js", "pwa-cache-cleanup.js", "manifest.webmanifest"} {
		t.Run(asset, func(t *testing.T) {
			webFS := fstest.MapFS{asset: {Data: []byte("control file")}}
			e := echo.New()
			registerSpaRoutes(e, webFS)
			response := httptest.NewRecorder()
			e.ServeHTTP(response, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/"+asset, nil))
			require.Equal(t, http.StatusOK, response.Code)
			require.Equal(t, "no-cache", response.Header().Get("Cache-Control"))
		})
	}
}

func TestEmittedPageWithTrailingSlash(t *testing.T) {
	e := echo.New()
	registerSpaRoutes(e, withAppRoutes(fstest.MapFS{
		"index.html": {Data: []byte("<html>app</html>")},
		"login.html": {Data: []byte(`<script src="./_app/start.js"></script>`)},
	}, "/", "/login"))

	for address, target := range map[string]string{
		"/login/":               "/login",
		"/login/?redirect=%2Fa": "/login?redirect=%2Fa",
		"//login/":              "/login",
	} {
		recorder := httptest.NewRecorder()
		e.ServeHTTP(recorder, httptest.NewRequestWithContext(context.Background(), http.MethodGet, "http://app.test"+address, nil))
		require.Equal(t, http.StatusFound, recorder.Code, address)
		require.Equal(t, target, recorder.Header().Get("Location"), address)
	}

	recorder := httptest.NewRecorder()
	e.ServeHTTP(recorder, httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/login", nil))
	require.Equal(t, http.StatusOK, recorder.Code)
}

func TestSpaFallbackRouting(t *testing.T) {
	webFS := withAppRoutes(fstest.MapFS{
		"index.html": {Data: []byte("<html>app</html>")},
	}, "/", "/calendar", "/publications/[id]", "/video-editor/[...path]")
	e := echo.New()
	registerSpaRoutes(e, webFS)

	tests := []struct {
		name   string
		path   string
		status int
	}{
		{name: "known static route without emitted page", path: "/calendar", status: http.StatusOK},
		{name: "known dynamic route", path: "/publications/pub_123", status: http.StatusOK},
		{name: "known nested rest route", path: "/video-editor/projects/example", status: http.StatusOK},
		{name: "unknown route", path: "/this-route-does-not-exist", status: http.StatusNotFound},
		{name: "static-prefix lookalike", path: "/calendar-export", status: http.StatusNotFound},
		{name: "dynamic route missing parameter", path: "/publications", status: http.StatusNotFound},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			request := httptest.NewRequestWithContext(context.Background(), http.MethodGet, test.path, nil)
			e.ServeHTTP(recorder, request)

			require.Equal(t, test.status, recorder.Code)
			require.Equal(t, "<html>app</html>", recorder.Body.String())
			require.Equal(t, "text/html", recorder.Header().Get("Content-Type"))
			require.Equal(t, "no-cache, no-store, must-revalidate", recorder.Header().Get("Cache-Control"))
		})
	}

	unknownGET := httptest.NewRecorder()
	e.ServeHTTP(unknownGET, httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/missing", nil))
	unknownHEAD := httptest.NewRecorder()
	e.ServeHTTP(unknownHEAD, httptest.NewRequestWithContext(context.Background(), http.MethodHead, "/missing", nil))
	require.Equal(t, http.StatusNotFound, unknownGET.Code)
	require.Equal(t, unknownGET.Code, unknownHEAD.Code)
	for _, header := range []string{"Content-Type", "Content-Length", "Cache-Control", "Pragma", "Expires"} {
		require.Equal(t, unknownGET.Header().Get(header), unknownHEAD.Header().Get(header), header)
	}
	require.Equal(t, strconv.Itoa(unknownGET.Body.Len()), unknownHEAD.Header().Get("Content-Length"))
	require.Empty(t, unknownHEAD.Body.String())

	apiHEAD := httptest.NewRecorder()
	e.ServeHTTP(apiHEAD, httptest.NewRequestWithContext(context.Background(), http.MethodHead, "/api/missing", nil))
	require.Equal(t, http.StatusNotFound, apiHEAD.Code, "API paths stay isolated from the SPA fallback")
	require.Empty(t, apiHEAD.Body.String())
}
