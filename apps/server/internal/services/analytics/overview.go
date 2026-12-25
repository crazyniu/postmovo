package analytics

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/openpost/backend/internal/textutil"

	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/platform"
	"github.com/openpost/backend/internal/services/dataretention"
	"github.com/uptrace/bun"
)

type MetricSummary struct {
	Value    int64  `json:"value"`
	Delta    *int64 `json:"delta,omitempty"`
	Measured int    `json:"measured"`
}

type Summary struct {
	Visibility    MetricSummary `json:"visibility"`
	Followers     MetricSummary `json:"followers"`
	FollowerScope string        `json:"follower_scope" enum:"account_wide"`
	Engagement    MetricSummary `json:"engagement"`
	// RatedEngagement is the engagement rate's numerator over paired visibility.
	RatedEngagement MetricSummary `json:"rated_engagement" doc:"Engagement of the posts that also report visibility; divide it by visibility for the engagement rate"`
	// RatedVisibility is visibility of posts that also report engagement. It is used by the MCP projection.
	RatedVisibility MetricSummary `json:"-"`
	Views           MetricSummary `json:"views"`
	Impressions     MetricSummary `json:"impressions"`
	Reach           MetricSummary `json:"reach"`
	// PostMovo fork: shares and milliseconds watched (postmovo_summary_extra.go).
	Shares    MetricSummary `json:"shares"`
	WatchTime MetricSummary `json:"watch_time" doc:"Milliseconds watched, where the network reports it"`
	// Published counts published destination outputs, not publications. One
	// publication delivered to three destinations contributes 3, and one that
	// reached two of them contributes 2. Overview.PublicationTotal is the
	// distinct-post count.
	Published int `json:"published"`
}

type SeriesPoint struct {
	Date  string `json:"date"`
	Value int64  `json:"value"`
}

type DailyBreakdownItem struct {
	AccountID     string `json:"account_id,omitempty"`
	Key           string `json:"key"`
	Label         string `json:"label"`
	Platform      string `json:"platform"`
	PublicationID string `json:"publication_id,omitempty"`
	Value         int64  `json:"value"`
}

type DailyBreakdownPoint struct {
	Date  string               `json:"date"`
	Value int64                `json:"value"`
	Items []DailyBreakdownItem `json:"items"`
}

type TrendSeries struct {
	Visibility []DailyBreakdownPoint `json:"visibility"`
	Followers  []DailyBreakdownPoint `json:"followers"`
	Engagement []DailyBreakdownPoint `json:"engagement"`
	Views      []DailyBreakdownPoint `json:"views"`
}

type AccountOverview struct {
	ID                   string                                      `json:"id"`
	Platform             string                                      `json:"platform"`
	Username             string                                      `json:"username"`
	AvatarURL            string                                      `json:"avatar_url,omitempty"`
	Status               string                                      `json:"status"`
	ErrorCode            string                                      `json:"error_code,omitempty"`
	ErrorMessage         string                                      `json:"error_message,omitempty"`
	AccountSupported     bool                                        `json:"account_supported"`
	ContentSupported     bool                                        `json:"content_supported"`
	MissingAccountScopes []string                                    `json:"missing_account_scopes"`
	MissingContentScopes []string                                    `json:"missing_content_scopes"`
	Metrics              platform.AnalyticsValues                    `json:"metrics"`
	MetricMetadata       map[string]platform.AnalyticsMetricMetadata `json:"metric_metadata"`
	FollowerDelta        *int64                                      `json:"follower_delta,omitempty"`
	FollowerSeries       []SeriesPoint                               `json:"follower_series"`
	LastSyncedAt         time.Time                                   `json:"last_synced_at,omitempty,omitzero"`
	NextSyncAt           time.Time                                   `json:"next_sync_at,omitempty,omitzero"`
	Stale                bool                                        `json:"stale"`
}

type ContentReference struct {
	Type          string `json:"type" enum:"openpost"`
	PublicationID string `json:"publication_id,omitempty"`
	RenditionID   string `json:"rendition_id,omitempty"`
}

