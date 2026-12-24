package handlers

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"

	"github.com/danielgtaylor/huma/v2"
	"github.com/openpost/backend/internal/api/middleware"
	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/identity"
)

// The phone app signs in to Google and Apple and connects channels in the
// phone's browser. The browser has no PostMovo session there, so the callbacks
// hand code and state to the app, and the app completes the sign-in itself.

type appSignInStartInput struct {
	ProviderID string `path:"provider_id"`
	Body       struct {
		Signup bool `json:"signup,omitempty"`
	}
}

type appReauthStartInput struct {
	ProviderID string `path:"provider_id"`
	Body       struct {
		Action string `json:"action" minLength:"1"`
	}
}

type appSignInStartOutput struct {
	Body struct {
		AuthorizationURL string `json:"authorization_url"`
		Binding          string `json:"binding" doc:"Send it back to complete the sign-in"`
	}
}

type appSignInCompleteInput struct {
	ProviderID string `path:"provider_id"`
	Body       struct {
		Code    string `json:"code" minLength:"1" maxLength:"4096"`
		State   string `json:"state" minLength:"1" maxLength:"512"`
		Binding string `json:"binding" minLength:"1" maxLength:"512"`
	}
}

type appSignInCompleteOutput struct {
	Body struct {
		Token       string       `json:"token,omitempty"`
		User        *UserProfile `json:"user,omitempty"`
		ReauthGrant string       `json:"reauth_grant,omitempty"`
	}
}

func (h *OIDCHandler) registerAppRoutes(api huma.API) {
	huma.Register(api, huma.Operation{
		OperationID: "start-app-oidc-login",
		Method:      http.MethodPost,
		Path:        "/auth/oidc/{provider_id}/app-start",
		Summary:     "Start an OIDC login from the phone app",
		Tags:        []string{tagAuth},
		Hidden:      true,
		Middlewares: huma.Middlewares{middleware.RequestMetadataMiddleware()},
		Errors:      []int{400, 404},
	}, func(ctx context.Context, input *appSignInStartInput) (*appSignInStartOutput, error) {
		intent := models.OIDCIntentLogin
		if input.Body.Signup {
			intent = models.OIDCIntentSignup
		}
		return h.beginInApp(ctx, identity.BeginInput{
			ProviderID: input.ProviderID, Intent: intent, Origin: signUpOrigin(ctx, nil),
		})
	})

	huma.Register(api, huma.Operation{
		OperationID: "start-app-oidc-reauthentication",
		Method:      http.MethodPost,
		Path:        "/auth/oidc/{provider_id}/app-reauth",
		Summary:     "Start action-bound OIDC reauthentication from the phone app",
		Tags:        []string{tagAuth},
		Hidden:      true,
		Middlewares: huma.Middlewares{middleware.RequestMetadataMiddleware(), middleware.AuthMiddleware(api, h.authenticator)},
		Errors:      []int{400, 401, 404},
	}, func(ctx context.Context, input *appReauthStartInput) (*appSignInStartOutput, error) {
		return h.beginInApp(ctx, identity.BeginInput{
			ProviderID: input.ProviderID, Intent: models.OIDCIntentReauth, ReauthAction: input.Body.Action,
			UserID: middleware.GetUserID(ctx), SessionID: middleware.GetSessionID(ctx),
		})
	})

	huma.Register(api, huma.Operation{
		OperationID: "complete-app-oidc",
		Method:      http.MethodPost,
		Path:        "/auth/oidc/{provider_id}/app-complete",
		Summary:     "Complete an OIDC authentication the phone app started",
		Tags:        []string{tagAuth},
		Hidden:      true,
		Middlewares: huma.Middlewares{middleware.RequestMetadataMiddleware()},
		Errors:      []int{400, 409},
	}, h.completeInApp)
}

func (h *OIDCHandler) beginInApp(ctx context.Context, input identity.BeginInput) (*appSignInStartOutput, error) {
	input.App = true
	result, err := h.identity.Begin(ctx, input)
	if err != nil {
		return nil, oidcHumaError(err)
	}
	out := &appSignInStartOutput{}
	out.Body.AuthorizationURL, out.Body.Binding = result.AuthorizationURL, result.BrowserBinding
	return out, nil
}

