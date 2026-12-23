package handlers

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humaecho"
	"github.com/labstack/echo/v4"
	"github.com/openpost/backend/internal/services/auth"
	"github.com/openpost/backend/internal/services/entitlements"
	"github.com/openpost/backend/internal/services/postmovoplans"
	"github.com/openpost/backend/internal/testdb"
	"github.com/stretchr/testify/require"
)

func TestAuthConfigurationSaysWhetherPlansAreSold(t *testing.T) {
	t.Parallel()

	db := testdb.New(t)
	for name, test := range map[string]struct {
		service entitlements.Service
		want    bool
	}{
		"without plans": {service: entitlements.NewSelfHostedService(), want: false},
		"with plans":    {service: postmovoplans.NewService(db), want: true},
	} {
		t.Run(name, func(t *testing.T) {
			authHandler := NewAuthHandler(db, auth.NewService("auth-config-plans-test-secret"), nil, nil, nil, false)
			authHandler.SetEntitlement(test.service)
			e := echo.New()
			authHandler.Configuration(humaecho.NewV4WithGroup(e, e.Group("/api/v1"), huma.DefaultConfig("Test", "1.0.0")))

			response := jsonRequest(t, e, http.MethodGet, "/api/v1/auth/config", nil, "")
			require.Equal(t, http.StatusOK, response.Code, response.Body.String())
			var body struct {
				PlansEnabled bool `json:"plans_enabled"`
			}
			require.NoError(t, json.Unmarshal(response.Body.Bytes(), &body))
			require.Equal(t, test.want, body.PlansEnabled)
		})
	}
}