type ContentOverview struct {
	Visibility         *ContentVisibility                          `json:"visibility,omitempty"`
	Reference          ContentReference                            `json:"reference"`
	PublicationID      string                                      `json:"publication_id,omitempty"`
	RenditionID        string                                      `json:"rendition_id,omitempty"`
	Title              string                                      `json:"title"`
	Excerpt            string                                      `json:"excerpt"`
	ContentProfile     string                                      `json:"content_profile"`
	Platform           string                                      `json:"platform"`
	AccountID          string                                      `json:"account_id"`
	Username           string                                      `json:"username"`
	ExternalURL        string                                      `json:"external_url,omitempty"`
	PublishedAt        time.Time                                   `json:"published_at"`
	Status             string                                      `json:"status"`
	MetricAvailability string                                      `json:"metric_availability" enum:"available,pending,unavailable"`
	CollectedAt        time.Time                                   `json:"collected_at,omitempty,omitzero"`
	ErrorCode          string                                      `json:"error_code,omitempty"`
	ErrorMessage       string                                      `json:"error_message,omitempty"`
	Metrics            platform.AnalyticsValues                    `json:"metrics"`
	MetricMetadata     map[string]platform.AnalyticsMetricMetadata `json:"metric_metadata"`
	Engagement         int64                                       `json:"engagement"`
	LastSyncedAt       time.Time                                   `json:"last_synced_at,omitempty,omitzero"`
	NextSyncAt         time.Time                                   `json:"next_sync_at,omitempty,omitzero"`
	Stale              bool                                        `json:"stale"`
}

type PublicationOverview struct {
	Visibility         MetricSummary            `json:"visibility"`
	PublicationID      string                   `json:"publication_id"`
	Title              string                   `json:"title"`
	Excerpt            string                   `json:"excerpt"`
	PublishedAt        time.Time                `json:"published_at"`
	Metrics            platform.AnalyticsValues `json:"metrics"`
	Measured           map[string]int           `json:"measured"`
	Engagement         int64                    `json:"engagement"`
	EngagementMeasured int                      `json:"engagement_measured"`
	LastSyncedAt       time.Time                `json:"last_synced_at,omitempty,omitzero"`
	Renditions         []ContentOverview        `json:"renditions"`
}

type Overview struct {
	Performance    []AccountPerformance  `json:"performance"`
	Highlights     []ContentOverview     `json:"highlights"`
	GeneratedAt    time.Time             `json:"generated_at"`
	LastSyncedAt   time.Time             `json:"last_synced_at,omitempty,omitzero"`
	RangeDays      int                   `json:"range_days"`
	RangeStart     time.Time             `json:"range_start,omitempty,omitzero"`
	RangeEnd       time.Time             `json:"range_end,omitempty,omitzero"`
	Summary        Summary               `json:"summary"`
	Accounts       []AccountOverview     `json:"accounts"`
	FollowerSeries []SeriesPoint         `json:"follower_series"`
	Trends         TrendSeries           `json:"trends"`
	Publications   []PublicationOverview `json:"publications"`
	Content        []ContentOverview     `json:"content"`
	// ContentMetricKeys covers the complete filtered population, independent of pagination.
	ContentMetricKeys  []string `json:"content_metric_keys,omitempty"`
	AccountGrowthScope string   `json:"account_growth_scope" enum:"account_wide"`
	// PublicationTotal is the distinct-post count behind Content: the number
	// of publications with at least one published rendition in range.
	// Summary.Published counts destinations.
	PublicationTotal      int    `json:"publication_total"`
	PublicationNextCursor string `json:"publication_next_cursor,omitempty"`
	ContentNextCursor     string `json:"content_next_cursor,omitempty"`
	// ContentTotal is the number of published destination outputs in range.
	// It always equals Summary.Published for the same request.
	ContentTotal int `json:"content_total"`
	// PostMovo fork: the page's charts and what they are compared with. Both
	// come with the first page only.
	Breakdown *PostBreakdown  `json:"breakdown,omitempty" doc:"The same posts by day, format and hour of publishing. Only on the first page"`
	Previous  *PreviousPeriod `json:"previous,omitempty" doc:"The period of the same length before the range. Only on the first page, and not for all time"`
}

func (s *Service) Overview(ctx context.Context, workspaceID string, days int) (Overview, error) {
	return s.OverviewWithOptions(ctx, workspaceID, days, OverviewOptions{})
}

type OverviewOptions struct {
	From       string
	To         string
	AccountID  string
	AccountIDs []string
	// TagIDs (PostMovo fork) keeps content whose post carries any of these tags.
	TagIDs []string
	Sort   string
	Cursor string
	Limit  int
	// Unpaged returns every matching content row in one pass, with no cursor.
	// Exports use it so a large workspace is not recomputed once per page.
	Unpaged bool
}

var ErrInvalidOverviewCursor = errors.New("invalid analytics overview cursor")

