package api

import "github.com/danielgtaylor/huma/v2"

const openAPIDescription = "PostMovo HTTP API for workspace-scoped social publishing. Use it to inspect accounts and provider readiness, manage media and publications, schedule work, and read publishing results. Every operation still follows token scopes, workspace roles, plan limits, provider capabilities, and destination validation."

// OpenAPIConfig returns the shared public contract metadata used by the server and generator.
// It also installs the problem details error model, so both describe the same errors.
func OpenAPIConfig(version string) huma.Config {
	InstallProblemDetails()
	config := huma.DefaultConfig("PostMovo API", version)
	configureAutomationContract(&config)
	// Huma builds the reference URL while registering routes, before finalization.
	config.Servers = []*huma.Server{{URL: "https://example.com/api/v1"}}
	config.Info.Description = openAPIDescription
	config.Info.TermsOfService = "https://postmovo.com/terms"
	config.Info.Contact = &huma.Contact{
		Name:  "PostMovo support",
		URL:   "https://postmovo.com/contact",
		Email: "support@postmovo.com",
	}
	config.Info.License = &huma.License{
		Name:       "AGPL-3.0-only",
		Identifier: "AGPL-3.0-only",
	}
	return config
}

// FinalizeOpenAPIContract adds connectivity metadata after routes and schemas are registered.
// Delaying this avoids binding generated schema example URLs to the Hosted service origin.
func FinalizeOpenAPIContract(api huma.API) {
	api.OpenAPI().Servers = []*huma.Server{
		{
			URL:         "https://app.postmovo.com/api/v1",
			Description: "PostMovo Hosted service",
		},
		{
			URL:         "/api/v1",
			Description: "The PostMovo instance serving this contract",
		},
	}
}
