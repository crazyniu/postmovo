// Package accountfeatures decides whether a connected account reads its
// comments and its insights.
package accountfeatures

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"

	"github.com/uptrace/bun"

	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/platform"
)

const (
	FeatureEngagement = "engagement"
	FeatureAnalytics  = "analytics"
)

var (
	ErrAccountNotFound = errors.New("account not found")
	ErrUnknownFeature  = errors.New("unknown feature")
)

type PlanPolicy interface {
	Allowed(ctx context.Context, workspaceID, feature string) (bool, error)
}

// engagementSupporter is the minimal seam required to derive engagement availability.
// It avoids pulling the full EngagementAdapter (CommentAdapter + Support) into the
// feature resolver so test fakes can stay adapter-derived without unreachable methods.
type engagementSupporter interface {
	EngagementSupport() platform.EngagementSupport
}

type Service struct {
	ConnectionFeatures platform.FeatureResolver
	db                 bun.IDB
	providersMu        sync.RWMutex
	providers          map[string]platform.Adapter
	analyticsSources   map[string]platform.AnalyticsAdapter
	planPolicy         PlanPolicy
}

func NewService(db bun.IDB, providers map[string]platform.Adapter, policy PlanPolicy) *Service {
	providerSnapshot := make(map[string]platform.Adapter, len(providers))
	for name, adapter := range providers {
		providerSnapshot[name] = adapter
	}
	return &Service{
		db:               db,
		providers:        providerSnapshot,
		analyticsSources: make(map[string]platform.AnalyticsAdapter),
		planPolicy:       policy,
	}
}

func (s *Service) SetAnalyticsSource(name string, adapter platform.AnalyticsAdapter) {
	if adapter != nil {
		s.analyticsSources[strings.ToLower(strings.TrimSpace(name))] = adapter
	}
}

func (s *Service) SetProvider(name string, adapter platform.Adapter) {
	s.providersMu.Lock()
	defer s.providersMu.Unlock()
	s.providers[name] = adapter
}

// IsEffectiveEnabled combines the stored choice, what the network offers, the
// permissions the account granted and the plan.
func (s *Service) IsEffectiveEnabled(ctx context.Context, accountID, feature string) (bool, error) {
	feature = strings.TrimSpace(feature)
	if feature != FeatureEngagement && feature != FeatureAnalytics {
		return false, fmt.Errorf("%w: %q", ErrUnknownFeature, feature)
	}
	var account models.SocialAccount
	if err := s.db.NewSelect().Model(&account).Where("id = ?", accountID).Scan(ctx); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return false, fmt.Errorf("%w: %s", ErrAccountNotFound, accountID)
		}
		return false, err
	}
	// As in Buffer, a connected channel reads its comments and insights until
	// a stored choice turns them off.
	turnedOff, err := s.db.NewSelect().Model((*models.AccountFeature)(nil)).
		Where("social_account_id = ? AND feature = ? AND NOT enabled", account.ID, feature).Exists(ctx)
	if err != nil || turnedOff {
		return false, err
	}
	if !s.available(account, feature) {
		return false, nil
	}
	if s.planPolicy == nil {
		return true, nil
	}
	return s.planPolicy.Allowed(ctx, account.WorkspaceID, feature)
}

// available reports whether the account's network offers the feature with the
// permissions the account granted.
func (s *Service) available(account models.SocialAccount, feature string) bool {
	var adapter any
	switch {
	case account.PublishingConnectionID != "":
		adapter = s.ConnectionFeatures.For(account)
	case feature == FeatureAnalytics && s.analyticsSources[strings.ToLower(strings.TrimSpace(account.Platform))] != nil:
		adapter = s.analyticsSources[strings.ToLower(strings.TrimSpace(account.Platform))]
	default:
		provider, ok := s.resolveAdapter(platform.AccountProviderKey(account.Platform, account.InstanceURL, account.CapabilityState))
		if !ok || provider == nil {
			return false
		}
		adapter = provider
	}
	if feature == FeatureEngagement {
		return engagementAvailable(account, adapter)
	}
	return analyticsAvailable(account, adapter)
}

func (s *Service) resolveAdapter(providerKey string) (platform.Adapter, bool) {
	s.providersMu.RLock()
	defer s.providersMu.RUnlock()
	adapter, ok := s.providers[providerKey]
	if ok {
		return adapter, true
	}
	if prefix, _, ok := strings.Cut(providerKey, ":"); ok {
		for k, v := range s.providers {
			if k == prefix || strings.HasPrefix(k, prefix+":") {
				return v, true
			}
		}
	}
	return nil, false
}

func engagementAvailable(account models.SocialAccount, adapter any) bool {
	if comments, ok := adapter.(engagementSupporter); ok {
		support := comments.EngagementSupport()
		if support.Enabled && scopesGranted(account.GrantedScopes, support.RequiredScopes) {
			return true
		}
	}
	if activity, ok := adapter.(platform.AccountActivityAdapter); ok {
		for _, feed := range activity.AccountActivitySupport() {
			if scopesGranted(account.GrantedScopes, feed.RequiredScopes) {
				return true
			}
		}
	}
	return false
}

func analyticsAvailable(account models.SocialAccount, adapter any) bool {
	source, ok := adapter.(platform.AnalyticsAdapter)
	if !ok {
		return false
	}
	support := source.AnalyticsSupport()
	if resolver, ok := adapter.(platform.AccountAnalyticsSupportResolver); ok {
		var capabilityState map[string]string
		_ = json.Unmarshal([]byte(account.CapabilityState), &capabilityState)
		support = resolver.AnalyticsSupportForAccount(platform.AnalyticsAccountContext{
			AccountID:       account.AccountID,
			GrantedScopes:   account.GrantedScopes,
			CapabilityState: capabilityState,
		})
	}
	return (support.Account || support.Content) &&
		scopesGranted(account.GrantedScopes, support.AccountRequiredScopes) &&
		scopesGranted(account.GrantedScopes, support.ContentRequiredScopes)
}

func scopesGranted(granted string, required []string) bool {
	scopes := strings.FieldsFunc(granted, func(r rune) bool { return r == ' ' || r == ',' || r == ';' })
	return !slices.ContainsFunc(required, func(scope string) bool { return !slices.Contains(scopes, scope) })
}

// IsEffectiveEnabledWithDB evaluates admission inside the caller's transaction.
// Opening a second connection here would hold an extra pooled connection
// while the caller's transaction is open and would not see its uncommitted writes.
func (s *Service) IsEffectiveEnabledWithDB(ctx context.Context, db bun.IDB, accountID, feature string) (bool, error) {
	s.providersMu.RLock()
	policy := s.planPolicy
	if scoped, ok := policy.(interface{ WithDB(bun.IDB) PlanPolicy }); ok {
		policy = scoped.WithDB(db)
	}
	scoped := NewService(db, s.providers, policy)
	s.providersMu.RUnlock()
	scoped.ConnectionFeatures = s.ConnectionFeatures
	for name, source := range s.analyticsSources {
		scoped.analyticsSources[name] = source
	}
	return scoped.IsEffectiveEnabled(ctx, accountID, feature)
}
