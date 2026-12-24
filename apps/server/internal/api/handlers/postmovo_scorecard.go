package handlers

// PostMovo fork: Buffer's Home scorecard. The week streak, this week's posting
// goal and the comment score, computed from stored posts and comments.

import (
	"context"
	"math"
	"net/http"
	"slices"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/uptrace/bun"

	"github.com/openpost/backend/internal/api/middleware"
	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/workspaceaccess"
	"github.com/openpost/backend/internal/youtubepolicy"
)

const (
	streakHistoryWeeks = 5
	streakLookbackWeek = 104
	commentScoreWindow = 30 * 24 * time.Hour
	commentScoreRows   = 5000
	// An answer within this long counts as fully fast; slower answers score less, to zero at twice it.
	commentScoreFastAnswer = 24 * time.Hour
	commentScoreDays       = 7
)

type ScorecardHandler struct {
	db   *bun.DB
	auth middleware.Authenticator
	now  func() time.Time
}

func NewScorecardHandler(db *bun.DB, auth middleware.Authenticator) *ScorecardHandler {
	return &ScorecardHandler{db: db, auth: auth, now: func() time.Time { return time.Now().UTC() }}
}

type ScorecardWeek struct {
	WeekStart string `json:"week_start" doc:"First day of the week (YYYY-MM-DD) in the requested time zone"`
	Sent      int    `json:"sent" doc:"Posts sent that week"`
}

type ScorecardStreak struct {
	Weeks    int             `json:"weeks" doc:"Weeks in a row with at least one post sent, counting this week once it has one"`
	OnTrack  bool            `json:"on_track" doc:"This week already has a post sent"`
	ThisWeek int             `json:"this_week" doc:"Posts sent this week"`
	History  []ScorecardWeek `json:"history" doc:"The last five weeks, oldest first, ending with this week"`
}

type ScorecardGoal struct {
	Goal    int `json:"goal" doc:"Sum of the channels' weekly posting goals"`
	Sent    int `json:"sent" doc:"Posts sent this week toward those goals, at most each channel's goal"`
	Percent int `json:"percent" doc:"Sent as a share of the goal, 0 to 100"`
}

type ScorecardCommentScore struct {
	Score                 int  `json:"score" doc:"0 to 100: half response rate, a quarter response time, a quarter consistency"`
	Delta                 *int `json:"delta,omitempty" doc:"Change from the 30 days before; absent when those had no comments"`
	Comments              int  `json:"comments" doc:"Comments received in the last 30 days"`
	Answered              int  `json:"answered" doc:"Of those, comments replied to or marked answered"`
	ResponseRate          int  `json:"response_rate" doc:"Answered as a share of comments, 0 to 100"`
	MedianResponseMinutes *int `json:"median_response_minutes,omitempty" doc:"Median time to reply; absent when nothing was replied to"`
	ActiveDays            int  `json:"active_days" doc:"Days of the last seven with at least one reply"`
}

type GetScorecardInput struct {
	WorkspaceID  string `query:"workspace_id" required:"true" doc:"Workspace ID"`
	TimeZone     string `query:"time_zone" doc:"IANA time zone weeks and days are counted in; defaults to UTC"`
	WeekStartsOn int    `query:"week_starts_on" minimum:"0" maximum:"6" default:"1" doc:"First day of the week, 0 for Sunday to 6 for Saturday"`
}

type GetScorecardOutput struct {
	Body struct {
		Streak       ScorecardStreak        `json:"streak"`
		PostingGoal  *ScorecardGoal         `json:"posting_goal,omitempty" doc:"Absent when no channel has a posting goal"`
		CommentScore *ScorecardCommentScore `json:"comment_score,omitempty" doc:"Absent when no comments came in during the last 30 days"`
	}
}

func (h *ScorecardHandler) RegisterRoutes(api huma.API) {
	huma.Register(api, huma.Operation{
		OperationID: "get-scorecard", Method: http.MethodGet, Path: "/scorecard",
		Summary:     "Get the workspace scorecard",
		Description: "Returns the week streak, this week's posting goal progress and the comment score.",
		Tags:        []string{tagPostingSchedules}, Errors: []int{400, 403},
		Middlewares: huma.Middlewares{middleware.AuthMiddleware(api, h.auth)},
	}, h.getScorecard)
}

