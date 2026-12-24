package models

import (
	"time"

	"github.com/uptrace/bun"
)

// YouTubeUploadApproval is one version of one channel's video that a person
// approved (PostMovo, package youtubepolicy). A video that a program planned
// goes out only with one.
type YouTubeUploadApproval struct {
	bun.BaseModel `bun:"table:youtube_upload_approvals"`

	PublicationID   string    `bun:"publication_id,pk"`
	SocialAccountID string    `bun:"social_account_id,pk"`
	ContentHash     string    `bun:"content_hash,pk"`
	MediaHash       string    `bun:"media_hash,pk"`
	SettingsHash    string    `bun:"settings_hash,pk"`
	ApprovedByID    string    `bun:"approved_by_id,notnull"`
	ApprovedAt      time.Time `bun:"approved_at,notnull"`
}
