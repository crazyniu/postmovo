package models

import (
	"time"

	"github.com/uptrace/bun"
)

// ChannelQueueSetting is PostMovo's per-channel queue setting. A channel
// without one follows its workspace time zone.
type ChannelQueueSetting struct {
	bun.BaseModel `bun:"table:channel_queue_settings"`

	SocialAccountID string    `bun:"social_account_id,pk"`
	Timezone        string    `bun:"timezone,notnull"`
	UpdatedAt       time.Time `bun:"updated_at,notnull,default:current_timestamp"`
}

// ChannelQueuePause marks a channel whose queue is paused, as Buffer's
// "Pause queue": its scheduled posts wait until the queue resumes.
type ChannelQueuePause struct {
	bun.BaseModel `bun:"table:channel_queue_pauses"`

	SocialAccountID string    `bun:"social_account_id,pk"`
	WorkspaceID     string    `bun:"workspace_id,notnull"`
	PausedByID      string    `bun:"paused_by_id,notnull"`
	PausedAt        time.Time `bun:"paused_at,notnull,default:current_timestamp"`
}
