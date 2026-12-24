package handlers

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/openpost/backend/internal/api/middleware"
	"github.com/openpost/backend/internal/services/notifications"
)

// PostMovo: the phone app asks whether this server sends pushes before it asks
// the person, and registers the phone of the signed-in session.

type pushStateOutput struct {
	Body struct {
		Available bool `json:"available"`
	}
}

type savePushDeviceInput struct {
	Body struct {
		InstallationID string `json:"installation_id" minLength:"16" maxLength:"64" doc:"Firebase installation ID"`
		Platform       string `json:"platform" enum:"android,ios"`
		Language       string `json:"language" minLength:"2" maxLength:"35"`
		AppVersion     string `json:"app_version" maxLength:"40"`
	}
}

func (h *NotificationHandler) registerPushRoutes(api huma.API) {
	auth := huma.Middlewares{middleware.AuthMiddleware(api, h.auth)}
	huma.Register(api, huma.Operation{
		OperationID: "get-push-state", Method: http.MethodGet, Path: "/notifications/push",
		Summary: "Whether this server sends pushes", Hidden: true,
		Tags: []string{tagNotifications}, Middlewares: auth,
	}, func(context.Context, *struct{}) (*pushStateOutput, error) {
		out := &pushStateOutput{}
		out.Body.Available = h.service.PushAvailable()
		return out, nil
	})
	huma.Register(api, huma.Operation{
		OperationID: "save-push-device", Method: http.MethodPut, Path: "/notifications/push/device",
		Summary: "Send this person's notifications to the phone they signed in on", Hidden: true,
		Tags: []string{tagNotifications}, Middlewares: auth, Errors: []int{400, 409},
	}, func(ctx context.Context, input *savePushDeviceInput) (*struct{}, error) {
		sessionID := middleware.GetSessionID(ctx)
		if sessionID == "" {
			return nil, huma.Error400BadRequest("only a signed-in phone can get pushes")
		}
		if !h.service.PushAvailable() {
			return nil, huma.Error409Conflict("this server does not send pushes")
		}
		if err := h.service.SavePushDevice(ctx, notifications.PushDeviceInput{
			UserID: middleware.GetUserID(ctx), SessionID: sessionID, InstallationID: input.Body.InstallationID,
			Platform: input.Body.Platform, Language: input.Body.Language, AppVersion: input.Body.AppVersion,
		}); err != nil {
			return nil, huma.Error500InternalServerError("failed to save the phone")
		}
		return nil, nil
	})
	huma.Register(api, huma.Operation{
		OperationID: "remove-push-device", Method: http.MethodDelete, Path: "/notifications/push/device",
		Summary: "Stop pushes to the phone of this session", Hidden: true,
		Tags: []string{tagNotifications}, Middlewares: auth,
	}, func(ctx context.Context, _ *struct{}) (*struct{}, error) {
		if err := h.service.RemovePushDevice(ctx, middleware.GetSessionID(ctx)); err != nil {
			return nil, huma.Error500InternalServerError("failed to remove the phone")
		}
		return nil, nil
	})
}
