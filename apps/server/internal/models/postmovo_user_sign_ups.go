package models

import (
	"time"

	"github.com/uptrace/bun"
)

// UserSignUp is where an account came from, written once when it is made.
type UserSignUp struct {
	bun.BaseModel `bun:"table:user_sign_ups"`

	UserID  string `bun:"user_id,pk"`
	Surface string `bun:"surface,notnull"`
	Method  string `bun:"method,notnull"`
	// Source is nil when nobody could tell, and empty when the person came directly.
	Source      *string   `bun:"source"`
	Medium      string    `bun:"medium,notnull"`
	Campaign    string    `bun:"campaign,notnull"`
	LandingPage string    `bun:"landing_page,notnull"`
	Country     string    `bun:"country,notnull"`
	CreatedAt   time.Time `bun:"created_at,notnull"`
}
