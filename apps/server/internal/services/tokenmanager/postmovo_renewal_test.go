package tokenmanager

import (
	"testing"
	"time"

	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/platform"
	"github.com/openpost/backend/internal/services/crypto"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/bun"
)

func pendingRenewal(t *testing.T, db *bun.DB) time.Time {
	t.Helper()
	var jobs []models.Job
	require.NoError(t, db.NewSelect().Model(&jobs).Where("type = ? AND status = ?", "refresh_token", "pending").Scan(t.Context()))
	require.Len(t, jobs, 1)
	return jobs[0].RunAt
}

func TestTokensThatEndForGoodAreRenewedDaysAhead(t *testing.T) {
	t.Parallel()
	db := newGrantTestDB(t)
	seedSharedGrant(t, db, crypto.NewTokenEncryptor("grant-concurrency-secret"))
	expires := time.Now().UTC().Add(60 * 24 * time.Hour)
	for provider, lead := range map[string]time.Duration{
		"instagram": earlyRenewal,
		"threads":   earlyRenewal,
		// A refresh token renews these after their end too.
		"linkedin": refreshLeadTime,
	} {
		_, err := db.NewUpdate().Model((*models.OAuthGrant)(nil)).Set("provider = ?", provider).Where("id = ?", "grant-shared").Exec(t.Context())
		require.NoError(t, err)
		require.NoError(t, ScheduleGrantRefreshJob(t.Context(), db, "grant-shared", expires))
		require.WithinDuration(t, expires.Add(-lead), pendingRenewal(t, db), time.Second, provider)
	}
	_, err := db.NewUpdate().Model((*models.OAuthGrant)(nil)).Set("provider = ?", "threads").Where("id = ?", "grant-shared").Exec(t.Context())
	require.NoError(t, err)
	soon := time.Now().UTC().Add(3 * 24 * time.Hour)
	require.NoError(t, ScheduleGrantRefreshJob(t.Context(), db, "grant-shared", soon))
	require.WithinDuration(t, soon.Add(-refreshLeadTime), pendingRenewal(t, db), time.Second)
}

func TestAnOutageDoesNotEndTheRenewals(t *testing.T) {
	t.Parallel()
	db := newGrantTestDB(t)
	encryptor := crypto.NewTokenEncryptor("grant-concurrency-secret")
	seedSharedGrant(t, db, encryptor)
	manager := NewTokenManager(db, encryptor)
	network := &stubAdapter{
		capability: platform.RefreshCapability{Supported: true, CredentialSource: platform.RefreshCredentialRefreshToken},
		refreshErr: &platform.HTTPError{StatusCode: 503},
	}
	manager.SetProvider("linkedin", network)
	for over, wait := range map[time.Duration]time.Duration{-time.Minute: time.Hour, 10 * 24 * time.Hour: 5 * 24 * time.Hour} {
		_, err := db.NewUpdate().Model((*models.OAuthGrant)(nil)).Set("access_token_expires_at = ?", time.Now().UTC().Add(-over)).Where("id = ?", "grant-shared").Exec(t.Context())
		require.NoError(t, err)
		_, err = manager.ForceRefreshGrant(t.Context(), "grant-shared")
		require.Error(t, err)
		require.WithinDuration(t, time.Now().Add(wait), pendingRenewal(t, db), time.Minute)
	}

	network.refreshErr, network.tokenResp = nil, &platform.TokenResult{AccessToken: "access-v2", RefreshToken: "refresh-v2", ExpiresIn: 86400}
	_, err := manager.ForceRefreshGrant(t.Context(), "grant-shared")
	require.NoError(t, err)
	require.WithinDuration(t, time.Now().Add(24*time.Hour), pendingRenewal(t, db), time.Hour, "the renewal that worked replaces the planned round")

	network.refreshErr = &platform.HTTPError{StatusCode: 400, Code: "invalid_grant"}
	_, err = db.NewDelete().Model((*models.Job)(nil)).Where("type = ?", "refresh_token").Exec(t.Context())
	require.NoError(t, err)
	_, err = manager.ForceRefreshGrant(t.Context(), "grant-shared")
	require.Error(t, err)
	left, err := db.NewSelect().Model((*models.Job)(nil)).Where("type = ?", "refresh_token").Count(t.Context())
	require.NoError(t, err)
	require.Zero(t, left, "a clear refusal needs a new connection, not another round")
}