func (s *Service) OverviewWithOptions(ctx context.Context, workspaceID string, days int, options OverviewOptions) (Overview, error) {
	options = normalizeOverviewOptions(options)
	if err := s.admitOverviewRead(ctx, workspaceID, days, options); err != nil {
		return Overview{}, err
	}
	now := s.now()
	if options.Cursor != "" {
		cursor, err := s.decodeSignedOverviewCursor(workspaceID, options, days)
		if err != nil {
			return Overview{}, err
		}
		now = cursor.RangeEnd.UTC()
	}
	location, err := s.workspaceLocation(ctx, workspaceID)
	if err != nil {
		return Overview{}, err
	}
	start, end, err := s.overviewRange(ctx, workspaceID, days, options.From, options.To, now, location)
	if err != nil {
		return Overview{}, err
	}
	result := Overview{
		GeneratedAt: now,
		RangeDays:   days,
		RangeStart:  start, RangeEnd: end,
		AccountGrowthScope: "account_wide",
		Summary:            Summary{FollowerScope: "account_wide"},
		Accounts:           []AccountOverview{},
		FollowerSeries:     []SeriesPoint{},
		Trends: TrendSeries{
			Followers:  []DailyBreakdownPoint{},
			Engagement: []DailyBreakdownPoint{},
			Views:      []DailyBreakdownPoint{},
		},
		Publications: []PublicationOverview{},
		Content:      []ContentOverview{},
	}

	activeAccounts, accountByID, err := s.loadOverviewAccounts(ctx, workspaceID)
	if err != nil {
		return Overview{}, err
	}
	stateByID, lastSyncedAt, err := s.loadOverviewStates(ctx, workspaceID)
	if err != nil {
		return Overview{}, err
	}
	result.LastSyncedAt = lastSyncedAt
	history, err := s.loadFollowerHistory(ctx, workspaceID, start, end, location)
	if err != nil {
		return Overview{}, err
	}

	result.Accounts = s.buildAccountOverviews(activeAccounts, stateByID, history, &result.Summary)
	selectedAccounts := filterOverviewAccounts(result.Accounts, options.AccountIDs)
	result.Summary.Followers = selectedFollowerSummary(selectedAccounts)
	result.FollowerSeries = combinedFollowerSeries(selectedAccounts)
	result.Trends.Followers = dailyFollowerTrend(selectedAccounts)
	result.Trends.Engagement, result.Trends.Views, result.Trends.Visibility, err = s.loadDailyContentTrends(ctx, workspaceID, start, end, options.AccountIDs, options.TagIDs, location)
	if err != nil {
		return Overview{}, err
	}
	allContent, err := s.loadManagedContent(ctx, workspaceID, start, end, options.AccountIDs, options.TagIDs, accountByID, now)
	if err != nil {
		return Overview{}, err
	}
	projectContentVisibility(allContent)
	result.Performance = buildAccountPerformance(allContent, selectedAccounts)
	orderContentOverviews(allContent, options.Sort)
	result.Highlights = buildHighlights(allContent, options.Sort)
	result.ContentMetricKeys = measuredContentMetrics(allContent)
	result.ContentTotal = len(allContent)
	result.PublicationTotal = uniquePublicationCount(allContent)
	contentSummary := summarizeWholeAccountContent(allContent)
	contentSummary.Followers = result.Summary.Followers
	contentSummary.FollowerScope = "account_wide"
	result.Summary = contentSummary

	if err := s.addPostmovoBreakdown(ctx, workspaceID, days, options, accountByID, allContent, location, &result); err != nil {
		return Overview{}, err
	}
	if options.Unpaged {
		result.Content = allContent
		result.Publications = buildPublicationOverviews(allContent)
		return result, nil
	}
	populationRevision := overviewPopulationRevision(allContent)
	offset, err := s.decodeOverviewOffset(workspaceID, options, days, len(allContent), populationRevision)
	if err != nil {
		return Overview{}, err
	}
	endIndex := min(offset+options.Limit, len(allContent))
	result.Content = allContent[offset:endIndex]
	result.Publications = buildPublicationOverviews(result.Content)
	applyPublicationVisibility(result.Publications, allContent)
	nextCursor := s.encodeOverviewNextCursor(workspaceID, offset, len(result.Content), len(allContent), options, days, populationRevision, now)
	result.ContentNextCursor = nextCursor
	result.PublicationNextCursor = nextCursor
	return result, nil
}

func normalizeOverviewOptions(options OverviewOptions) OverviewOptions {
	options.AccountIDs = normalizedOverviewAccountIDs(options.AccountID, options.AccountIDs)
	options.AccountID = ""
	if len(options.AccountIDs) == 1 {
		options.AccountID = options.AccountIDs[0]
	}
	options.TagIDs = normalizedOverviewAccountIDs("", options.TagIDs)
	options.Sort = strings.ToLower(strings.TrimSpace(options.Sort))
	switch {
	case options.Sort == "views", options.Sort == "visibility", options.Sort == "newest", isPostmovoContentSort(options.Sort):
	default:
		options.Sort = "engagement"
	}
	if options.Limit <= 0 {
		options.Limit = 50
	} else if options.Limit > 100 {
		options.Limit = 100
	}
	options.Cursor = strings.TrimSpace(options.Cursor)
	return options
}

