package analytics

// PostMovo fork: the numbers of one post, for its details. The overview answers
// for a whole Workspace and leaves out destinations it has nothing to say
// about. Here every destination has its row, with the reason when its numbers
// are missing.

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sort"
	"time"

	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/platform"
	"github.com/openpost/backend/internal/services/dataretention"
	"github.com/uptrace/bun"
)

// askAgainAfter keeps a refresh button from asking a network over and over.
const askAgainAfter = 5 * time.Minute

type PostNumbers struct {
	PublicationID string            `json:"publication_id"`
	Renditions    []ContentOverview `json:"renditions" doc:"Every destination the post went out on, also those without numbers"`
	Growth        []SeriesPoint     `json:"growth" doc:"Views or impressions so far at the end of each Workspace day"`
	Refreshing    bool              `json:"refreshing" doc:"A network is being asked for newer numbers"`
}

// PostNumbers reads stored numbers only. It never asks a network.
func (s *Service) PostNumbers(ctx context.Context, workspaceID, publicationID string) (PostNumbers, error) {
	result := PostNumbers{PublicationID: publicationID, Renditions: []ContentOverview{}, Growth: []SeriesPoint{}}
	if err := dataretention.PurgeYouTube(ctx, s.db, s.now(), workspaceID, ""); err != nil {
		return result, err
	}
	renditions, err := s.publishedRenditions(ctx, workspaceID, publicationID)
	if err != nil || len(renditions) == 0 {
		return result, err
	}
	publications, err := s.loadOverviewPublicationsByID(ctx, []string{publicationID})
	if err != nil {
		return result, err
	}
	_, accounts, err := s.loadOverviewAccounts(ctx, workspaceID)
	if err != nil {
		return result, err
	}
	states, err := s.loadOverviewRenditionStates(ctx, workspaceID, renditions)
	if err != nil {
		return result, err
	}
	for _, rendition := range renditions {
		account, state := accounts[rendition.SocialAccountID], states[stateID(subjectRendition, rendition.ID)]
		item := buildContentOverview(rendition, publications[publicationID], account, state, s.now())
		if state.ID == "" && account.ID != "" {
			s.sayWhyNothingComes(ctx, &item, account)
		}
		item.AccountID = rendition.SocialAccountID
		item.Engagement = projectedContentEngagement(item.Metrics, item.MetricMetadata)
		result.Renditions = append(result.Renditions, item)
	}
	projectContentVisibility(result.Renditions)
	sort.SliceStable(result.Renditions, func(i, j int) bool {
		left, right := result.Renditions[i], result.Renditions[j]
		if left.Platform != right.Platform {
			return left.Platform < right.Platform
		}
		return left.Username < right.Username
	})
	if result.Growth, err = s.postGrowth(ctx, workspaceID, result.Renditions); err != nil {
		return result, err
	}
	result.Refreshing, err = s.isReading(ctx, renditions)
	return result, err
}

// sayWhyNothingComes gives a destination that was never read its reason before
// the first reading finds it out: no numbers are on their way.
func (s *Service) sayWhyNothingComes(ctx context.Context, item *ContentOverview, account models.SocialAccount) {
	if _, reason := s.contentAdapter(ctx, account); reason != nil {
		item.Status, item.ErrorCode, item.ErrorMessage = string(reason.status), reason.code, reason.message
		item.MetricAvailability = metricAvailability(item.Status, item.Metrics, item.MetricMetadata)
	}
}

// RefreshPost asks the networks for one post's numbers now and returns how many
// of them are asked. A network asked minutes ago, or one that named a time to
// come back, is left alone.
func (s *Service) RefreshPost(ctx context.Context, workspaceID, publicationID string) (int, error) {
	renditions, err := s.publishedRenditions(ctx, workspaceID, publicationID)
	if err != nil {
		return 0, err
	}
	states, err := s.loadOverviewRenditionStates(ctx, workspaceID, renditions)
	if err != nil {
		return 0, err
	}
	now := s.now()
	due := make([]models.Rendition, 0, len(renditions))
	for _, rendition := range renditions {
		if !rendition.ByPerson() && canAskAgain(rendition, states[stateID(subjectRendition, rendition.ID)], now) {
			due = append(due, rendition)
		}
	}
	return s.enqueueRenditionJobs(ctx, due, nil, true, now)
}

