package models

import (
	"time"

	"github.com/uptrace/bun"
)

// ReferralCode is the code in a person's Refer a Friend link.
type ReferralCode struct {
	bun.BaseModel `bun:"table:referral_codes"`

	UserID    string    `bun:"user_id,pk"`
	Code      string    `bun:"code,notnull"`
	CreatedAt time.Time `bun:"created_at,nullzero,notnull,default:current_timestamp"`
}

// Referral records that a new account signed up through someone's link.
type Referral struct {
	bun.BaseModel `bun:"table:referrals"`

	ReferredUserID string    `bun:"referred_user_id,pk"`
	ReferrerUserID string    `bun:"referrer_user_id,notnull"`
	CreatedAt      time.Time `bun:"created_at,nullzero,notnull,default:current_timestamp"`
}
