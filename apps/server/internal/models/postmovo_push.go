package models

import (
	"time"

	"github.com/uptrace/bun"
)

// PushDevice is a phone that gets a person's notifications as pushes
// (PostMovo). It lasts as long as the session it signed in with.
type PushDevice struct {
	bun.BaseModel `bun:"table:push_devices"`

	ID             string    `bun:",pk"`
	UserID         string    `bun:"user_id,notnull"`
	SessionID      string    `bun:"session_id,notnull"`
	InstallationID string    `bun:"installation_id,notnull"`
	Platform       string    `bun:",notnull"`
	Language       string    `bun:",notnull"`
	AppVersion     string    `bun:"app_version,notnull"`
	CreatedAt      time.Time `bun:",nullzero,notnull,default:current_timestamp"`
	UpdatedAt      time.Time `bun:",nullzero,notnull,default:current_timestamp"`
}

// How a destination goes out (PostMovo). A reminder destination is posted by
// the person: PostMovo reminds them and never sends it.
const (
	DeliveryAutomatic = "automatic"
	DeliveryReminder  = "reminder"
)

// ByPerson reports whether the person posts this destination themselves.
func (r *Rendition) ByPerson() bool { return r.DeliveryMode == DeliveryReminder }