func canAskAgain(rendition models.Rendition, state models.AnalyticsSyncState, now time.Time) bool {
	switch {
	case state.ID == "":
		return true
	case now.Sub(state.LastAttemptedAt) < askAgainAfter:
		return false
	case state.Status == string(platform.AnalyticsStatusRateLimited), rendition.Platform == "x":
		return !state.NextSyncAt.IsZero() && !state.NextSyncAt.After(now)
	default:
		return true
	}
}

func (s *Service) publishedRenditions(ctx context.Context, workspaceID, publicationID string) ([]models.Rendition, error) {
	var renditions []models.Rendition
	if err := s.db.NewSelect().Model(&renditions).
		Join("JOIN publications AS publication ON publication.id = rendition.publication_id").
		Where("publication.workspace_id = ? AND publication.id = ?", workspaceID, publicationID).
		Where("rendition.status = ?", models.RenditionStatusPublished).
		Scan(ctx); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("list the destinations of a post: %w", err)
	}
	return renditions, nil
}

// isReading reports whether numbers of these destinations are on their way.
func (s *Service) isReading(ctx context.Context, renditions []models.Rendition) (bool, error) {
	ids := make([]string, 0, len(renditions))
	for _, rendition := range renditions {
		ids = append(ids, rendition.ID)
	}
	reading, err := s.db.NewSelect().Model((*models.Job)(nil)).
		Where("type = ?", JobTypeRenditionSync).
		Where("status IN ('pending', 'processing')").
		Where("payload->>'rendition_id' IN (?)", bun.List(ids)).
		Exists(ctx)
	if err != nil {
		return false, fmt.Errorf("find running analytics reads: %w", err)
	}
	return reading, nil
}

const postGrowthQuery = `
SELECT DISTINCT ON (s.rendition_id, d.local_day)
	s.rendition_id, s.platform, s.metrics_json::text AS metrics_json, s.metric_metadata_json::text AS metric_metadata_json,
	to_char(d.local_day, 'YYYY-MM-DD') AS day
FROM analytics_rendition_snapshots AS s
CROSS JOIN LATERAL (SELECT (s.captured_at AT TIME ZONE ?)::date AS local_day) AS d
WHERE s.workspace_id = ? AND s.rendition_id IN (?)
ORDER BY s.rendition_id, d.local_day, s.captured_at DESC, s.id DESC`

// postGrowth sums each destination's views, or impressions, at the end of every
// day it was read on.
func (s *Service) postGrowth(ctx context.Context, workspaceID string, destinations []ContentOverview) ([]SeriesPoint, error) {
	location, err := s.workspaceLocation(ctx, workspaceID)
	if err != nil {
		return nil, err
	}
	ids := make([]string, 0, len(destinations))
	for _, item := range destinations {
		ids = append(ids, item.RenditionID)
	}
	var rows []struct {
		RenditionID        string `bun:"rendition_id"`
		Platform           string `bun:"platform"`
		MetricsJSON        string `bun:"metrics_json"`
		MetricMetadataJSON string `bun:"metric_metadata_json"`
		Day                string `bun:"day"`
	}
	if err := s.db.NewRaw(postGrowthQuery, location.String(), workspaceID, bun.List(ids)).Scan(ctx, &rows); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("load the growth of a post: %w", err)
	}
	history := map[string][]SeriesPoint{}
	for _, row := range rows {
		values, metadata := decodeAnalyticsMetrics(row.MetricsJSON, row.MetricMetadataJSON, platform.AnalyticsMetricSubjectContent, row.Platform)
		if seen := projectedVisibility(ContentOverview{Platform: row.Platform, Metrics: values, MetricMetadata: metadata}); seen != nil {
			history[row.RenditionID] = append(history[row.RenditionID], SeriesPoint{Date: row.Day, Value: seen.Value})
		}
	}
	return sumGrowth(destinations, history, location), nil
}

// sumGrowth starts once every destination is known. A destination first read
// days after it went out (older YouTube numbers are deleted) would otherwise
// look like a jump of the whole post.
func sumGrowth(destinations []ContentOverview, history map[string][]SeriesPoint, location *time.Location) []SeriesPoint {
	start := ""
	series := make([][]SeriesPoint, 0, len(history))
	for _, item := range destinations {
		points := history[item.RenditionID]
		if len(points) == 0 {
			continue
		}
		series = append(series, points)
		if late := daysAfter(item.PublishedAt.In(location).Format(time.DateOnly), points[0].Date); len(late) > 1 {
			start = max(start, points[0].Date)
		}
	}
	growth := sumSeries(series)
	first := sort.Search(len(growth), func(i int) bool { return growth[i].Date >= start })
	return growth[first:]
}
