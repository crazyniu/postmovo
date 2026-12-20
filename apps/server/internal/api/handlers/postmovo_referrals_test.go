package handlers

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/entitlements"
)

func TestReferralCodeAndClaim(t *testing.T) {
	t.Parallel()
	authenticator := workspaceTestAuthenticator{
		"web-token":    {UserID: "user-1", Email: "user@example.com"},
		"friend-token": {UserID: "friend-1", Email: "friend@example.com"},
		"second-token": {UserID: "second-1", Email: "second@example.com"},
		"old-token":    {UserID: "old-1", Email: "old@example.com"},
	}
	srv := newWorkspaceTestServerWithAuthenticator(t, entitlements.NewSelfHostedService(), authenticator)
	seedWorkspaceUserAndMember(t, srv.db, "user-1", "user@example.com", models.WorkspaceRoleAdmin)
	ctx := t.Context()
	now := time.Now().UTC()
	for id, created := range map[string]time.Time{
		"friend-1": now,
		"second-1": now,
		"old-1":    now.Add(-referralClaimWindow - time.Hour),
	} {
		_, err := srv.db.NewInsert().Model(&models.User{ID: id, Email: id + "@example.com", PasswordHash: "hash", CreatedAt: created}).Exec(ctx)
		require.NoError(t, err)
	}
	NewReferralsHandler(srv.db, authenticator).RegisterRoutes(srv.api)

	referral := func(token string) (string, int64) {
		t.Helper()
		rec := srv.getJSON(t, "/api/v1/referrals", token)
		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		var out struct {
			Code   string
			Joined int64
		}
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &out))
		return out.Code, out.Joined
	}
	claim := func(code, token string) int {
		t.Helper()
		return srv.postJSON(t, "/api/v1/referrals/claim", map[string]any{"code": code}, token).Code
	}

	code, joined := referral("web-token")
	require.Len(t, code, referralCodeLength)
	require.Zero(t, joined)
	again, _ := referral("web-token")
	require.Equal(t, code, again, "a person keeps one code")
	friendCode, _ := referral("friend-token")
	require.NotEqual(t, code, friendCode)

	require.Equal(t, http.StatusNotFound, claim("nocode99", "friend-token"))
	require.Equal(t, http.StatusConflict, claim(code, "web-token"), "nobody refers themselves")
	require.Equal(t, http.StatusConflict, claim(code, "old-token"), "an old account is not a referral")

	require.Equal(t, http.StatusNoContent, claim(code, "friend-token"))
	// A repeat, or a later link from someone else, leaves the first referral.
	require.Equal(t, http.StatusNoContent, claim(code, "friend-token"))
	secondCode, _ := referral("second-token")
	require.Equal(t, http.StatusNoContent, claim(secondCode, "friend-token"))
	require.Equal(t, http.StatusNoContent, claim("  "+code+" ", "second-token"))

	_, joined = referral("web-token")
	require.EqualValues(t, 2, joined)
	_, joined = referral("second-token")
	require.Zero(t, joined)
}
