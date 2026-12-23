package postmovoplans

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/uptrace/bun"

	"github.com/openpost/backend/internal/models"
)

// API request limits, as Buffer's: per 15 minutes, per 24 hours, and per 30
// days by connected channel up to a cap. They are shared by every API key and
// AI connection a person has.
type apiRequestLimit struct {
	quarterHour, day, monthPerChannel, monthCap int64
}

func apiRequestLimitsFor(plan Plan) apiRequestLimit {
	switch plan {
	case Team:
		return apiRequestLimit{quarterHour: 1500, day: 6000, monthPerChannel: 10000, monthCap: 100000}
	case Essentials:
		return apiRequestLimit{quarterHour: 450, day: 1800, monthPerChannel: 3000, monthCap: 30000}
	default:
		return apiRequestLimit{quarterHour: 150, day: 600, monthPerChannel: 1000, monthCap: 3000}
	}
}

const (
	usageBucketSpan = 5 * time.Minute
	usageQuarter    = 15 * time.Minute
	usageDay        = 24 * time.Hour
	usageMonthDays  = 30
)

// APIWindow is the requests made in a span of time and how many the plan allows.
type APIWindow struct {
	Used  int64
	Limit int64
}

// APIUsage is a person's API use against their plan's limits.
type APIUsage struct {
	Plan            Plan
	QuarterHour     APIWindow
	Day             APIWindow
	Month           APIWindow
	MonthPerChannel int64
	MonthCap        int64
}

// RateLimitError means a person's keys used up a span's requests.
type RateLimitError struct {
	Message    string
	RetryAfter time.Duration
}

func (e *RateLimitError) Error() string { return e.Message }

// RateLimited gives the middleware what the 429 response says.
func (e *RateLimitError) RateLimited() (string, time.Duration) { return e.Message, e.RetryAfter }

// APIUsage reads a person's API use in the last 15 minutes, 24 hours and 30 days.
func (s *Service) APIUsage(ctx context.Context, userID string) (APIUsage, error) {
	return s.apiUsageWithDB(ctx, s.db, userID, s.now())
}

func (s *Service) apiUsageWithDB(ctx context.Context, db bun.IDB, userID string, now time.Time) (APIUsage, error) {
	standing, err := s.standingOfUserWithDB(ctx, db, userID)
	if err != nil {
		return APIUsage{}, err
	}
	channels := 0
	if standing.OrganizationID != "" {
		rows, err := s.channelsWithDB(ctx, db, standing.OrganizationID)
		if err != nil {
			return APIUsage{}, err
		}
		channels = len(rows)
	}
	limits := apiRequestLimitsFor(standing.Plan)
	var sums struct {
		Quarter int64 `bun:"quarter"`
		Day     int64 `bun:"day"`
		Month   int64 `bun:"month"`
	}
	// Count every intersecting bucket. A partial oldest five-minute bucket
	// may conservatively count some earlier requests; excluding it entirely
	// would let users exceed every rolling limit.
	err = db.NewSelect().TableExpr("api_usage_buckets").
		ColumnExpr("COALESCE(SUM(requests) FILTER (WHERE bucket >= ?), 0) AS quarter", now.Add(-usageQuarter).Truncate(usageBucketSpan)).
		ColumnExpr("COALESCE(SUM(requests) FILTER (WHERE bucket >= ?), 0) AS day", now.Add(-usageDay).Truncate(usageBucketSpan)).
		ColumnExpr("COALESCE(SUM(requests), 0) AS month").
		Where("user_id = ? AND bucket >= ?", userID, now.AddDate(0, 0, -usageMonthDays).Truncate(usageBucketSpan)).
		Scan(ctx, &sums)
	if err != nil {
		return APIUsage{}, fmt.Errorf("reading API usage: %w", err)
	}
	return APIUsage{
		Plan:            standing.Plan,
		QuarterHour:     APIWindow{Used: sums.Quarter, Limit: limits.quarterHour},
		Day:             APIWindow{Used: sums.Day, Limit: limits.day},
		Month:           APIWindow{Used: sums.Month, Limit: min(limits.monthCap, limits.monthPerChannel*int64(max(channels, 1)))},
		MonthPerChannel: limits.monthPerChannel,
		MonthCap:        limits.monthCap,
	}, nil
}

// RecordAPIRequest counts one request made with a person's key or AI
// connection. It answers a RateLimitError, and counts nothing, when a span's
// requests are used up.
func (s *Service) RecordAPIRequest(ctx context.Context, userID string) error {
	// A transaction-scoped per-person lock serializes admissions across keys,
	// MCP connections and server processes. Re-reading under that lock avoids
	// stale local counters and also prevents a slow writer overwriting another.
	return s.db.RunInTx(ctx, &sql.TxOptions{}, func(ctx context.Context, tx bun.Tx) error {
		if _, err := tx.ExecContext(ctx, "SELECT pg_advisory_xact_lock(hashtextextended(?, 0))", "postmovo-api-usage:"+userID); err != nil {
			return fmt.Errorf("locking API usage: %w", err)
		}
		now := s.now()
		usage, err := s.apiUsageWithDB(ctx, tx, userID, now)
		if err != nil {
			return err
		}
		if limited := rateLimit(usage); limited != nil {
			return limited
		}
		row := models.APIUsageBucket{UserID: userID, Bucket: now.Truncate(usageBucketSpan), Requests: 1}
		_, err = tx.NewInsert().Model(&row).
			On("CONFLICT (user_id, bucket) DO UPDATE").
			Set("requests = api_usage_bucket.requests + 1").Exec(ctx)
		if err != nil {
			return fmt.Errorf("counting API request: %w", err)
		}
		// The user-and-bucket index bounds expired bucket cleanup.
		if _, err := tx.NewDelete().Model((*models.APIUsageBucket)(nil)).
			Where("user_id = ? AND bucket < ?", userID, now.AddDate(0, 0, -usageMonthDays-1)).Exec(ctx); err != nil {
			return fmt.Errorf("pruning API usage: %w", err)
		}
		return nil
	})
}

func rateLimit(usage APIUsage) error {
	switch {
	case usage.QuarterHour.Used >= usage.QuarterHour.Limit:
		return &RateLimitError{Message: fmt.Sprintf("Your plan allows %d API requests per 15 minutes. Try again in a few minutes.", usage.QuarterHour.Limit), RetryAfter: usageBucketSpan}
	case usage.Day.Used >= usage.Day.Limit:
		return &RateLimitError{Message: fmt.Sprintf("Your plan allows %d API requests per 24 hours. Try again later or upgrade your plan.", usage.Day.Limit), RetryAfter: time.Hour}
	case usage.Month.Used >= usage.Month.Limit:
		return &RateLimitError{Message: fmt.Sprintf("Your plan allows %d API requests per 30 days. Upgrade your plan or connect more channels to raise it.", usage.Month.Limit), RetryAfter: usageDay}
	}
	return nil
}
