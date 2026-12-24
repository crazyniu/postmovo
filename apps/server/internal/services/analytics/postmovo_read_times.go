package analytics

// PostMovo fork: when a post's numbers are read. A video keeps collecting
// views for months, so a post is read often while it is new and ever more
// rarely afterwards.

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/platform"
	"github.com/uptrace/bun"
)

const (
	day       = 24 * time.Hour
	firstWeek = 7 * day
	firstYear = 365 * day
	// longestPause stays below the 22 days for which YouTube's numbers may be
	// kept without renewing them (dataretention.YouTubeCacheAge).
	longestPause = 20 * day
	// laterReadsPerSweep spreads the older posts of a large Workspace over
	// several sweeps. Those that waited longest come first.
	laterReadsPerSweep = 100
)

// renditionPublishedSQL is when one channel's copy of a post went out. The
// channels of a post can go out on different days, and some can fail.
const renditionPublishedSQL = "COALESCE(rendition.published_at, publication.actual_run_at, publication.updated_at)"

func channelPublishedAt(rendition models.Rendition, publication models.Publication) time.Time {
	switch {
	case !rendition.PublishedAt.IsZero():
		return rendition.PublishedAt
	case !publication.ActualRunAt.IsZero():
		return publication.ActualRunAt
	default:
		return publication.UpdatedAt
	}
}

func (s *Service) renditionPublishedAt(ctx context.Context, rendition models.Rendition) (time.Time, error) {
	if !rendition.PublishedAt.IsZero() {
		return rendition.PublishedAt, nil
	}
	var publication models.Publication
	if err := s.db.NewSelect().Model(&publication).Column("actual_run_at", "updated_at").Where("id = ?", rendition.PublicationID).Scan(ctx); err != nil {
		return time.Time{}, fmt.Errorf("load analytics publication time: %w", err)
	}
	return channelPublishedAt(rendition, publication), nil
}

// readEnds lists the networks whose posts are not simply read for a year.
var readEnds = map[string]time.Duration{
	// Every read of a post on X is paid for.
	"x": firstWeek,
	// Pinterest reports at most the last 90 days.
	"pinterest": platform.PinterestAnalyticsMaxWindow,
	// YouTube's numbers must be deleted once they are no longer renewed.
	"youtube": 100 * firstYear,
}

func isStory(rendition models.Rendition) bool {
	return rendition.Profile == "story" || strings.HasSuffix(rendition.OutputProfile, ".story")
}

// readsEnd is how long after going out a post's numbers are read.
func readsEnd(rendition models.Rendition) time.Duration {
	if isStory(rendition) {
		return day
	}
	if end, ok := readEnds[rendition.Platform]; ok {
		return end
	}
	return firstYear
}

// pastNetworkWindow reports a post its network no longer answers for: a story
// after its day, a Pin after 90 days. Asking anyway would replace its last
// numbers with a failure.
func pastNetworkWindow(rendition models.Rendition, age time.Duration) bool {
	return (isStory(rendition) || rendition.Platform == "pinterest") && age >= readsEnd(rendition)
}

// firstRead is how long after going out a post is read for the first time.
// Every read on X is paid for: a post there is read after three hours, a day
// later and three days after that.
func firstRead(rendition models.Rendition) time.Duration {
	if rendition.Platform == "x" {
		return 3 * time.Hour
	}
	return 0
}

// channelCadence is the pause after reading the numbers of a channel.
func channelCadence(network string) time.Duration {
	if network == "x" {
		return 3 * day
	}
	return accountCadence
}

// readsNetwork reports whether the numbers of an account are read. Those on X
// are only for a plan with posts there.
func (s *Service) readsNetwork(ctx context.Context, account models.SocialAccount) (bool, error) {
	source, ok := s.featureGate.(interface{ Plans() any })
	if !ok || account.Platform != "x" {
		return true, nil
	}
	plans, ok := source.Plans().(interface {
		ReadsX(ctx context.Context, workspaceID string) (bool, error)
	})
	if !ok {
		return true, nil
	}
	return plans.ReadsX(ctx, account.WorkspaceID)
}

// contentCadence is the pause after reading a post of this age, and zero after
// its last read.
func contentCadence(rendition models.Rendition, age time.Duration) time.Duration {
	pause := 14 * day
	switch {
	case rendition.Platform == "x" && age < 12*time.Hour:
		pause = day
	case rendition.Platform == "x":
		pause = 3 * day
	case age < 6*time.Hour:
		pause = time.Hour
	case age < day:
		pause = 3 * time.Hour
	case age < 3*day:
		pause = 12 * time.Hour
	case age < firstWeek:
		pause = day
	case age < 30*day:
		pause = 3 * day
	}
	if age+pause >= readsEnd(rendition) {
		return 0
	}
	return pause
}