func (s *Service) loadOverviewAccounts(
	ctx context.Context,
	workspaceID string,
) ([]models.SocialAccount, map[string]models.SocialAccount, error) {
	var accounts []models.SocialAccount
	if err := s.db.NewSelect().
		Model(&accounts).
		Where("workspace_id = ?", workspaceID).
		Order("platform ASC", "account_username ASC").
		Scan(ctx); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, nil, fmt.Errorf("list analytics overview accounts: %w", err)
	}
	accountByID := make(map[string]models.SocialAccount, len(accounts))
	activeAccounts := make([]models.SocialAccount, 0, len(accounts))
	for _, account := range accounts {
		accountByID[account.ID] = account
		if account.IsActive {
			activeAccounts = append(activeAccounts, account)
		}
	}
	return activeAccounts, accountByID, nil
}

func (s *Service) loadOverviewStates(
	ctx context.Context,
	workspaceID string,
) (map[string]models.AnalyticsSyncState, time.Time, error) {
	var states []models.AnalyticsSyncState
	if err := s.db.NewSelect().
		Model(&states).
		Where("workspace_id = ?", workspaceID).
		Where("subject_type = ?", subjectAccount).
		Scan(ctx); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, time.Time{}, fmt.Errorf("list analytics overview states: %w", err)
	}
	stateByID := make(map[string]models.AnalyticsSyncState, len(states))
	var lastSyncedAt time.Time
	for _, state := range states {
		stateByID[state.ID] = state
		if state.LastSuccessAt.After(lastSyncedAt) {
			lastSyncedAt = state.LastSuccessAt
		}
	}
	var latest models.AnalyticsSyncState
	if err := s.db.NewSelect().
		Model(&latest).
		Where("workspace_id = ?", workspaceID).
		Where("last_success_at IS NOT NULL").
		OrderExpr("last_success_at DESC").
		Limit(1).
		Scan(ctx); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, time.Time{}, fmt.Errorf("load analytics overview last sync: %w", err)
	}
	if latest.LastSuccessAt.After(lastSyncedAt) {
		lastSyncedAt = latest.LastSuccessAt
	}
	return stateByID, lastSyncedAt, nil
}

// followerHistoryQuery keeps the last compatible follower count per account
// and Workspace-local day. A follower count is compatible when the stored
// value is an integer and its metadata says count/current_snapshot; rows
// without metadata ({}) use the legacy meaning of "followers", which is the
// same (see platform.LegacyAnalyticsMetricMetadata).
const followerHistoryQuery = `
SELECT DISTINCT ON (s.social_account_id, d.local_day)
	s.social_account_id, to_char(d.local_day, 'YYYY-MM-DD') AS day, (s.metrics_json->>'followers')::bigint AS followers
FROM analytics_account_snapshots AS s
CROSS JOIN LATERAL (SELECT (s.captured_at AT TIME ZONE ?tz)::date AS local_day) AS d
WHERE s.workspace_id = ?workspace AND s.captured_at >= ?start AND s.captured_at < ?end
	AND jsonb_typeof(s.metrics_json->'followers') = 'number'
	AND s.metrics_json->>'followers' ~ '^-{0,1}[0-9]{1,18}$'
	AND (s.metric_metadata_json = '{}'::jsonb OR (
		s.metric_metadata_json->'followers'->>'unit' = 'count'
		AND s.metric_metadata_json->'followers'->>'aggregation' = 'current_snapshot'))
ORDER BY s.social_account_id, d.local_day, s.captured_at DESC, s.id DESC`

// loadFollowerHistory returns each account's daily follower series in
// ascending local-day order.
func (s *Service) loadFollowerHistory(
	ctx context.Context,
	workspaceID string,
	start, end time.Time,
	location *time.Location,
) (map[string][]SeriesPoint, error) {
	var rows []struct {
		SocialAccountID string `bun:"social_account_id"`
		Day             string `bun:"day"`
		Followers       int64  `bun:"followers"`
	}
	if err := s.db.NewRaw(followerHistoryQuery, newTrendQueryArgs(workspaceID, start, end, nil, location)).Scan(ctx, &rows); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("list account analytics history: %w", err)
	}
	history := make(map[string][]SeriesPoint)
	for _, row := range rows {
		history[row.SocialAccountID] = append(history[row.SocialAccountID], SeriesPoint{Date: row.Day, Value: row.Followers})
	}
	return history, nil
}

func (s *Service) buildAccountOverviews(
	accounts []models.SocialAccount,
	stateByID map[string]models.AnalyticsSyncState,
	history map[string][]SeriesPoint,
	summary *Summary,
) []AccountOverview {
	overviews := make([]AccountOverview, 0, len(accounts))
	for _, account := range accounts {
		overview := s.buildAccountOverview(account, stateByID[stateID(subjectAccount, account.ID)])
		overview.FollowerSeries, overview.FollowerDelta = followerSeriesDelta(history[account.ID])
		addFollowerSummary(&summary.Followers, overview)
		overviews = append(overviews, overview)
	}
	return overviews
}

