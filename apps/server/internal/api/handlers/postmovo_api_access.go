package handlers

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/uptrace/bun"

	"github.com/openpost/backend/internal/api/middleware"
	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/externalapps"
	"github.com/openpost/backend/internal/services/postmovoplans"
)

// Buffer's API settings: how much of the plan's API requests a person used,
// and the app clients they registered so their own users can connect PostMovo
// accounts. Upstream keeps app clients to the instance admin; here every
// person registers their own, as many as their plan allows.

// APIAccessHandler serves a person's API usage and app clients.
type APIAccessHandler struct {
	db    *bun.DB
	auth  middleware.Authenticator
	apps  *externalapps.Service
	plans *postmovoplans.Service
}

// NewAPIAccessHandler takes the instance's entitlement service: usage and
// plan limits exist only on an instance with plans.
func NewAPIAccessHandler(db *bun.DB, auth middleware.Authenticator, apps *externalapps.Service, entitlement any) *APIAccessHandler {
	return &APIAccessHandler{db: db, auth: auth, apps: apps, plans: planCounts(entitlement)}
}

type APIUsageWindow struct {
	Used  int64 `json:"used"`
	Limit int64 `json:"limit"`
}

type APIUsageOutput struct {
	Body struct {
		Metered         bool           `json:"metered" doc:"False when this instance has no plans: requests are not counted or limited"`
		Plan            string         `json:"plan" enum:"none,free,essentials,team,agency" doc:"The plan the limits come from"`
		QuarterHour     APIUsageWindow `json:"quarter_hour" doc:"Requests in the last 15 minutes"`
		Day             APIUsageWindow `json:"day" doc:"Requests in the last 24 hours"`
		Month           APIUsageWindow `json:"month" doc:"Requests in the last 30 days"`
		MonthPerChannel int64          `json:"month_per_channel" doc:"30-day requests the plan adds per connected channel"`
		MonthCap        int64          `json:"month_cap" doc:"The most 30-day requests the plan allows"`
		APIKeys         *int64         `json:"api_keys,omitempty" doc:"API keys the person keeps. Absent when unlimited."`
		AppClients      *int64         `json:"app_clients,omitempty" doc:"App clients the person keeps. Absent when unlimited."`
	}
}

type AppClientResponse struct {
	ID            string   `json:"id"`
	ClientID      string   `json:"client_id"`
	Name          string   `json:"name"`
	ClientType    string   `json:"client_type" enum:"public,confidential"`
	AllowedScopes []string `json:"allowed_scopes"`
	RedirectURIs  []string `json:"redirect_uris"`
	CreatedAt     string   `json:"created_at"`
}

type ListAppClientsOutput struct {
	Body struct {
		Clients []AppClientResponse `json:"clients"`
		Scopes  []string            `json:"scopes" doc:"Scopes an app client can ask for"`
	}
}

type CreateAppClientInput struct {
	Body struct {
		Name          string   `json:"name" minLength:"1" maxLength:"120"`
		ClientType    string   `json:"client_type" enum:"public,confidential" doc:"Confidential clients keep a secret on a server; public clients use PKCE only"`
		RedirectURIs  []string `json:"redirect_uris" minItems:"1" uniqueItems:"true"`
		AllowedScopes []string `json:"allowed_scopes" minItems:"1" uniqueItems:"true"`
	}
}

type CreateAppClientOutput struct {
	Body struct {
		Client       AppClientResponse `json:"client"`
		ClientSecret string            `json:"client_secret,omitempty" doc:"Confidential client secret. Returned once."`
	}
}

type AppClientPathInput struct {
	ID string `path:"id" doc:"App client ID"`
}

type AppClientSecretOutput struct {
	Body struct {
		ClientSecret string `json:"client_secret" doc:"Replacement secret. Returned once."`
	}
}

