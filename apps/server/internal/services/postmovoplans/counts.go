package postmovoplans

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

// Count limits, as Buffer's pricing page: the Free plan holds 100 ideas, every
// plan holds 250 tags, and a person keeps 1, 3 or 5 API keys and as many app
// clients on Free, Essentials and Team.
const (
	FreeIdeas         = 100
	MaxTags           = 250
	FreeAPIKeys       = 1
	EssentialsAPIKeys = 3
	TeamAPIKeys       = 5
)

// CheckIdeas rejects another idea when the workspace's organization already
// holds as many as its plan allows.
func (s *Service) CheckIdeas(ctx context.Context, workspaceID string) error {
	standing, err := s.StandingOfWorkspace(ctx, workspaceID)
	if errors.Is(err, ErrNoOrganization) || errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	if standing.Limits.Ideas == Unlimited {
		return nil
	}
	held, err := s.db.NewSelect().TableExpr("scratchpad_items AS idea").
		Join("JOIN workspaces AS workspace ON workspace.id = idea.workspace_id").
		Where("workspace.organization_id = ?", standing.OrganizationID).Count(ctx)
	if err != nil {
		return fmt.Errorf("counting ideas: %w", err)
	}
	if held >= standing.Limits.Ideas {
		return &LimitError{Message: fmt.Sprintf("The Free plan holds %d ideas. Delete some, start the free trial or upgrade to keep more.", standing.Limits.Ideas)}
	}
	return nil
}

// CheckTags rejects another tag when the workspace's organization holds 250.
func (s *Service) CheckTags(ctx context.Context, workspaceID string) error {
	organizationID, err := s.OrganizationOfWorkspace(ctx, workspaceID)
	if errors.Is(err, ErrNoOrganization) || errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	held, err := s.db.NewSelect().TableExpr("content_tags AS tag").
		Join("JOIN workspaces AS workspace ON workspace.id = tag.workspace_id").
		Where("workspace.organization_id = ?", organizationID).Count(ctx)
	if err != nil {
		return fmt.Errorf("counting tags: %w", err)
	}
	if held >= MaxTags {
		return &LimitError{Message: fmt.Sprintf("You can keep %d tags. Delete one to add another.", MaxTags)}
	}
	return nil
}

// CheckAPIKeys rejects another API key when the person already has as many
// working ones as their plan allows. Tokens an app or an AI assistant was
// granted are not API keys.
func (s *Service) CheckAPIKeys(ctx context.Context, userID string) error {
	standing, err := s.StandingOfUser(ctx, userID)
	if err != nil {
		return err
	}
	held, err := s.db.NewSelect().TableExpr("api_tokens AS token").
		Where("token.user_id = ? AND token.client_id = '' AND token.revoked_at IS NULL", userID).
		Where("token.scope NOT LIKE 'mcp:%'").
		Where("(token.expires_at IS NULL OR token.expires_at > ?)", s.now()).Count(ctx)
	if err != nil {
		return fmt.Errorf("counting API keys: %w", err)
	}
	return countLimit(held, standing, standing.Limits.APIKeys, "API key", "API keys")
}

// CheckAppClients rejects another app client when the person already has as
// many working ones as their plan allows.
func (s *Service) CheckAppClients(ctx context.Context, userID string) error {
	standing, err := s.StandingOfUser(ctx, userID)
	if err != nil {
		return err
	}
	held, err := s.db.NewSelect().TableExpr("external_applications AS client").
		Where("client.created_by_user_id = ? AND client.revoked_at IS NULL", userID).Count(ctx)
	if err != nil {
		return fmt.Errorf("counting app clients: %w", err)
	}
	return countLimit(held, standing, standing.Limits.AppClients, "app client", "app clients")
}

// countLimit words the limit a person reached: the top plan asks them to
// remove one, a lower plan also offers the upgrade.
func countLimit(held int64, standing Standing, limit int64, one, many string) error {
	if limit == Unlimited || held < limit {
		return nil
	}
	noun := many
	if limit == 1 {
		noun = one
	}
	if standing.Plan == Team {
		return &LimitError{Message: fmt.Sprintf("You can keep %d %s. Revoke one to create another.", limit, noun)}
	}
	return &LimitError{Message: fmt.Sprintf("Your plan keeps %d %s. Revoke one or upgrade to create another.", limit, noun)}
}

// CheckChannelGroups rejects a new channel group on the Free plan, as
// Buffer's: groups come with a paid plan or the trial. Groups a workspace
// already has keep working.
func (s *Service) CheckChannelGroups(ctx context.Context, workspaceID string) error {
	standing, err := s.StandingOfWorkspace(ctx, workspaceID)
	if errors.Is(err, ErrNoOrganization) || errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	if standing.Plan == Free {
		return &LimitError{Message: "Channel groups come with paid plans. Start the free trial or upgrade to add one."}
	}
	return nil
}
