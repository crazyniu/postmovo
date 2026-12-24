package accountpreflight

// PostMovo fork: the name a network shows for an account. Accounts connected
// before PostMovo kept it get theirs here, a few with every account check.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/platform"
)

const namesPerRun = 10

// fillDisplayNames asks once per account. Whatever goes wrong, the username
// stands in, so a broken account isn't asked again; reconnecting or refreshing
// it brings the real name. YouTube's own daily refresh keeps its names.
func (s *Service) fillDisplayNames(ctx context.Context) error {
	var accounts []models.SocialAccount
	if err := s.db.NewSelect().Model(&accounts).
		Where("is_active = ? AND display_name = '' AND account_username <> '' AND platform <> ?", true, "youtube").
		Order("created_at ASC").Limit(namesPerRun).Scan(ctx); err != nil {
		return fmt.Errorf("list accounts without a display name: %w", err)
	}
	var failed error
	for _, account := range accounts {
		name := s.fetchDisplayName(ctx, account)
		if name == "" {
			name = account.AccountUsername
		}
		if _, err := s.db.NewUpdate().Model((*models.SocialAccount)(nil)).
			Set("display_name = ?", name).
			Where("id = ? AND display_name = ''", account.ID).Exec(ctx); err != nil {
			failed = errors.Join(failed, fmt.Errorf("store an account's display name: %w", err))
		}
	}
	return failed
}

func (s *Service) fetchDisplayName(ctx context.Context, account models.SocialAccount) string {
	adapter := s.provider(upcomingCandidate{
		Platform: account.Platform, InstanceURL: account.InstanceURL, CapabilityState: account.CapabilityState,
	})
	if adapter == nil || s.tokens == nil {
		return ""
	}
	ctx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()
	token, err := s.tokens.GetValidAccessToken(ctx, account.ID)
	if err != nil {
		return ""
	}
	profile, err := accountProfile(ctx, adapter, token, account)
	// A Page or company answers GetProfile with the person who manages it.
	if err != nil || profile == nil || strings.TrimSpace(profile.ID) != strings.TrimSpace(account.AccountID) {
		return ""
	}
	return strings.TrimSpace(profile.DisplayName)
}

func accountProfile(ctx context.Context, adapter platform.Adapter, token string, account models.SocialAccount) (*platform.UserProfile, error) {
	refresher, ok := adapter.(platform.AccountMetadataRefresher)
	if !ok {
		return adapter.GetProfile(ctx, token)
	}
	state := map[string]string{}
	_ = json.Unmarshal([]byte(account.CapabilityState), &state)
	return refresher.RefreshAccountMetadata(ctx, token, platform.AccountMetadataRequest{
		AccountID: account.AccountID, CapabilityState: state,
	})
}
