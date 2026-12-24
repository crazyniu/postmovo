package postmovoplans

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/uptrace/bun"

	"github.com/openpost/backend/internal/models"
)

// A channel has one free trial, whoever connects it: a new account with the
// same channels does not get another. channel_trials remembers a fingerprint
// of each channel for a year.
const channelTrialYears = 1

// Channel names an account at its network.
type Channel struct {
	Platform    string `bun:"platform"`
	AccountID   string `bun:"account_id"`
	InstanceURL string `bun:"instance_url"`
	// Name is what the customer knows it by.
	Name string `bun:"name"`
}

func (c Channel) fingerprint() string {
	sum := sha256.Sum256([]byte(strings.Join([]string{c.Platform, c.AccountID, strings.ToLower(strings.TrimRight(c.InstanceURL, "/"))}, "\n")))
	return hex.EncodeToString(sum[:])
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

// trialElsewhere finds the first of the channels that had its trial in another
// organization.
func (s *Service) trialElsewhere(ctx context.Context, db bun.IDB, organizationID string, channels []Channel) (*Channel, error) {
	if len(channels) == 0 {
		return nil, nil
	}
	fingerprints := make([]string, 0, len(channels))
	for _, channel := range channels {
		fingerprints = append(fingerprints, channel.fingerprint())
	}
	var used []string
	if err := db.NewSelect().Model((*models.ChannelTrial)(nil)).Column("channel").
		Where("channel IN (?) AND organization_id <> ?", bun.List(fingerprints), organizationID).
		Where("created_at > ?", s.trialMemory()).Scan(ctx, &used); err != nil {
		return nil, fmt.Errorf("loading channel trials: %w", err)
	}
	for index, fingerprint := range fingerprints {
		for _, taken := range used {
			if taken == fingerprint {
				return &channels[index], nil
			}
		}
	}
	return nil, nil
}

func (s *Service) trialMemory() time.Time { return s.now().AddDate(-channelTrialYears, 0, 0) }

// rememberTrial stores that the channels had their trial in the organization.
// One that had it elsewhere keeps its earlier entry.
func (s *Service) rememberTrial(ctx context.Context, db bun.IDB, organizationID string, channels []Channel) error {
	if _, err := db.NewDelete().Model((*models.ChannelTrial)(nil)).Where("created_at <= ?", s.trialMemory()).Exec(ctx); err != nil {
		return fmt.Errorf("forgetting old channel trials: %w", err)
	}
	if len(channels) == 0 {
		return nil
	}
	rows := make([]models.ChannelTrial, 0, len(channels))
	for _, channel := range channels {
		rows = append(rows, models.ChannelTrial{Channel: channel.fingerprint(), OrganizationID: organizationID, CreatedAt: s.now()})
	}
	if _, err := db.NewInsert().Model(&rows).On("CONFLICT (channel) DO NOTHING").Exec(ctx); err != nil {
		return fmt.Errorf("saving channel trials: %w", err)
	}
	return nil
}

// CheckConnecting rejects connecting channels the plan leaves out: X on the
// Free plan, and during a trial a channel that already had one elsewhere. It
// writes through the caller's transaction.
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
	return s.rememberTrial(ctx, db, organizationID, channels)
}
