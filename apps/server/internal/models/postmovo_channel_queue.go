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

// ChannelPostingGoal is a channel's weekly posting goal, as Buffer's: how many
// posts it should send each week.
type ChannelPostingGoal struct {
	bun.BaseModel `bun:"table:channel_posting_goals"`

	SocialAccountID string    `bun:"social_account_id,pk"`
	WorkspaceID     string    `bun:"workspace_id,notnull"`
	WeeklyPosts     int       `bun:"weekly_posts,notnull"`
	UpdatedByID     string    `bun:"updated_by_id,notnull"`
	UpdatedAt       time.Time `bun:"updated_at,notnull,default:current_timestamp"`
}

// ChannelPosition is where a channel sits in its workspace's channel list,
// as dragged into place in the sidebar.
type ChannelPosition struct {
	bun.BaseModel `bun:"table:channel_positions"`

	SocialAccountID string `bun:"social_account_id,pk"`
	WorkspaceID     string `bun:"workspace_id,notnull"`
	Position        int    `bun:"position,notnull"`
}
