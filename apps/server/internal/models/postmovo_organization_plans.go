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
	// BillingEmail is where invoices go; empty means the organization owner's.
	BillingEmail string    `bun:"billing_email,notnull,default:''"`
	UpdatedAt    time.Time `bun:"updated_at,notnull,default:current_timestamp"`
}

// APIUsageBucket counts the API requests a person's keys and AI connections
// made in one five-minute span.
type APIUsageBucket struct {
	bun.BaseModel `bun:"table:api_usage_buckets"`

	UserID   string    `bun:"user_id,pk"`
	Bucket   time.Time `bun:"bucket,pk"`
	Requests int64     `bun:"requests,notnull,default:0"`
}