func (h *ScorecardHandler) getScorecard(ctx context.Context, input *GetScorecardInput) (*GetScorecardOutput, error) {
	if err := requireWorkspaceLevel(ctx, h.db, input.WorkspaceID, middleware.GetUserID(ctx), workspaceaccess.LevelRead); err != nil {
		return nil, err
	}
	zone := input.TimeZone
	if zone == "" {
		zone = "UTC"
	}
	loc, err := time.LoadLocation(zone)
	if err != nil {
		return nil, huma.Error400BadRequest("time_zone must be an IANA time zone")
	}
	now := h.now()
	week := weekStart(now, loc, input.WeekStartsOn)
	out := &GetScorecardOutput{}

	sent, err := h.sentByWeek(ctx, input.WorkspaceID, week.AddDate(0, 0, -7*streakLookbackWeek), loc, input.WeekStartsOn)
	if err != nil {
		return nil, huma.Error500InternalServerError("failed to count sent posts")
	}
	out.Body.Streak = weekStreak(sent, week)

	if out.Body.PostingGoal, err = h.postingGoal(ctx, input.WorkspaceID, week, week.AddDate(0, 0, 7)); err != nil {
		return nil, huma.Error500InternalServerError("failed to read posting goals")
	}

	var comments []commentAnswer
	err = h.db.NewSelect().
		TableExpr("engagement_items AS e").
		ColumnExpr("COALESCE(e.remote_created_at, e.created_at) AS received_at, e.replied_at, e.read_at").
		Where("e.workspace_id = ?", input.WorkspaceID).
		Where("e.kind = ?", "comment").
		Where("(NOT ? OR e.platform <> ?)", youtubepolicy.Outside(ctx), youtubepolicy.Platform).
		Where("NOT e.is_ours").
		Where("e.deleted_at IS NULL").
		Where("COALESCE(e.remote_created_at, e.created_at) >= ?", now.Add(-2*commentScoreWindow)).
		OrderExpr("received_at DESC").
		Limit(commentScoreRows).
		Scan(ctx, &comments)
	if err != nil {
		return nil, huma.Error500InternalServerError("failed to read comments")
	}
	var replies []time.Time
	err = h.db.NewSelect().
		TableExpr("engagement_items AS e").
		ColumnExpr("e.replied_at").
		Where("e.workspace_id = ?", input.WorkspaceID).
		Where("e.kind = ?", "comment").
		Where("(NOT ? OR e.platform <> ?)", youtubepolicy.Outside(ctx), youtubepolicy.Platform).
		Where("NOT e.is_ours").
		Where("e.replied_at >= ?", dayStart(now, loc).AddDate(0, 0, 1-commentScoreDays)).
		Scan(ctx, &replies)
	if err != nil {
		return nil, huma.Error500InternalServerError("failed to read replies")
	}
	out.Body.CommentScore = commentScore(comments, replies, now, loc)
	return out, nil
}

// sentByWeek counts posts sent per week since a moment, keyed by the week's first day.
func (h *ScorecardHandler) sentByWeek(ctx context.Context, workspaceID string, since time.Time, loc *time.Location, weekStartsOn int) (map[string]int, error) {
	var rows []struct {
		Week string `bun:"week"`
		Sent int    `bun:"sent"`
	}
	sentAt := renditionSentAtSQL
	err := h.db.NewSelect().
		TableExpr("renditions AS r").
		Join("JOIN publications AS p ON p.id = r.publication_id").
		ColumnExpr("to_char((("+sentAt+") AT TIME ZONE ?)::date - ((extract(dow FROM ("+sentAt+") AT TIME ZONE ?)::int - ? + 7) % 7), 'YYYY-MM-DD') AS week", loc.String(), loc.String(), weekStartsOn).
		ColumnExpr("count(*) AS sent").
		Where("p.workspace_id = ?", workspaceID).
		Where("r.status = ?", models.RenditionStatusPublished).
		Where(sentAt+" >= ?", since).
		GroupExpr("week").
		Scan(ctx, &rows)
	counts := make(map[string]int, len(rows))
	for _, row := range rows {
		counts[row.Week] = row.Sent
	}
	return counts, err
}

func (h *ScorecardHandler) postingGoal(ctx context.Context, workspaceID string, from, before time.Time) (*ScorecardGoal, error) {
	var goals []struct {
		Weekly int `bun:"weekly_posts"`
		Sent   int `bun:"sent"`
	}
	sent := h.db.NewSelect().
		TableExpr("renditions AS r").
		Join("JOIN publications AS p ON p.id = r.publication_id").
		ColumnExpr("count(*)").
		Where("r.social_account_id = g.social_account_id").
		Where("r.status = ?", models.RenditionStatusPublished).
		Where(renditionSentAtSQL+" >= ?", from).
		Where(renditionSentAtSQL+" < ?", before)
	err := h.db.NewSelect().
		TableExpr("channel_posting_goals AS g").
		Join("JOIN social_accounts AS sa ON sa.id = g.social_account_id AND sa.is_active").
		ColumnExpr("g.weekly_posts").
		ColumnExpr("(?) AS sent", sent).
		Where("g.workspace_id = ?", workspaceID).
		Scan(ctx, &goals)
	if err != nil || len(goals) == 0 {
		return nil, err
	}
	goal := &ScorecardGoal{}
	for _, channel := range goals {
		goal.Goal += channel.Weekly
		goal.Sent += min(channel.Sent, channel.Weekly)
	}
	goal.Percent = goal.Sent * 100 / goal.Goal
	return goal, nil
}

