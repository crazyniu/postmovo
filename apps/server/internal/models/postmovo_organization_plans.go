package models

import (
	"time"

	"github.com/uptrace/bun"
)

// OrganizationPlan is an organization's PostMovo plan and trial. No row is an
// organization that pays for no plan and had no trial.
type OrganizationPlan struct {
	bun.BaseModel `bun:"table:organization_plans"`

	OrganizationID string `bun:"organization_id,pk"`
	Plan           string `bun:"plan,notnull,default:'free'"`
	// Channels is how many channels an administrator granted beside the plan's
	// own; the larger number counts.
	Channels       int       `bun:"channels,notnull,default:0"`
	BillingCycle   string    `bun:"billing_cycle,notnull,default:'monthly'"`
	TrialStartedAt time.Time `bun:"trial_started_at,nullzero"`
	TrialEndsAt    time.Time `bun:"trial_ends_at,nullzero"`
	// BillingEmail is where invoices go; empty means the organization owner's.
	BillingEmail string    `bun:"billing_email,notnull,default:''"`
	UpdatedAt    time.Time `bun:"updated_at,notnull,default:current_timestamp"`

	// The latest snapshot of the subscription that pays for the plan, and the
	// store that collects for it.
	SubscriptionStore     string    `bun:"subscription_store,notnull,default:''"`
	StoreSubscriptionID   string    `bun:"store_subscription_id,notnull,default:''"`
	PaddleCustomerID      string    `bun:"paddle_customer_id,notnull,default:''"`
	PaddleSubscriptionID  string    `bun:"paddle_subscription_id,notnull,default:''"`
	SubscriptionStatus    string    `bun:"subscription_status,notnull,default:''"`
	SubscriptionUpdatedAt time.Time `bun:"subscription_updated_at,nullzero"`
	RenewsAt              time.Time `bun:"renews_at,nullzero"`
	// EndsAt is set while a cancellation waits for the end of the period.
	EndsAt time.Time `bun:"ends_at,nullzero"`
	// CardTrialEndsAt is when the free trial of a subscription ends or ended,
	// zero for one that was paid from the start. TrialStartedAt cannot tell
	// them apart: it only says that the trial is used up.
	CardTrialEndsAt time.Time `bun:"card_trial_ends_at,nullzero"`
}

// EndedPlan is an organization that had a plan and has none now.
type EndedPlan struct {
	bun.BaseModel `bun:"table:ended_plans"`

	OrganizationID string    `bun:"organization_id,pk"`
	EndedAt        time.Time `bun:"ended_at,notnull"`
	// MediaDeleteAt is the day the mail about it names, zero before that mail.
	MediaDeleteAt time.Time `bun:"media_delete_at,nullzero"`
	// NoticeSentAt is when that mail was seen to be out, zero until then.
	NoticeSentAt   time.Time `bun:"notice_sent_at,nullzero"`
	MediaDeletedAt time.Time `bun:"media_deleted_at,nullzero"`
}

// XPostUse is a post on X that counts in the organization's plan. The operation
// is the provider write that makes the post, so a repeated one counts once.
type XPostUse struct {
	bun.BaseModel `bun:"table:x_post_uses"`

	OperationID    string    `bun:"operation_id,pk"`
	OrganizationID string    `bun:"organization_id,notnull"`
	WithLink       bool      `bun:"with_link,notnull"`
	CreatedAt      time.Time `bun:"created_at,notnull"`
}

// XLinkPack is a number of X posts with a link the organization paid for.
type XLinkPack struct {
	bun.BaseModel `bun:"table:x_link_packs"`

	// TransactionID is the payment at Paddle.
	TransactionID  string    `bun:"transaction_id,pk"`
	OrganizationID string    `bun:"organization_id,notnull"`
	Posts          int64     `bun:"posts,notnull"`
	CreatedAt      time.Time `bun:"created_at,notnull"`
}

// XReplyRead is how many new replies were read from X for an organization in a
// day (UTC).
type XReplyRead struct {
	bun.BaseModel `bun:"table:x_reply_reads"`

	OrganizationID string    `bun:"organization_id,pk"`
	Day            time.Time `bun:"day,pk,type:date"`
	Replies        int64     `bun:"replies,notnull"`
}

// APIUsageBucket counts the API requests a person's keys and AI connections
// made in one five-minute span.
type APIUsageBucket struct {
	bun.BaseModel `bun:"table:api_usage_buckets"`

	UserID   string    `bun:"user_id,pk"`
	Bucket   time.Time `bun:"bucket,pk"`
	Requests int64     `bun:"requests,notnull,default:0"`
}
