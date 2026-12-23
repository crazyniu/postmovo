package postmovoplans

import (
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/testdb"
)

func TestAPIUsageCountsIntersectingOldestBucket(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	db := testdb.New(t)
	s := NewService(db)
	now := time.Date(2026, 12, 23, 13, 19, 59, 0, time.UTC)
	s.now = func() time.Time { return now }
	_, err := db.NewInsert().Model(&models.User{ID: "boundary-user", Email: "boundary@example.test", CreatedAt: now}).Exec(ctx)
	require.NoError(t, err)
	for _, row := range []models.APIUsageBucket{
		{UserID: "boundary-user", Bucket: now.Add(-usageQuarter).Truncate(usageBucketSpan), Requests: 150},
		{UserID: "boundary-user", Bucket: now.Add(-usageDay).Truncate(usageBucketSpan), Requests: 50},
		{UserID: "boundary-user", Bucket: now.AddDate(0, 0, -usageMonthDays).Truncate(usageBucketSpan), Requests: 100},
	} {
		_, err := db.NewInsert().Model(&row).Exec(ctx)
		require.NoError(t, err)
	}
	used, err := s.APIUsage(ctx, "boundary-user")
	require.NoError(t, err)
	require.EqualValues(t, 150, used.QuarterHour.Used)
	require.EqualValues(t, 200, used.Day.Used)
	require.EqualValues(t, 300, used.Month.Used)
	var limited *RateLimitError
	require.ErrorAs(t, s.RecordAPIRequest(ctx, "boundary-user"), &limited)
	now = now.Add(time.Second)
	require.NoError(t, s.RecordAPIRequest(ctx, "boundary-user"))
	used, err = s.APIUsage(ctx, "boundary-user")
	require.NoError(t, err)
	require.EqualValues(t, 1, used.QuarterHour.Used)
	require.EqualValues(t, 151, used.Day.Used)
	require.EqualValues(t, 201, used.Month.Used)
}

func TestAPIRequestAdmissionIsAtomicAcrossServiceInstances(t *testing.T) {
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
	first, second := NewService(db), NewService(db)
	first.now = func() time.Time { return now }
	second.now = first.now

	const calls = 20
	start := make(chan struct{})
	outcomes := make(chan error, calls)
	var wg sync.WaitGroup
	for i := range calls {
		s := first
		if i%2 == 1 {
			s = second
		}
		wg.Go(func() {
			<-start
			outcomes <- s.RecordAPIRequest(ctx, "parallel-user")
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
	used, err := second.APIUsage(ctx, "parallel-user")
	require.NoError(t, err)
	require.EqualValues(t, 150, used.QuarterHour.Used)
	require.EqualValues(t, 150, used.Day.Used)
	require.EqualValues(t, 150, used.Month.Used)
}
