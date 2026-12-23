package api

import (
	"github.com/danielgtaylor/huma/v2"
	"github.com/openpost/backend/internal/automationcatalog"
)

const (
	bearerSecurityScheme        = "bearerAuth"
	sessionCookieSecurityScheme = "sessionCookie"
)

var publicOperationIDs = map[string]struct{}{
	"begin-login-passkey":        {},
	"confirm-email-verification": {},
	"finish-login-passkey":       {},
	"get-auth-configuration":     {},
	"get-running-version":        {},
	"get-telemetry-config":       {},
	"health-check":               {},
	"list-capabilities":          {},
	"list-login-oidc-providers":  {},
	"list-stock-media-providers": {},
	"login":                      {},
	"poll-cli-auth":              {},
	"readiness-check":            {},
	"get-plan-checkout-config":   {},
	"register":                   {},
	"request-password-reset":     {},
	"resend-email-verification":  {},
	"reset-password":             {},
	"search-stock-media":         {},
	"select-stock-media":         {},
	"start-cli-auth":             {},
	"verify-login-recovery-code": {},
	"verify-login-totp":          {},
}

var optionalAuthOperationIDs = map[string]struct{}{
	"get-app-bootstrap":      {},
	"get-auth-session-state": {},
}

func configureAutomationContract(config *huma.Config) {
	if config.Components.SecuritySchemes == nil {
		config.Components.SecuritySchemes = make(map[string]*huma.SecurityScheme)
	}
	config.Components.SecuritySchemes[bearerSecurityScheme] = &huma.SecurityScheme{
		Type:         "http",
		Scheme:       "bearer",
		BearerFormat: "PostMovo API token or session JWT",
	}
	config.Components.SecuritySchemes[sessionCookieSecurityScheme] = &huma.SecurityScheme{
		Type: "apiKey",
		In:   "cookie",
		Name: "openpost_session",
	}
	config.Security = []map[string][]string{
		{bearerSecurityScheme: {}},
		{sessionCookieSecurityScheme: {}},
	}
	config.OnAddOperation = append(config.OnAddOperation, configureOperationContract)
}

func configureOperationContract(_ *huma.OpenAPI, operation *huma.Operation) {
	if _, optionalAuth := optionalAuthOperationIDs[operation.OperationID]; optionalAuth {
		operation.Security = []map[string][]string{
			{},
			{bearerSecurityScheme: {}},
			{sessionCookieSecurityScheme: {}},
		}
	}
	if _, public := publicOperationIDs[operation.OperationID]; public {
		operation.Security = []map[string][]string{}
	}
	automation, ok := automationcatalog.Lookup(operation.OperationID)
	if !ok {
		return
	}
	if operation.Extensions == nil {
		operation.Extensions = make(map[string]any)
	}
	operation.Extensions["x-openpost-automation"] = automation.Metadata()
}
