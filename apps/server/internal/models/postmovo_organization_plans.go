package models

import (
	"time"

	"github.com/uptrace/bun"
)

// OrganizationPlan is an organization's PostMovo plan and trial. No row is
// the Free plan with the trial unclaimed.
type OrganizationPlan struct {
	bun.BaseModel `bun:"table:organization_plans"`

	OrganizationID string    `bun:"organization_id,pk"`
	Plan           string    `bun:"plan,notnull,default:'free'"`
	Channels       int       `bun:"channels,notnull,default:0"`
	BillingCycle   string    `bun:"billing_cycle,notnull,default:'monthly'"`
	TrialStartedAt time.Time `bun:"trial_started_at,nullzero"`
	TrialEndsAt    time.Time `bun:"trial_ends_at,nullzero"`
	UpdatedAt      time.Time `bun:"updated_at,notnull,default:current_timestamp"`
}
