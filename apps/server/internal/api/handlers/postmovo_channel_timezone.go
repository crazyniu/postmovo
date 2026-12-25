package handlers

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/uptrace/bun"

	"github.com/openpost/backend/internal/api/middleware"
	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/workspaceaccess"
)

// PostMovo, as Buffer: each channel can keep its queue in its own time zone.
// Slot hours are wall-clock times, so a channel's slots (its own, or the
// workspace default slots it falls back to) are read in that zone. Without a
// zone of its own, a channel follows the workspace time zone.

// channelLocation returns the channel's own queue time zone, or fallback.
func channelLocation(ctx context.Context, db bun.IDB, socialAccountID string, fallback *time.Location) (*time.Location, error) {
	if socialAccountID == "" {
		return fallback, nil
	}
	var setting models.ChannelQueueSetting
	err := db.NewSelect().Model(&setting).Where("social_account_id = ?", socialAccountID).Scan(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return fallback, nil
	}
	if err != nil {
		return nil, err
	}
	loc, err := time.LoadLocation(setting.Timezone)
	if err != nil {
		return fallback, nil
	}
	return loc, nil
}

// ChannelQueueSettings is one channel's queue settings.
type ChannelQueueSettings struct {
	SocialAccountID   string `json:"social_account_id" doc:"Channel"`
	Timezone          string `json:"timezone" doc:"The channel's own IANA time zone; empty when it follows the workspace"`
	WorkspaceTimezone string `json:"workspace_timezone" doc:"The workspace time zone"`
	EffectiveTimezone string `json:"effective_timezone" doc:"The time zone the channel's posting slots are read in"`
}

type GetChannelQueueSettingsInput struct {
	WorkspaceID     string `query:"workspace_id" required:"true" doc:"Workspace ID"`
	SocialAccountID string `query:"social_account_id" required:"true" doc:"Channel"`
}

type UpdateChannelQueueSettingsInput struct {
	Body struct {
		WorkspaceID     string `json:"workspace_id" doc:"Workspace ID"`
		SocialAccountID string `json:"social_account_id" doc:"Channel"`
		Timezone        string `json:"timezone" doc:"IANA time zone, such as Asia/Tokyo; empty to follow the workspace time zone"`
	}
}

type ChannelQueueSettingsOutput struct {
	Body ChannelQueueSettings
}

// RegisterChannelQueueSettings adds the per-channel queue settings routes.
func (h *PostingScheduleHandler) RegisterChannelQueueSettings(api huma.API) {
	huma.Register(api, huma.Operation{
		OperationID: "get-channel-queue-settings",
		Method:      http.MethodGet,
		Path:        "/posting-schedules/channel-settings",
		Summary:     "Get a channel's queue settings",
		Description: "Returns the time zone a channel's posting slots are read in.",
		Tags:        []string{tagPostingSchedules},
		Middlewares: huma.Middlewares{middleware.AuthMiddleware(api, h.auth)},
		Errors:      []int{400, 403},
	}, h.getChannelQueueSettings)

	huma.Register(api, huma.Operation{
		OperationID: "update-channel-queue-settings",
		Method:      http.MethodPatch,
		Path:        "/posting-schedules/channel-settings",
		Summary:     "Set a channel's queue time zone",
		Description: "Sets the time zone a channel's posting slots are read in. Slot times keep their hours. An empty time zone makes the channel follow the workspace again.",
		Tags:        []string{tagPostingSchedules},
		Middlewares: huma.Middlewares{middleware.AuthMiddleware(api, h.auth)},
		Errors:      []int{400, 403},
	}, func(ctx context.Context, input *UpdateChannelQueueSettingsInput) (*ChannelQueueSettingsOutput, error) {
		userID := middleware.GetUserID(ctx)
		body := input.Body
		if err := requireWorkspaceLevel(ctx, h.db, body.WorkspaceID, userID, workspaceaccess.LevelAdminister); err != nil {
			return nil, err
		}
		if err := requireQueueChannel(ctx, h.db, body.WorkspaceID, body.SocialAccountID); err != nil {
			return nil, err
		}
		zone := strings.TrimSpace(body.Timezone)
		if err := saveChannelTimezone(ctx, h.db, body.SocialAccountID, zone); err != nil {
			return nil, err
		}
		return h.channelQueueSettings(ctx, body.WorkspaceID, body.SocialAccountID)
	})
}

func (h *PostingScheduleHandler) getChannelQueueSettings(ctx context.Context, input *GetChannelQueueSettingsInput) (*ChannelQueueSettingsOutput, error) {
	userID := middleware.GetUserID(ctx)
	if err := requireWorkspaceLevel(ctx, h.db, input.WorkspaceID, userID, workspaceaccess.LevelRead); err != nil {
		return nil, err
	}
	return h.channelQueueSettings(ctx, input.WorkspaceID, input.SocialAccountID)
}

func requireQueueChannel(ctx context.Context, db bun.IDB, workspaceID, socialAccountID string) error {
	if socialAccountID == "" {
		return huma.Error400BadRequest("social_account_id is required")
	}
	return requireScheduleChannel(ctx, db, workspaceID, socialAccountID)
}

func saveChannelTimezone(ctx context.Context, db bun.IDB, socialAccountID, zone string) error {
	if zone == "" {
		if _, err := db.NewDelete().Model((*models.ChannelQueueSetting)(nil)).Where("social_account_id = ?", socialAccountID).Exec(ctx); err != nil {
			return huma.Error500InternalServerError("failed to save the channel time zone")
		}
		return nil
	}
	if _, err := time.LoadLocation(zone); err != nil || zone == "Local" {
		return huma.Error400BadRequest("timezone must be an IANA time zone, such as Asia/Tokyo")
	}
	setting := models.ChannelQueueSetting{SocialAccountID: socialAccountID, Timezone: zone, UpdatedAt: time.Now().UTC()}
	if _, err := db.NewInsert().Model(&setting).
		On("CONFLICT (social_account_id) DO UPDATE").
		Set("timezone = EXCLUDED.timezone, updated_at = EXCLUDED.updated_at").
		Exec(ctx); err != nil {
		return huma.Error500InternalServerError("failed to save the channel time zone")
	}
	return nil
}

func (h *PostingScheduleHandler) channelQueueSettings(ctx context.Context, workspaceID, socialAccountID string) (*ChannelQueueSettingsOutput, error) {
	if err := requireQueueChannel(ctx, h.db, workspaceID, socialAccountID); err != nil {
		return nil, err
	}
	var workspace models.Workspace
	if err := h.db.NewSelect().Model(&workspace).Where("id = ?", workspaceID).Scan(ctx); err != nil {
		return nil, huma.Error500InternalServerError("failed to load workspace")
	}
	var setting models.ChannelQueueSetting
	err := h.db.NewSelect().Model(&setting).Where("social_account_id = ?", socialAccountID).Scan(ctx)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, huma.Error500InternalServerError("failed to load the channel time zone")
	}
	out := &ChannelQueueSettingsOutput{Body: ChannelQueueSettings{
		SocialAccountID:   socialAccountID,
		Timezone:          setting.Timezone,
		WorkspaceTimezone: workspace.Timezone,
		EffectiveTimezone: workspace.Timezone,
	}}
	if setting.Timezone != "" {
		out.Body.EffectiveTimezone = setting.Timezone
	}
	return out, nil
}
