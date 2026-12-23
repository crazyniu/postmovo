package postmovoplans

import (
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/testdb"
)

func TestParallelAPIRequestsStopAtTheLimit(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	db := testdb.New(t)
	now := time.Date(2026, 12, 23, 13, 10, 0, 0, time.UTC)
	_, err := db.NewInsert().Model(&models.User{ID: "parallel-user", Email: "parallel@example.test", CreatedAt: now}).Exec(ctx)
	require.NoError(t, err)
	_, err = db.NewInsert().Model(&models.APIUsageBucket{
		UserID: "parallel-user", Bucket: now.Truncate(usageBucketSpan), Requests: 149,
	}).Exec(ctx)
	require.NoError(t, err)
	service := NewService(db)
	service.now = func() time.Time { return now }

	const calls = 20
	start := make(chan struct{})
	outcomes := make(chan error, calls)
	var wg sync.WaitGroup
	for range calls {
		wg.Go(func() {
			<-start
			outcomes <- service.RecordAPIRequest(ctx, "parallel-user")
		})
	}
	close(start)
	wg.Wait()
	close(outcomes)
	accepted := 0
	for err := range outcomes {
		if err == nil {
			accepted++
			continue
		}
		var limited *RateLimitError
		require.ErrorAs(t, err, &limited)
	}
	require.Equal(t, 1, accepted)
	used, err := service.APIUsage(ctx, "parallel-user")
	require.NoError(t, err)
	require.EqualValues(t, 150, used.QuarterHour.Used)
	require.EqualValues(t, 150, used.Day.Used)
	require.EqualValues(t, 150, used.Month.Used)
}

func TestSteadyUseAtThePublishedRateIsNeverRefused(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	db := testdb.New(t)
	now := time.Date(2026, 12, 23, 13, 0, 30, 0, time.UTC)
	_, err := db.NewInsert().Model(&models.User{ID: "steady-user", Email: "steady@example.test", CreatedAt: now}).Exec(ctx)
	require.NoError(t, err)
	service := NewService(db)
	service.now = func() time.Time { return now }
	// 150 requests per 15 minutes is ten a minute.
	for minute := range 40 {
		for range 10 {
			require.NoError(t, service.RecordAPIRequest(ctx, "steady-user"), "minute %d", minute)
		}
		now = now.Add(time.Minute)
	}
}
