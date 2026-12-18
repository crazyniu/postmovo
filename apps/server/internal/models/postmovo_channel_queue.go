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