func (h *OIDCHandler) completeInApp(ctx context.Context, input *appSignInCompleteInput) (*appSignInCompleteOutput, error) {
	completion, err := h.identity.Complete(ctx, input.ProviderID, input.Body.State, input.Body.Code, input.Body.Binding)
	switch {
	case errors.Is(err, identity.ErrHiddenEmailUnknown):
		// The app asks whether this is a new account before it starts again.
		return nil, huma.Error409Conflict(oidcPublicError(err))
	case err != nil:
		return nil, huma.Error400BadRequest(oidcPublicError(err))
	}
	out := &appSignInCompleteOutput{}
	switch completion.Request.Intent {
	case models.OIDCIntentReauth:
		if err := h.recordCompletionAssurance(
			ctx, completion, completion.Request.SessionID, completion.Request.UserID,
		); err != nil {
			return nil, huma.Error500InternalServerError("failed to renew OIDC session assurance")
		}
		out.Body.ReauthGrant = completion.ReauthGrant
	case models.OIDCIntentLogin, models.OIDCIntentSignup:
		issued, err := h.issueCompletionSession(ctx, completion)
		if errors.Is(err, errAccountDisabled) {
			return nil, huma.Error400BadRequest(oidcPublicError(err))
		}
		if err != nil {
			return nil, err
		}
		out.Body.Token, out.Body.User = issued.token, issued.response.Body.User
	default:
		return nil, huma.Error400BadRequest(oidcPublicError(identity.ErrInvalidAuthRequest))
	}
	return out, nil
}

type appConnectInput struct {
	Platform string `path:"platform"`
	Body     struct {
		Query string `json:"query" minLength:"1" maxLength:"16384" doc:"Query of the address the network's sign-in returned to"`
	}
}

type appConnectOutput struct {
	Body struct {
		Status       string   `json:"status" enum:"connected,choose,cancelled,failed"`
		AccountIDs   []string `json:"account_ids,omitempty"`
		ConnectionID string   `json:"connection_id,omitempty"`
		Reason       string   `json:"reason,omitempty"`
	}
}

// appCallbackURL is where a channel sign-in of the phone app goes on to, or ""
// for every other callback.
func (h *OAuthHandler) appCallbackURL(ctx context.Context, input *OAuthCallbackInput) string {
	if input.State == "" || h.oauthStates == nil {
		return ""
	}
	payload, err := h.oauthStates.Peek(ctx, input.State)
	if err != nil || !payload.App {
		return ""
	}
	query := url.Values{}
	for name, value := range map[string]string{
		"code": input.Code, "state": input.State, "error": input.Error, "error_description": input.ErrorDescription,
		"connect_link_id": input.ConnectLinkID, "status": input.ConnectStatus,
	} {
		if value != "" {
			query.Set(name, value)
		}
	}
	return identity.AppScheme + "://connected?" + query.Encode()
}

// AppCallback finishes a channel sign-in with the app's own session. The state
// still belongs to the person who started it.
func (h *OAuthHandler) AppCallback(api huma.API) {
	huma.Register(api, huma.Operation{
		OperationID: "app-oauth-callback",
		Method:      http.MethodPost,
		Path:        "/accounts/{platform}/app-callback",
		Summary:     "Finish connecting a channel from the phone app",
		Tags:        []string{tagAccounts},
		Hidden:      true,
		Middlewares: huma.Middlewares{middleware.AuthMiddleware(api, h.auth)},
		Errors:      []int{400, 401},
	}, func(ctx context.Context, input *appConnectInput) (*appConnectOutput, error) {
		query, err := url.ParseQuery(strings.TrimPrefix(input.Body.Query, "?"))
		if err != nil {
			return nil, huma.Error400BadRequest("invalid callback query")
		}
		resp, err := h.handleOAuthCallback(ctx, &OAuthCallbackInput{
			Platform: input.Platform, Code: query.Get("code"), State: query.Get("state"),
			Error: query.Get("error"), ErrorDescription: query.Get("error_description"),
			ConnectLinkID: query.Get("connect_link_id"), ConnectStatus: query.Get("status"),
		})
		if err != nil {
			return nil, err
		}
		capture := &locationCapture{}
		resp.Body(capture)
		out := &appConnectOutput{}
		out.Body.Status = "failed"
		accounts := connectLocationParam(capture.location, "new_channels")
		switch {
		case accounts != "":
			out.Body.Status, out.Body.AccountIDs = "connected", strings.Split(accounts, ",")
		case connectLocationParam(capture.location, "status") == "selection_required":
			out.Body.Status, out.Body.ConnectionID = "choose", connectLocationParam(capture.location, "connection_id")
		case connectLocationParam(capture.location, "oauth_status") == "cancelled":
			out.Body.Status = "cancelled"
		default:
			out.Body.Reason = connectLocationParam(capture.location, "oauth_reason")
		}
		return out, nil
	})
}
