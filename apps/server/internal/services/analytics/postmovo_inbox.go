package analytics

import (
	"context"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/uptrace/bun"
)

// PostMovo fork: how the comments people left are answered, for the Inbox part
// of the Analytics page. It reads the comments PostMovo collected.

// InboxNumbers is what came in during a period and what became of it since.
type InboxNumbers struct {
	Received              int  `bun:"received" json:"received" doc:"Comments other people left"`
	Replied               int  `bun:"replied" json:"replied" doc:"Of those, comments with a reply"`
	Answered              int  `bun:"answered" json:"answered" doc:"Of those, comments replied to or marked answered"`
	MedianResponseMinutes *int `bun:"-" json:"median_response_minutes,omitempty" doc:"Median time to a reply; absent while nothing has one"`
}

type InboxDay struct {
	Date string `json:"date" doc:"The day the comments came in, in the Workspace timezone"`
	InboxNumbers
}

type InboxPlatform struct {
	Platform string `json:"platform"`
	InboxNumbers
}

type InboxChannel struct {
	AccountID string `json:"account_id"`
	InboxNumbers
}

type InboxHour struct {
	Weekday  int `bun:"weekday" json:"weekday" minimum:"0" maximum:"6" doc:"0 is Sunday"`
	Hour     int `bun:"hour" json:"hour" minimum:"0" maximum:"23" doc:"The hour the comments came in, in the Workspace timezone"`
	Received int `bun:"received" json:"received"`
}

type InboxResponseTime struct {
	Hours   int `json:"hours" doc:"Replies that came within this many hours and after the step before; 0 is everything slower"`
	Replies int `json:"replies"`
}

type InboxAnalytics struct {
	RangeStart    time.Time           `json:"range_start"`
	RangeEnd      time.Time           `json:"range_end"`
	Total         InboxNumbers        `json:"total"`
	Previous      *InboxNumbers       `json:"previous,omitempty" doc:"The same number of days before the range; absent for all time"`
	Days          []InboxDay          `json:"days" doc:"Days with comments, oldest first"`
	Platforms     []InboxPlatform     `json:"platforms" doc:"Networks with comments, most comments first"`
	Channels      []InboxChannel      `json:"channels" doc:"Channels with comments, most comments first"`
	Hours         []InboxHour         `json:"hours" doc:"When in the week the comments came in; hours without any are left out"`
	ResponseTimes []InboxResponseTime `json:"response_times"`
}

type InboxOptions struct {
	Days       int
	From, To   string
	AccountIDs []string
}

// inboxResponseHours are the steps replies are sorted into by how long they took.
var inboxResponseHours = []int{1, 4, 24, 72}

const (
	commentReceivedSQL = "COALESCE(e.remote_created_at, e.created_at)"
	commentWaitSQL     = "GREATEST(EXTRACT(EPOCH FROM e.replied_at - " + commentReceivedSQL + "), 0)"
)

// Inbox sums up the comments received in a range, by day and by network.
func (s *Service) Inbox(ctx context.Context, workspaceID string, options InboxOptions) (InboxAnalytics, error) {
	accountIDs := normalizedOverviewAccountIDs("", options.AccountIDs)
	location, err := s.workspaceLocation(ctx, workspaceID)
	if err != nil {
		return InboxAnalytics{}, err
	}
	start, end, err := s.overviewRange(ctx, workspaceID, options.Days, options.From, options.To, s.now(), location)
	if err != nil {
		return InboxAnalytics{}, err
	}
	result := InboxAnalytics{
		RangeStart: start, RangeEnd: end,
		Days: []InboxDay{}, Platforms: []InboxPlatform{}, Channels: []InboxChannel{}, Hours: []InboxHour{}, ResponseTimes: []InboxResponseTime{},
	}

	var days []inboxRow
	if err := s.receivedComments(workspaceID, accountIDs, start, end).
		ColumnExpr("to_char("+commentReceivedSQL+" AT TIME ZONE ?, 'YYYY-MM-DD') AS name", location.String()).
		GroupExpr("name").OrderExpr("name").Scan(ctx, &days); err != nil {
		return InboxAnalytics{}, fmt.Errorf("count comments by day: %w", err)
	}
	for _, row := range days {
		result.Days = append(result.Days, InboxDay{Date: row.Name, InboxNumbers: row.numbers()})
	}

	var platforms []inboxRow
	if err := s.receivedComments(workspaceID, accountIDs, start, end).
		ColumnExpr("e.platform AS name").
		GroupExpr("name").OrderExpr("received DESC, name").Scan(ctx, &platforms); err != nil {
		return InboxAnalytics{}, fmt.Errorf("count comments by network: %w", err)
	}
	for _, row := range platforms {
		result.Platforms = append(result.Platforms, InboxPlatform{Platform: row.Name, InboxNumbers: row.numbers()})
	}

	var channels []inboxRow
	if err := s.receivedComments(workspaceID, accountIDs, start, end).
		ColumnExpr("e.social_account_id AS name").
		GroupExpr("name").OrderExpr("received DESC, name").Scan(ctx, &channels); err != nil {
		return InboxAnalytics{}, fmt.Errorf("count comments by channel: %w", err)
	}
	for _, row := range channels {
		result.Channels = append(result.Channels, InboxChannel{AccountID: row.Name, InboxNumbers: row.numbers()})
	}

	at := commentReceivedSQL + " AT TIME ZONE ?"
	if err := s.matchingComments(workspaceID, accountIDs, start, end).
		ColumnExpr("EXTRACT(DOW FROM "+at+")::int AS weekday", location.String()).
		ColumnExpr("EXTRACT(HOUR FROM "+at+")::int AS hour", location.String()).
		ColumnExpr("count(*) AS received").
		GroupExpr("weekday, hour").OrderExpr("weekday, hour").Scan(ctx, &result.Hours); err != nil {
		return InboxAnalytics{}, fmt.Errorf("count comments by hour: %w", err)
	}

	if result.Total, result.ResponseTimes, err = s.inboxTotal(ctx, workspaceID, accountIDs, start, end); err != nil {
		return InboxAnalytics{}, err
	}
	if options.Days == 0 && options.From == "" {
		return result, nil
	}
	previous, _, err := s.inboxTotal(ctx, workspaceID, accountIDs, start.Add(-end.Sub(start)), start)
	result.Previous = &previous
	return result, err
}