func (s *Service) buildAccountOverview(account models.SocialAccount, state models.AnalyticsSyncState) AccountOverview {
	overview := AccountOverview{
		ID:                   account.ID,
		Platform:             account.Platform,
		Username:             account.AccountUsername,
		AvatarURL:            account.AccountAvatarURL,
		Status:               string(platform.AnalyticsStatusPending),
		Metrics:              platform.AnalyticsValues{},
		MetricMetadata:       map[string]platform.AnalyticsMetricMetadata{},
		FollowerSeries:       []SeriesPoint{},
		MissingAccountScopes: []string{},
		MissingContentScopes: []string{},
	}
	adapter := s.analyticsAdapter(account)
	if adapter == nil {
		overview.Status = string(platform.AnalyticsStatusUnsupported)
		overview.ErrorMessage = "Analytics are not available for this provider."
	} else {
		applyAnalyticsSupport(&overview, account, analyticsSupportForAccount(adapter, account))
	}
	if state.ID != "" {
		overview.Status = state.Status
		overview.ErrorCode = state.ErrorCode
		overview.ErrorMessage = state.ErrorMessage
		overview.LastSyncedAt = state.LastSuccessAt
		overview.NextSyncAt = state.NextSyncAt
		overview.Stale = analyticsStateStale(state, s.now())
		overview.Metrics, overview.MetricMetadata = decodeAnalyticsMetrics(
			state.MetricsJSON,
			state.MetricMetadataJSON,
			platform.AnalyticsMetricSubjectAccount,
			state.Platform,
		)
	}
	return overview
}

func applyAnalyticsSupport(overview *AccountOverview, account models.SocialAccount, support platform.AnalyticsSupport) {
	overview.AccountSupported = support.Account
	overview.ContentSupported = support.Content
	overview.MissingAccountScopes = platform.MissingAnalyticsScopes(account.GrantedScopes, support.AccountRequiredScopes)
	overview.MissingContentScopes = platform.MissingAnalyticsScopes(account.GrantedScopes, support.ContentRequiredScopes)
	if !support.Account {
		overview.Status = string(platform.AnalyticsStatusUnsupported)
		overview.ErrorMessage = support.AccountUnavailable
		return
	}
	if len(overview.MissingAccountScopes) > 0 {
		overview.Status = string(platform.AnalyticsStatusPermissionRequired)
		overview.ErrorMessage = missingScopeMessage(overview.MissingAccountScopes)
	}
}

func addFollowerSummary(summary *MetricSummary, overview AccountOverview) {
	if followers, ok := compatibleCountMetricValue(
		overview.Metrics,
		overview.MetricMetadata,
		platform.MetricFollowers,
		platform.AnalyticsMetricAggregationCurrentSnapshot,
	); ok {
		summary.Value += followers
		summary.Measured++
	}
	if overview.FollowerDelta == nil {
		return
	}
	if summary.Delta == nil {
		summary.Delta = new(int64)
	}
	*summary.Delta += *overview.FollowerDelta
}

func buildContentOverviews(
	renditions []models.Rendition,
	publicationByID map[string]models.Publication,
	accountByID map[string]models.SocialAccount,
	stateByID map[string]models.AnalyticsSyncState,
	now time.Time,
) []ContentOverview {
	content := make([]ContentOverview, 0, len(renditions))
	for _, rendition := range renditions {
		publication, publicationExists := publicationByID[rendition.PublicationID]
		account, accountExists := accountByID[rendition.SocialAccountID]
		if !publicationExists || !accountExists {
			continue
		}
		state := stateByID[stateID(subjectRendition, rendition.ID)]
		if state.Status == string(platform.AnalyticsStatusNotFound) {
			continue
		}
		item := buildContentOverview(
			rendition,
			publication,
			account,
			state,
			now,
		)
		item.Engagement = projectedContentEngagement(item.Metrics, item.MetricMetadata)
		content = append(content, item)
	}
	sort.SliceStable(content, func(i, j int) bool {
		if content[i].Engagement != content[j].Engagement {
			return content[i].Engagement > content[j].Engagement
		}
		left, _ := compatibleCountMetricValue(content[i].Metrics, content[i].MetricMetadata, platform.MetricViews, platform.AnalyticsMetricAggregationLifetimeTotal)
		right, _ := compatibleCountMetricValue(content[j].Metrics, content[j].MetricMetadata, platform.MetricViews, platform.AnalyticsMetricAggregationLifetimeTotal)
		return left > right
	})
	return content
}

