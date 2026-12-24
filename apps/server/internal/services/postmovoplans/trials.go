package postmovoplans

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/uptrace/bun"
)

// Channel names an account at its network. It has one free trial, whoever
// connects it: a new account with the same channels does not get another.
type Channel struct {
	Platform    string `bun:"platform"`
	AccountID   string `bun:"account_id"`
	InstanceURL string `bun:"instance_url"`
	// Name is what the customer knows it by.
	Name string `bun:"name"`
}

func (c Channel) is(other Channel) bool {
	return c.Platform == other.Platform && c.AccountID == other.AccountID &&
		strings.EqualFold(strings.TrimRight(c.InstanceURL, "/"), strings.TrimRight(other.InstanceURL, "/"))
}

// TrialOffer reports whether the organization can start a free trial.
// usedChannel names a connected channel that already had one elsewhere, which
// is why there is none.
func (s *Service) TrialOffer(ctx context.Context, standing Standing) (available bool, usedChannel string, err error) {
	if standing.TrialClaimed || standing.TrialActive || standing.Paid() {
		return false, "", nil
	}
	if !s.selling {
		return true, "", nil
	}
	rows, err := channelsWithDB(ctx, s.db, standing.OrganizationID)
	if err != nil {
		return false, "", err
	}
	used, err := s.trialElsewhere(ctx, s.db, standing.OrganizationID, channelsOf(rows))
	if err != nil || used != nil {
		return false, used.name(), err
	}
	return true, "", nil
}

func channelsOf(rows []channelRow) []Channel {
	channels := make([]Channel, 0, len(rows))
	for _, row := range rows {
		channels = append(channels, row.Channel)
	}
	return channels
}

func (c *Channel) name() string {
	if c == nil {
		return ""
	}
	return c.Name
}

// trialElsewhere finds the first of the channels that is also connected in
// another organization, which had its trial. A channel that was disconnected
// there does not count: the networks' terms ask us to delete what we know of
// it, also a hash of its id.
func (s *Service) trialElsewhere(ctx context.Context, db bun.IDB, organizationID string, channels []Channel) (*Channel, error) {
	if len(channels) == 0 {
		return nil, nil
	}
	accountIDs := make([]string, 0, len(channels))
	for _, channel := range channels {
		accountIDs = append(accountIDs, channel.AccountID)
	}
	var elsewhere []Channel
	err := db.NewSelect().
		TableExpr("social_accounts AS account").
		ColumnExpr("account.platform, account.account_id, account.instance_url").
		Join("JOIN workspaces AS workspace ON workspace.id = account.workspace_id").
		Join("JOIN organization_plans AS plan ON plan.organization_id = workspace.organization_id").
		Where("account.account_id IN (?)", bun.List(accountIDs)).
		Where("account.is_active = ?", true).
		Where("workspace.organization_id <> ?", organizationID).
		Where("plan.trial_started_at IS NOT NULL").
		Scan(ctx, &elsewhere)
	if err != nil {
		return nil, fmt.Errorf("loading channels that had a trial: %w", err)
	}
	for index, channel := range channels {
		if slices.ContainsFunc(elsewhere, channel.is) {
			return &channels[index], nil
		}
	}
	return nil, nil
}

// CheckConnecting rejects connecting channels the plan leaves out: X on the
// Free plan, and during a trial a channel that already had one elsewhere.
func (s *Service) CheckConnecting(ctx context.Context, db bun.IDB, workspaceID string, channels []Channel) error {
	organizationID, err := organizationOfWorkspaceWithDB(ctx, db, workspaceID)
	if errors.Is(err, ErrNoOrganization) {
		return nil
	}
	if err != nil {
		return err
	}
	standing, err := s.standingWithDB(ctx, db, organizationID)
	if err != nil {
		return err
	}
	for _, channel := range channels {
		if channel.Platform == platformX && !standing.Limits.X {
			return &LimitError{Message: "X is part of the paid plans. Choose a plan to connect it."}
		}
	}
	if !standing.Subscription.Trialing() {
		return nil
	}
	used, err := s.trialElsewhere(ctx, db, organizationID, channels)
	if err != nil {
		return err
	}
	if used != nil {
		return &LimitError{Message: fmt.Sprintf("%s already had a free trial. You can connect it when your own trial is over.", used.Name)}
	}
	return nil
}