type inboxRow struct {
	Name string `bun:"name"`
	InboxNumbers
	MedianSeconds *float64 `bun:"median_seconds"`
}

func (row inboxRow) numbers() InboxNumbers {
	numbers := row.InboxNumbers
	if row.MedianSeconds != nil {
		minutes := int(math.Round(*row.MedianSeconds / 60))
		numbers.MedianResponseMinutes = &minutes
	}
	return numbers
}

// receivedComments selects the numbers of the comments that came in during a period.
func (s *Service) receivedComments(workspaceID string, accountIDs []string, start, end time.Time) *bun.SelectQuery {
	return s.matchingComments(workspaceID, accountIDs, start, end).
		ColumnExpr("count(*) AS received").
		ColumnExpr("count(e.replied_at) AS replied").
		ColumnExpr("count(COALESCE(e.replied_at, e.read_at)) AS answered").
		ColumnExpr("percentile_cont(0.5) WITHIN GROUP (ORDER BY " + commentWaitSQL + ") FILTER (WHERE e.replied_at IS NOT NULL) AS median_seconds")
}

func (s *Service) matchingComments(workspaceID string, accountIDs []string, start, end time.Time) *bun.SelectQuery {
	query := s.db.NewSelect().
		TableExpr("engagement_items AS e").
		Where("e.workspace_id = ?", workspaceID).
		Where("e.kind = 'comment'").
		Where("NOT e.is_ours").
		Where("e.deleted_at IS NULL").
		Where(commentReceivedSQL+" >= ?", start).
		Where(commentReceivedSQL+" < ?", end)
	if len(accountIDs) > 0 {
		query.Where("e.social_account_id IN (?)", bun.List(accountIDs))
	}
	return query
}

func (s *Service) inboxTotal(ctx context.Context, workspaceID string, accountIDs []string, start, end time.Time) (InboxNumbers, []InboxResponseTime, error) {
	var row struct {
		inboxRow
		// How many replies took at most as long as each step.
		Within []int `bun:"within,array"`
	}
	hours := make([]time.Duration, 0, len(inboxResponseHours))
	for _, step := range inboxResponseHours {
		hours = append(hours, time.Duration(step)*time.Hour)
	}
	within := make([]string, 0, len(hours))
	for _, step := range hours {
		within = append(within, fmt.Sprintf("count(e.replied_at) FILTER (WHERE %s <= %d)", commentWaitSQL, int(step/time.Second)))
	}
	if err := s.receivedComments(workspaceID, accountIDs, start, end).
		ColumnExpr("'' AS name").
		ColumnExpr("ARRAY["+strings.Join(within, ", ")+"]::int[] AS within").
		Scan(ctx, &row); err != nil {
		return InboxNumbers{}, nil, fmt.Errorf("count comments: %w", err)
	}
	times := make([]InboxResponseTime, 0, len(inboxResponseHours)+1)
	counted := 0
	for index, step := range inboxResponseHours {
		times = append(times, InboxResponseTime{Hours: step, Replies: row.Within[index] - counted})
		counted = row.Within[index]
	}
	times = append(times, InboxResponseTime{Replies: row.Replied - counted})
	return row.numbers(), times, nil
}