func (h *APIAccessHandler) RegisterRoutes(api huma.API) {
	auth := huma.Middlewares{middleware.AuthMiddleware(api, h.auth)}
	huma.Register(api, huma.Operation{
		OperationID: "get-api-usage", Method: http.MethodGet, Path: "/api-usage",
		Summary:     "Get the caller's API usage",
		Description: "Requests the caller's API keys and AI connections made in the last 15 minutes, 24 hours and 30 days, against their plan's limits.",
		Tags:        []string{tagAuth}, Middlewares: auth,
	}, h.usage)
	huma.Register(api, huma.Operation{
		OperationID: "list-app-clients", Method: http.MethodGet, Path: "/app-clients",
		Summary: "List the caller's app clients", Tags: []string{tagAuth}, Middlewares: auth,
	}, h.listClients)
	huma.Register(api, huma.Operation{
		OperationID: "create-app-client", Method: http.MethodPost, Path: "/app-clients",
		Summary:     "Register an app client",
		Description: "Registers an OAuth client that lets other people connect their PostMovo accounts to the caller's app. Needs a browser session.",
		Tags:        []string{tagAuth}, Middlewares: auth, DefaultStatus: http.StatusCreated, Errors: []int{400, 402, 403},
	}, h.createClient)
	huma.Register(api, huma.Operation{
		OperationID: "delete-app-client", Method: http.MethodDelete, Path: "/app-clients/{id}",
		Summary:     "Delete an app client",
		Description: "Revokes the client and every connection made through it.",
		Tags:        []string{tagAuth}, Middlewares: auth, Errors: []int{403, 404},
	}, h.deleteClient)
	huma.Register(api, huma.Operation{
		OperationID: "rotate-app-client-secret", Method: http.MethodPost, Path: "/app-clients/{id}/secret",
		Summary: "Replace an app client's secret", Tags: []string{tagAuth}, Middlewares: auth, Errors: []int{400, 403, 404},
	}, h.rotateSecret)
}

func (h *APIAccessHandler) usage(ctx context.Context, _ *struct{}) (*APIUsageOutput, error) {
	out := &APIUsageOutput{}
	out.Body.Plan = string(postmovoplans.Team)
	if h.plans == nil {
		return out, nil
	}
	userID := middleware.GetUserID(ctx)
	usage, err := h.plans.APIUsage(ctx, userID)
	if err != nil {
		return nil, huma.Error500InternalServerError("failed to load API usage")
	}
	standing, err := h.plans.StandingOfUser(ctx, userID)
	if err != nil {
		return nil, huma.Error500InternalServerError("failed to load the plan")
	}
	out.Body.Metered = true
	out.Body.Plan = string(usage.Plan)
	out.Body.QuarterHour = APIUsageWindow{Used: usage.QuarterHour.Used, Limit: usage.QuarterHour.Limit}
	out.Body.Day = APIUsageWindow{Used: usage.Day.Used, Limit: usage.Day.Limit}
	out.Body.Month = APIUsageWindow{Used: usage.Month.Used, Limit: usage.Month.Limit}
	out.Body.MonthPerChannel = usage.MonthPerChannel
	out.Body.MonthCap = usage.MonthCap
	out.Body.APIKeys = planLimit(standing.Limits.APIKeys)
	out.Body.AppClients = planLimit(standing.Limits.AppClients)
	return out, nil
}

func (h *APIAccessHandler) listClients(ctx context.Context, _ *struct{}) (*ListAppClientsOutput, error) {
	var apps []models.ExternalApplication
	if err := h.db.NewSelect().Model(&apps).
		Where("created_by_user_id = ? AND revoked_at IS NULL", middleware.GetUserID(ctx)).
		Order("created_at DESC").Scan(ctx); err != nil {
		return nil, huma.Error500InternalServerError("failed to list app clients")
	}
	out := &ListAppClientsOutput{}
	out.Body.Clients = make([]AppClientResponse, 0, len(apps))
	for _, app := range apps {
		out.Body.Clients = append(out.Body.Clients, appClientResponse(app))
	}
	out.Body.Scopes = appClientScopes()
	return out, nil
}

