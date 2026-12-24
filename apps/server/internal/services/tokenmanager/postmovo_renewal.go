package tokenmanager

import (
	"context"
	"log"
	"time"

	"github.com/openpost/backend/internal/models"
	"github.com/uptrace/bun"
)

// Instagram and Threads renew a token only while it is valid, so an outage in
// its last minutes would cost the channel. Theirs are renewed days ahead.
const earlyRenewal = 7 * 24 * time.Hour

var renewedWhileValid = []string{"instagram", "threads"}

func renewalTime(ctx context.Context, db bun.IDB, target refreshJobPayload, expiresAt time.Time) (time.Time, error) {
	now := time.Now().UTC()
	runAt := expiresAt.Add(-refreshLeadTime)
	if early := expiresAt.Add(-earlyRenewal); early.After(now) {
		renewEarly, err := db.NewSelect().Model((*models.OAuthGrant)(nil)).
			Where("id = ? AND provider IN (?)", target.GrantID, bun.List(renewedWhileValid)).
			Exists(ctx)
		if err != nil {
			return time.Time{}, err
		}
		if renewEarly {
			runAt = early
		}
	}
	if runAt.Before(now) {
		return now, nil
	}
	return runAt, nil
}

// renewLater plans another round of tries after a network gave no answer: an
// outage longer than one round must not end the renewals. The longer the token
// is over, the rarer the rounds.
func (tm *TokenManager) renewLater(ctx context.Context, grant *models.OAuthGrant) {
	now := time.Now().UTC()
	wait := max(time.Hour, now.Sub(grant.AccessTokenExpiresAt)/2)
	if err := enqueueRefreshJob(ctx, tm.db, refreshJobPayload{GrantID: grant.ID}, now.Add(wait)); err != nil {
		log.Printf("[TokenManager] Failed to schedule another refresh of grant %s: %v", grant.ID, err)
	}
}
