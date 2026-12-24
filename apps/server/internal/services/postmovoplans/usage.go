package postmovoplans

import (
	"context"
	"fmt"
	"sync"
	"time"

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
	case Agency:
		return apiRequestLimit{quarterHour: 3000, day: 12000, monthPerChannel: 10000, monthCap: 300000}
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
	// usageFreshness is how long a person's totals are reused between reads.
	usageFreshness = 15 * time.Second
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

// usageCache holds each person's recent totals so a burst of requests does
// not read them from the database every time.
type usageCache struct {
	mu     sync.Mutex
	people map[string]*personUsage
}

// personUsage is one person's recent totals. The lock is held from the check
// to the count, so requests sent at once cannot all use the last free one.
type personUsage struct {
	mu    sync.Mutex
	usage APIUsage
	at    time.Time
}

func (c *usageCache) person(userID string) *personUsage {
	c.mu.Lock()
	defer c.mu.Unlock()
	person := c.people[userID]
	if person == nil {
		if c.people == nil {
			c.people = map[string]*personUsage{}
		}
		person = &personUsage{}
		c.people[userID] = person
	}
	return person
}

// APIUsage reads a person's API use in the last 15 minutes, 24 hours and 30 days.
func (s *Service) APIUsage(ctx context.Context, userID string) (APIUsage, error) {
	standing, err := s.StandingOfUser(ctx, userID)
	if err != nil {
		return APIUsage{}, err
	}
	channels := 0
	if standing.OrganizationID != "" {
		if channels, _, err = s.Channels(ctx, standing); err != nil {
			return APIUsage{}, err
		}
	}
	limits := apiRequestLimitsFor(standing.Plan)
	now := s.now()
	var sums struct {
		Quarter int64 `bun:"quarter"`
		Day     int64 `bun:"day"`
		Month   int64 `bun:"month"`
	}
	err = s.db.NewSelect().TableExpr("api_usage_buckets").
		ColumnExpr("COALESCE(SUM(requests) FILTER (WHERE bucket > ?), 0) AS quarter", now.Add(-usageQuarter)).
		ColumnExpr("COALESCE(SUM(requests) FILTER (WHERE bucket > ?), 0) AS day", now.Add(-usageDay)).
		ColumnExpr("COALESCE(SUM(requests), 0) AS month").
		Where("user_id = ? AND bucket > ?", userID, now.AddDate(0, 0, -usageMonthDays)).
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
	person := s.usage.person(userID)
	person.mu.Lock()
	defer person.mu.Unlock()
	now := s.now()
	if now.Sub(person.at) > usageFreshness || now.Before(person.at) {
		usage, err := s.APIUsage(ctx, userID)
		if err != nil {
			return err
		}
		if person.at.IsZero() {
			// Once per person per process: drop what no total reads any more.
			if _, err := s.db.NewDelete().Model((*models.APIUsageBucket)(nil)).
				Where("user_id = ? AND bucket < ?", userID, now.AddDate(0, 0, -usageMonthDays-1)).Exec(ctx); err != nil {
				return fmt.Errorf("pruning API usage: %w", err)
			}
		}
		person.usage, person.at = usage, now
	}
	if limited := rateLimit(person.usage); limited != nil {
		return limited
	}
	row := models.APIUsageBucket{UserID: userID, Bucket: now.Truncate(usageBucketSpan), Requests: 1}
	if _, err := s.db.NewInsert().Model(&row).
		On("CONFLICT (user_id, bucket) DO UPDATE").
		Set("requests = api_usage_bucket.requests + 1").Exec(ctx); err != nil {
		return fmt.Errorf("counting API request: %w", err)
	}
	person.usage.QuarterHour.Used++
	person.usage.Day.Used++
	person.usage.Month.Used++
	return nil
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