// appClientScopes are the API scopes an app client can ask for. MCP scopes
// are a different resource that cannot be mixed with them, and assistants get
// those by signing in over MCP, so they are not offered here.
func appClientScopes() []string {
	scopes := externalapps.SupportedScopes()
	return slices.DeleteFunc(scopes, func(scope string) bool { return strings.HasPrefix(scope, "mcp:") })
}

func (h *APIAccessHandler) createClient(ctx context.Context, input *CreateAppClientInput) (*CreateAppClientOutput, error) {
	if err := requireAppClientSession(ctx); err != nil {
		return nil, err
	}
	userID := middleware.GetUserID(ctx)
	if h.plans != nil {
		if err := planCountError(h.plans.CheckAppClients(ctx, userID)); err != nil {
			return nil, err
		}
	}
	result, err := h.apps.RegisterApplication(ctx, externalapps.RegisterApplicationInput{
		Name: input.Body.Name, ClientType: input.Body.ClientType, RedirectURIs: input.Body.RedirectURIs,
		AllowedScopes: input.Body.AllowedScopes, CreatedByUserID: userID,
	})
	if err != nil {
		return nil, externalApplicationError(err)
	}
	out := &CreateAppClientOutput{}
	out.Body.Client = appClientResponse(result.Application)
	out.Body.ClientSecret = result.ClientSecret
	return out, nil
}

func (h *APIAccessHandler) deleteClient(ctx context.Context, input *AppClientPathInput) (*struct{}, error) {
	if err := h.requireOwnClient(ctx, input.ID); err != nil {
		return nil, err
	}
	if err := h.apps.RevokeApplication(ctx, input.ID); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, huma.Error500InternalServerError("failed to delete the app client")
	}
	return &struct{}{}, nil
}

func (h *APIAccessHandler) rotateSecret(ctx context.Context, input *AppClientPathInput) (*AppClientSecretOutput, error) {
	if err := h.requireOwnClient(ctx, input.ID); err != nil {
		return nil, err
	}
	secret, err := h.apps.RotateClientSecret(ctx, input.ID)
	switch {
	case errors.Is(err, externalapps.ErrInvalidClient):
		return nil, huma.Error400BadRequest("Public clients have no secret.")
	case errors.Is(err, sql.ErrNoRows):
		return nil, huma.Error404NotFound("app client not found")
	case err != nil:
		return nil, huma.Error500InternalServerError("failed to replace the secret")
	}
	out := &AppClientSecretOutput{}
	out.Body.ClientSecret = secret
	return out, nil
}

// requireOwnClient lets a person change only a working client they registered.
func (h *APIAccessHandler) requireOwnClient(ctx context.Context, clientID string) error {
	if err := requireAppClientSession(ctx); err != nil {
		return err
	}
	owned, err := h.db.NewSelect().Model((*models.ExternalApplication)(nil)).
		Where("id = ? AND created_by_user_id = ? AND revoked_at IS NULL", strings.TrimSpace(clientID), middleware.GetUserID(ctx)).
		Exists(ctx)
	if err != nil {
		return huma.Error500InternalServerError("failed to load the app client")
	}
	if !owned {
		return huma.Error404NotFound("app client not found")
	}
	return nil
}

// requireAppClientSession keeps app client changes to the signed-in person:
// an API key or an app's token must not mint new credentials.
func requireAppClientSession(ctx context.Context) error {
	if strings.TrimSpace(middleware.GetSessionID(ctx)) == "" {
		return huma.Error403Forbidden("Sign in to manage app clients.")
	}
	return nil
}

func appClientResponse(app models.ExternalApplication) AppClientResponse {
	redirects := []string{}
	_ = json.Unmarshal([]byte(app.RedirectURIsJSON), &redirects)
	return AppClientResponse{
		ID: app.ID, ClientID: app.ClientID, Name: app.Name, ClientType: app.ClientType,
		AllowedScopes: strings.Fields(app.AllowedScopes), RedirectURIs: redirects,
		CreatedAt: app.CreatedAt.UTC().Format(time.RFC3339),
	}
}