func buildContentOverview(
	rendition models.Rendition,
	publication models.Publication,
	account models.SocialAccount,
	state models.AnalyticsSyncState,
	now time.Time,
) ContentOverview {
	externalURL := rendition.ExternalURL
	if !platform.IsSafeContentURL(externalURL) {
		externalURL = ""
	}
	item := ContentOverview{
		Reference: ContentReference{
			Type: string(platform.AccountContentOriginOpenPost), PublicationID: publication.ID, RenditionID: rendition.ID,
		},
		PublicationID:      publication.ID,
		RenditionID:        rendition.ID,
		Title:              publication.Title,
		Excerpt:            textutil.FirstNonEmpty(publication.SourceText, publication.SourceContent),
		ContentProfile:     rendition.Profile,
		Platform:           rendition.Platform,
		AccountID:          account.ID,
		Username:           account.AccountUsername,
		ExternalURL:        externalURL,
		PublishedAt:        channelPublishedAt(rendition, publication),
		Status:             string(platform.AnalyticsStatusPending),
		MetricAvailability: "pending",
		Metrics:            platform.AnalyticsValues{},
		MetricMetadata:     map[string]platform.AnalyticsMetricMetadata{},
	}
	if state.ID != "" {
		item.Status = state.Status
		item.ErrorCode = state.ErrorCode
		item.ErrorMessage = state.ErrorMessage
		item.LastSyncedAt = state.LastSuccessAt
		item.CollectedAt = state.LastSuccessAt
		item.NextSyncAt = state.NextSyncAt
		item.Stale = analyticsStateStale(state, now)
		item.Metrics, item.MetricMetadata = decodeAnalyticsMetrics(
			state.MetricsJSON,
			state.MetricMetadataJSON,
			platform.AnalyticsMetricSubjectContent,
			state.Platform,
		)
		item.MetricAvailability = metricAvailability(item.Status, item.Metrics, item.MetricMetadata)
	}
	return item
}

func analyticsStateStale(state models.AnalyticsSyncState, now time.Time) bool {
	return !state.LastSuccessAt.IsZero() && !state.NextSyncAt.IsZero() && now.After(state.NextSyncAt)
}

func buildPublicationOverviews(content []ContentOverview) []PublicationOverview {
	byID := make(map[string]*PublicationOverview)
	order := make([]string, 0)
	for _, item := range content {
		publication := byID[item.PublicationID]
		if publication == nil {
			publication = &PublicationOverview{
				PublicationID: item.PublicationID,
				Title:         item.Title,
				Excerpt:       item.Excerpt,
				PublishedAt:   item.PublishedAt,
				Metrics:       platform.AnalyticsValues{},
				Measured:      map[string]int{},
				Renditions:    []ContentOverview{},
			}
			byID[item.PublicationID] = publication
			order = append(order, item.PublicationID)
		}
		publication.Renditions = append(publication.Renditions, item)
		if item.PublishedAt.Before(publication.PublishedAt) {
			publication.PublishedAt = item.PublishedAt
		}
		addVisibility(&publication.Visibility, projectedVisibility(item))
		compatible := compatibleContentValues(item.Metrics, item.MetricMetadata)
		publication.Engagement += platform.EngagementTotal(compatible)
		if platform.HasEngagementMetric(compatible) {
			publication.EngagementMeasured++
		}
		for metric, value := range compatible {
			publication.Metrics[metric] += value
			publication.Measured[metric]++
		}
		if item.LastSyncedAt.After(publication.LastSyncedAt) {
			publication.LastSyncedAt = item.LastSyncedAt
		}
	}
	publications := make([]PublicationOverview, 0, len(order))
	for _, id := range order {
		publication := byID[id]
		sort.SliceStable(publication.Renditions, func(i, j int) bool {
			if publication.Renditions[i].Platform != publication.Renditions[j].Platform {
				return publication.Renditions[i].Platform < publication.Renditions[j].Platform
			}
			return publication.Renditions[i].Username < publication.Renditions[j].Username
		})
		publications = append(publications, *publication)
	}
	sort.SliceStable(publications, func(i, j int) bool {
		if publications[i].Engagement != publications[j].Engagement {
			return publications[i].Engagement > publications[j].Engagement
		}
		if publications[i].Metrics[platform.MetricViews] != publications[j].Metrics[platform.MetricViews] {
			return publications[i].Metrics[platform.MetricViews] > publications[j].Metrics[platform.MetricViews]
		}
		if !publications[i].PublishedAt.Equal(publications[j].PublishedAt) {
			return publications[i].PublishedAt.After(publications[j].PublishedAt)
		}
		return publications[i].PublicationID < publications[j].PublicationID
	})
	return publications
}