// weekStart is the first day, 00:00, of the week holding t, in loc.
func weekStart(t time.Time, loc *time.Location, weekStartsOn int) time.Time {
	day := dayStart(t, loc)
	return day.AddDate(0, 0, -((int(day.Weekday()) - weekStartsOn + 7) % 7))
}

func dayStart(t time.Time, loc *time.Location) time.Time {
	local := t.In(loc)
	return time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, loc)
}

// weekStreak counts the weeks in a row with a post sent. This week counts once
// it has a post; until then the streak is the run that ended last week.
func weekStreak(sent map[string]int, thisWeek time.Time) ScorecardStreak {
	key := func(week time.Time) string { return week.Format(time.DateOnly) }
	streak := ScorecardStreak{ThisWeek: sent[key(thisWeek)]}
	streak.OnTrack = streak.ThisWeek > 0
	week := thisWeek
	if !streak.OnTrack {
		week = week.AddDate(0, 0, -7)
	}
	for sent[key(week)] > 0 {
		streak.Weeks++
		week = week.AddDate(0, 0, -7)
	}
	for back := streakHistoryWeeks - 1; back >= 0; back-- {
		week := thisWeek.AddDate(0, 0, -7*back)
		streak.History = append(streak.History, ScorecardWeek{WeekStart: key(week), Sent: sent[key(week)]})
	}
	return streak
}

type commentAnswer struct {
	ReceivedAt time.Time `bun:"received_at"`
	RepliedAt  time.Time `bun:"replied_at,nullzero"`
	ReadAt     time.Time `bun:"read_at,nullzero"`
}

// commentScore rates the last 30 days of comments: half the share answered, a
// quarter how fast replies came, a quarter on how many of the last seven days
// you replied. Nil when no comments came in.
func commentScore(comments []commentAnswer, replies []time.Time, now time.Time, loc *time.Location) *ScorecardCommentScore {
	activeDays := map[string]bool{}
	for _, at := range replies {
		activeDays[at.In(loc).Format(time.DateOnly)] = true
	}
	current, rate, median := scoreWindow(comments, now.Add(-commentScoreWindow), now, len(activeDays))
	if current == nil {
		return nil
	}
	current.ResponseRate = rate
	current.MedianResponseMinutes = median
	// The window before reuses the recent reply days, so the change reflects answers and speed.
	previous, _, _ := scoreWindow(comments, now.Add(-2*commentScoreWindow), now.Add(-commentScoreWindow), len(activeDays))
	if previous != nil {
		delta := current.Score - previous.Score
		current.Delta = &delta
	}
	return current
}

func scoreWindow(comments []commentAnswer, from, before time.Time, activeDays int) (*ScorecardCommentScore, int, *int) {
	score := &ScorecardCommentScore{ActiveDays: activeDays}
	var waits []time.Duration
	for _, comment := range comments {
		if comment.ReceivedAt.Before(from) || !comment.ReceivedAt.Before(before) {
			continue
		}
		score.Comments++
		if !comment.RepliedAt.IsZero() || !comment.ReadAt.IsZero() {
			score.Answered++
		}
		if !comment.RepliedAt.IsZero() {
			waits = append(waits, max(comment.RepliedAt.Sub(comment.ReceivedAt), 0))
		}
	}
	if score.Comments == 0 {
		return nil, 0, nil
	}
	rate := float64(score.Answered) / float64(score.Comments)
	speed := 0.0
	var median *int
	if len(waits) > 0 {
		slices.Sort(waits)
		wait := waits[len(waits)/2]
		minutes := int(wait / time.Minute)
		median = &minutes
		speed = math.Max(0, math.Min(1, 2-float64(wait)/float64(commentScoreFastAnswer)))
	}
	consistency := float64(activeDays) / commentScoreDays
	score.Score = int(math.Round(100 * (0.5*rate + 0.25*speed + 0.25*consistency)))
	return score, int(math.Round(100 * rate)), median
}
