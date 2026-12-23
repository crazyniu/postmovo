package api

import (
	"net/http"
	"net/http/httptest"
	"regexp"
	"testing"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humaecho"
	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/require"
)

// Every operation documented as signed-in only must turn an anonymous caller
// away before it reads the request. A route that leaves out its middleware
// answers here instead.
func TestSignedInOperationsRefuseAnonymousCallers(t *testing.T) {
	t.Parallel()
	server := echo.New()
	api := humaecho.NewV4WithGroup(server, server.Group("/api/v1"), OpenAPIConfig("1.0.0"))
	RegisterHumaRoutes(api, RouteDeps{Authenticator: reviewOnlySweepAuthenticator{}})

	parameter := regexp.MustCompile(`\{[^}]+\}`)
	checked := 0
	for path, item := range api.OpenAPI().Paths {
		for method, operation := range map[string]*huma.Operation{
			http.MethodGet: item.Get, http.MethodPost: item.Post, http.MethodPut: item.Put,
			http.MethodPatch: item.Patch, http.MethodDelete: item.Delete,
		} {
			if operation == nil || operation.Security != nil {
				continue
			}
			checked++
			response := httptest.NewRecorder()
			request := httptest.NewRequestWithContext(t.Context(), method, "/api/v1"+parameter.ReplaceAllString(path, "x"), nil)
			func() {
				defer func() {
					if cause := recover(); cause != nil {
						t.Errorf("%s ran for an anonymous caller: %v", operation.OperationID, cause)
					}
				}()
				server.ServeHTTP(response, request)
			}()
			if response.Code != http.StatusUnauthorized {
				t.Errorf("%s answered an anonymous caller with %d", operation.OperationID, response.Code)
			}
		}
	}
	require.Greater(t, checked, 200)
}