type overviewCursor struct {
	WorkspaceID string    `json:"workspace_id"`
	Offset      int       `json:"offset"`
	AccountID   string    `json:"account_id"`
	AccountIDs  []string  `json:"account_ids,omitempty"`
	TagIDs      []string  `json:"tag_ids,omitempty"`
	Sort        string    `json:"sort"`
	Days        int       `json:"days"`
	From        string    `json:"from,omitempty"`
	To          string    `json:"to,omitempty"`
	Revision    string    `json:"revision"`
	RangeEnd    time.Time `json:"range_end,omitempty,omitzero"`
}

func overviewPopulationRevision(content []ContentOverview) string {
	encoded, _ := json.Marshal(content)
	digest := sha256.Sum256(encoded)
	return hex.EncodeToString(digest[:])
}

func combinedFollowerSeries(accounts []AccountOverview) []SeriesPoint {
	series := make([][]SeriesPoint, 0, len(accounts))
	for _, account := range accounts {
		series = append(series, account.FollowerSeries)
	}
	return sumSeries(series)
}

// sumSeries adds up series read on different days. Each keeps its last value
// until its next one.
func sumSeries(series [][]SeriesPoint) []SeriesPoint {
	dateSet := map[string]struct{}{}
	for _, points := range series {
		for _, point := range points {
			dateSet[point.Date] = struct{}{}
		}
	}
	dates := make([]string, 0, len(dateSet))
	for date := range dateSet {
		dates = append(dates, date)
	}
	sort.Strings(dates)

	indexes := make([]int, len(series))
	result := make([]SeriesPoint, 0, len(dates))
	for _, date := range dates {
		var total int64
		for index, points := range series {
			for indexes[index] < len(points) && points[indexes[index]].Date <= date {
				indexes[index]++
			}
			if indexes[index] > 0 {
				total += points[indexes[index]-1].Value
			}
		}
		result = append(result, SeriesPoint{Date: date, Value: total})
	}
	return result
}

func followerSeriesDelta(points []SeriesPoint) ([]SeriesPoint, *int64) {
	if points == nil {
		points = []SeriesPoint{}
	}
	if len(points) < 2 {
		return points, nil
	}
	delta := points[len(points)-1].Value - points[0].Value
	return points, &delta
}

func decodeAnalyticsValues(raw string) platform.AnalyticsValues {
	values := platform.AnalyticsValues{}
	if json.Unmarshal([]byte(raw), &values) != nil {
		return platform.AnalyticsValues{}
	}
	return values
}

func addMeasuredSummary(summary *MetricSummary, values platform.AnalyticsValues, metric string) {
	value, ok := values[metric]
	if !ok {
		return
	}
	summary.Value += value
	summary.Measured++
}

// loadManagedContent returns one entry per published destination output in
// range. A publication with three successfully published destinations yields
// three entries. One that failed or still waits on another day yields none and
// takes nothing from the others. Callers needing the post-level count use
// uniquePublicationCount over the result (exposed as PublicationTotal).
func (s *Service) loadManagedContent(
	ctx context.Context,
	workspaceID string,
	start, end time.Time,
	accountIDs, tagIDs []string,
	accountByID map[string]models.SocialAccount,
	now time.Time,
) ([]ContentOverview, error) {
	var renditions []models.Rendition
	query := s.db.NewSelect().Model(&renditions).
		Join("JOIN publications AS publication ON publication.id = rendition.publication_id").
		Where("publication.workspace_id = ?", workspaceID).
		Where("rendition.status = ?", models.RenditionStatusPublished).
		Where(renditionPublishedSQL+" >= ?", start).
		Where(renditionPublishedSQL+" < ?", end)
	if len(accountIDs) > 0 {
		query = query.Where("rendition.social_account_id IN (?)", bun.List(accountIDs))
	}
	if len(tagIDs) > 0 {
		query = query.Where("rendition.publication_id IN (SELECT publication_id FROM publication_tags WHERE tag_id IN (?))", bun.List(tagIDs))
	}
	if err := query.Scan(ctx); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("load managed whole-account content: %w", err)
	}
	publicationIDs := make([]string, 0, len(renditions))
	for _, rendition := range renditions {
		publicationIDs = append(publicationIDs, rendition.PublicationID)
	}
	publicationByID, err := s.loadOverviewPublicationsByID(ctx, publicationIDs)
	if err != nil {
		return nil, err
	}
	states, err := s.loadOverviewRenditionStates(ctx, workspaceID, renditions)
	if err != nil {
		return nil, err
	}
	return buildContentOverviews(renditions, publicationByID, accountByID, states, now), nil
}

