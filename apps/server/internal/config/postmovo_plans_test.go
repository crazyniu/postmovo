package config

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestTheFreePlanEndsAtAMomentOrNever(t *testing.T) {
	cfg := Load()
	require.False(t, cfg.PostmovoPlans)
	require.True(t, cfg.PostmovoFreePlanEnds.IsZero())
	require.NoError(t, cfg.validateSecurityRuntime())

	t.Setenv(PostmovoPlansEnv, "on")
	t.Setenv(PostmovoFreePlanEndsEnv, " 2027-01-15T08:00:00+08:00 ")
	cfg = Load()
	require.True(t, cfg.PostmovoPlans)
	require.Equal(t, time.Date(2027, 1, 15, 0, 0, 0, 0, time.UTC), cfg.PostmovoFreePlanEnds)

	// A mistyped date must not quietly give the Free plan to everybody.
	t.Setenv(PostmovoFreePlanEndsEnv, "2027-01-15")
	require.EqualError(t, Load().validateSecurityRuntime(), "POSTMOVO_FREE_PLAN_ENDS must be a time such as 2027-01-15T00:00:00Z")
}