// restingPause is the pause after numbers that stayed the same `streak` times.
// It doubles only once: days can pass before anybody finds a small channel's
// video. A channel and a post in its first week are read at least once a day,
// and nothing so rarely that its numbers outlive the time they may be kept.
func restingPause(network string, pause time.Duration, streak int) time.Duration {
	switch {
	case streak == 0:
		return pause
	case network == "x":
		// Every read is paid for.
		return min(pause<<min(streak, 3), longestPause)
	case pause <= day:
		return min(2*pause, day)
	default:
		return min(2*pause, longestPause)
	}
}

// listLaterRenditions finds the posts older than a week whose numbers are due.
func (s *Service) listLaterRenditions(ctx context.Context, workspaceID string, accounts []models.SocialAccount, now time.Time) ([]models.Rendition, error) {
	readable := make([]string, 0, len(accounts))
	for _, account := range accounts {
		if _, reason := s.contentAdapter(ctx, account); reason == nil {
			readable = append(readable, account.ID)
		}
	}
	if len(readable) == 0 {
		return nil, nil
	}
	networks := slices.Sorted(maps.Keys(readEnds))
	var renditions []models.Rendition
	query := s.db.NewSelect().Model(&renditions).
		Join("JOIN publications AS publication ON publication.id = rendition.publication_id").
		Join("LEFT JOIN analytics_sync_states AS state ON state.id = ? || rendition.id", stateID(subjectRendition, "")).
		Where("publication.workspace_id = ?", workspaceID).
		Where("rendition.social_account_id IN (?)", bun.List(readable)).
		Where("rendition.status = ?", models.RenditionStatusPublished).
		Where("rendition.delivery_mode = ?", models.DeliveryAutomatic).
		Where("rendition.profile <> 'story' AND rendition.output_profile NOT LIKE '%.story'").
		Where("(state.id IS NULL OR state.next_sync_at <= ?)", now).
		Where(renditionPublishedSQL+" < ?", now.Add(-firstWeek)).
		Where("(rendition.platform IN (?) OR "+renditionPublishedSQL+" > ?)", bun.List(networks), now.Add(-firstYear)).
		OrderExpr("state.next_sync_at ASC NULLS FIRST, rendition.id").
		Limit(laterReadsPerSweep)
	for _, network := range networks {
		query = query.Where("(rendition.platform <> ? OR "+renditionPublishedSQL+" > ?)", network, now.Add(-readEnds[network]))
	}
	if err := query.Scan(ctx); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("list later analytics renditions: %w", err)
	}
	return renditions, nil
}

// unavailableReason says why an account's posts give no numbers.
type unavailableReason struct {
	status        platform.AnalyticsStatus
	code, message string
}

// contentAdapter returns what reads the numbers of an account's posts, or why
// nothing can.
func (s *Service) contentAdapter(ctx context.Context, account models.SocialAccount) (platform.AnalyticsAdapter, *unavailableReason) {
	if !s.isAnalyticsEnabled(ctx, account.ID) {
		return nil, &unavailableReason{platform.AnalyticsStatusPermissionRequired, "feature_disabled", "Analytics is disabled for this account."}
	}
	if !s.isProviderOperationEnabled(ctx, account) {
		return nil, &unavailableReason{platform.AnalyticsStatusPermissionRequired, "provider_readiness_blocked", "Provider analytics readiness is disabled."}
	}
	adapter := s.analyticsAdapter(account)
	if adapter == nil {
		return nil, &unavailableReason{platform.AnalyticsStatusUnsupported, "analytics_not_supported", "This provider does not expose content analytics in PostMovo."}
	}
	support := analyticsSupportForAccount(adapter, account)
	if !support.Content {
		return nil, &unavailableReason{platform.AnalyticsStatusUnsupported, "content_analytics_not_supported", support.ContentUnavailable}
	}
	if missing := platform.MissingAnalyticsScopes(account.GrantedScopes, support.ContentRequiredScopes); len(missing) > 0 {
		return nil, &unavailableReason{platform.AnalyticsStatusPermissionRequired, "missing_scope", missingScopeMessage(missing)}
	}
	return adapter, nil
}
