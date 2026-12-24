package engagement

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestEverySweepReadsFreshComments(t *testing.T) {
	sweep := time.Date(2026, 12, 24, 7, 28, 33, 0, time.UTC)
	collected := sweep.Add(700 * time.Millisecond)
	following := sweep.Add(sweepInterval)

	fresh := collected.Add(engagementCadence(sweep.Add(-time.Hour), collected, false))
	require.True(t, notDue("ok", fresh, sweep.Add(time.Minute)))
	require.False(t, notDue("ok", fresh, following))

	older := collected.Add(engagementCadence(sweep.Add(-48*time.Hour), collected, false))
	require.True(t, notDue("ok", older, following))
	require.False(t, notDue("ok", older, sweep.Add(30*time.Minute)))

	require.True(t, notDue("rate_limited", collected.Add(sweepInterval), following))
	require.False(t, notDue("ok", time.Time{}, sweep))
}