// summarizeWholeAccountContent sets Summary.Published to the number of
// published destination outputs (len(content)), not the number of
// publications. See loadManagedContent and Summary.Published.
func summarizeWholeAccountContent(content []ContentOverview) Summary {
	summary := Summary{Published: len(content)}
	for _, item := range content {
		visibility := projectedVisibility(item)
		addVisibility(&summary.Visibility, visibility)
		compatible := compatibleContentValues(item.Metrics, item.MetricMetadata)
		summary.Engagement.Value += platform.EngagementTotal(compatible)
		if platform.HasEngagementMetric(compatible) {
			summary.Engagement.Measured++
			addRatedEngagement(&summary.RatedEngagement, visibility, compatible)
			addVisibility(&summary.RatedVisibility, visibility)
		}
		addMeasuredSummary(&summary.Views, compatible, platform.MetricViews)
		addMeasuredSummary(&summary.Impressions, compatible, platform.MetricImpressions)
		addMeasuredSummary(&summary.Reach, compatible, platform.MetricReach)
		addPostmovoSummary(&summary, item.Metrics, item.MetricMetadata)
	}
	return summary
}

func uniquePublicationCount(content []ContentOverview) int {
	ids := make(map[string]struct{})
	for _, item := range content {
		if item.PublicationID != "" {
			ids[item.PublicationID] = struct{}{}
		}
	}
	return len(ids)
}

func orderContentOverviews(content []ContentOverview, order string) {
	sort.SliceStable(content, func(i, j int) bool {
		left, right := content[i], content[j]
		leftKnown, rightKnown := contentMetricKnown(left, order), contentMetricKnown(right, order)
		if leftKnown != rightKnown {
			return leftKnown
		}
		switch order {
		case "visibility":
			if left.Visibility != nil && right.Visibility != nil && left.Visibility.Value != right.Visibility.Value {
				return left.Visibility.Value > right.Visibility.Value
			}
		case "newest":
			if !left.PublishedAt.Equal(right.PublishedAt) {
				return left.PublishedAt.After(right.PublishedAt)
			}
		case "views":
			leftViews, _ := compatibleCountMetricValue(left.Metrics, left.MetricMetadata, platform.MetricViews, platform.AnalyticsMetricAggregationLifetimeTotal)
			rightViews, _ := compatibleCountMetricValue(right.Metrics, right.MetricMetadata, platform.MetricViews, platform.AnalyticsMetricAggregationLifetimeTotal)
			if leftViews != rightViews {
				return leftViews > rightViews
			}
		case "likes", "comments", "engagement_rate":
			leftValue, _ := postmovoContentSortValue(left, order)
			rightValue, _ := postmovoContentSortValue(right, order)
			if leftValue != rightValue {
				return leftValue > rightValue
			}
		default:
			if left.Engagement != right.Engagement {
				return left.Engagement > right.Engagement
			}
		}
		if !left.PublishedAt.Equal(right.PublishedAt) {
			return left.PublishedAt.After(right.PublishedAt)
		}
		return contentIdentity(left) < contentIdentity(right)
	})
}

func contentIdentity(item ContentOverview) string {
	return "openpost:" + item.Reference.RenditionID
}

func metricAvailability(
	status string,
	values platform.AnalyticsValues,
	metadata map[string]platform.AnalyticsMetricMetadata,
) string {
	for metric := range values {
		if _, described := metadata[metric]; described {
			return "available"
		}
	}
	if status == "" || status == string(platform.AnalyticsStatusPending) {
		return "pending"
	}
	return "unavailable"
}

func normalizedOverviewAccountIDs(accountID string, accountIDs []string) []string {
	seen := map[string]bool{}
	ids := make([]string, 0, len(accountIDs)+1)
	for _, id := range append([]string{accountID}, accountIDs...) {
		if id = strings.TrimSpace(id); id != "" && !seen[id] {
			seen[id] = true
			ids = append(ids, id)
		}
	}
	sort.Strings(ids)
	return ids
}

func filterOverviewAccounts(accounts []AccountOverview, ids []string) []AccountOverview {
	if len(ids) == 0 {
		return accounts
	}
	selected := map[string]bool{}
	for _, id := range ids {
		selected[id] = true
	}
	result := make([]AccountOverview, 0, len(ids))
	for _, account := range accounts {
		if selected[account.ID] {
			result = append(result, account)
		}
	}
	return result
}

func selectedFollowerSummary(accounts []AccountOverview) MetricSummary {
	result := MetricSummary{}
	for _, account := range accounts {
		addFollowerSummary(&result, account)
	}
	return result
}

// admitOverviewRead validates the requested read and removes expired provider
// copies before they can enter a report or export projection.
func (s *Service) admitOverviewRead(ctx context.Context, workspaceID string, days int, options OverviewOptions) error {
	if err := ValidateRange(days, options.From, options.To); err != nil {
		return err
	}
	if options.Unpaged && options.Cursor != "" {
		return ErrInvalidOverviewCursor
	}
	return dataretention.PurgeYouTube(ctx, s.db, s.now(), workspaceID, "")
}
