package postmovoplans

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"

	"github.com/uptrace/bun"
	"github.com/uptrace/bun/dialect/pgdialect"

	"github.com/openpost/backend/internal/services/organizationguard"
)

// Choice is which channels stay in use on a plan with fewer places than the
// organization has channels.
type Choice struct {
	// Places is how many of the channels stay in use.
	Places   int
	Channels []ChoiceChannel
	// elsewhere are the channels in use that somebody else chooses.
	elsewhere []string
}

// ChoiceChannel is a channel to choose from.
type ChoiceChannel struct {
	ID          string
	WorkspaceID string
	Platform    string
	// Locked is on while the channel has no place.
	Locked bool
	// Closed is on when the plan has no place for the channel's network.
	Closed bool
}

// ErrNoChoice means the channels asked for are not the ones to choose from, or
// not as many as there are places.
var ErrNoChoice = errors.New("these channels cannot be kept together")

// Choice returns the channels of the workspaces, and how many of them stay in
// use beside those of the organization's other workspaces.
func (s *Service) Choice(ctx context.Context, organizationID string, workspaceIDs []string) (Choice, error) {
	return s.choiceWithDB(ctx, s.db, organizationID, workspaceIDs)
}

func (s *Service) choiceWithDB(ctx context.Context, db bun.IDB, organizationID string, workspaceIDs []string) (Choice, error) {
	standing, err := s.standingWithDB(ctx, db, organizationID)
	if err != nil {
		return Choice{}, err
	}
	rows, err := channelsWithDB(ctx, db, organizationID)
	if err != nil {
		return Choice{}, err
	}
	locked := lockedChannels(rows, standing.Limits)
	choice, open := Choice{Channels: []ChoiceChannel{}}, 0
	for _, row := range rows {
		channel := ChoiceChannel{
			ID: row.ID, WorkspaceID: row.WorkspaceID, Platform: row.Platform,
			Locked: slices.Contains(locked, row.ID), Closed: row.Platform == platformX && !standing.Limits.X,
		}
		if !slices.Contains(workspaceIDs, row.WorkspaceID) {
			if !channel.Locked {
				choice.elsewhere = append(choice.elsewhere, row.ID)
			}
			continue
		}
		if !channel.Closed {
			open++
		}
		choice.Channels = append(choice.Channels, channel)
	}
	choice.Places = open
	if limit := standing.Limits.Channels; limit != Unlimited {
		choice.Places = min(open, max(0, int(limit)-len(choice.elsewhere)))
	}
	return choice, nil
}

// allows reports whether the channels fill the places, each with one of the
// channels to choose from.
func (c Choice) allows(channelIDs []string) bool {
	if len(channelIDs) == 0 || len(channelIDs) != c.Places {
		return false
	}
	open := make(map[string]bool, len(c.Channels))
	for _, channel := range c.Channels {
		open[channel.ID] = !channel.Closed
	}
	for _, id := range channelIDs {
		if !open[id] {
			return false
		}
		// A channel named twice does not fill two places.
		open[id] = false
	}
	return true
}

// KeepChannels puts the channels in use and locks the workspaces' others. The
// organization's other workspaces keep what they use.
func (s *Service) KeepChannels(ctx context.Context, organizationID string, workspaceIDs, channelIDs []string) error {
	return s.db.RunInTx(ctx, &sql.TxOptions{}, func(ctx context.Context, tx bun.Tx) error {
		if err := organizationguard.LockOrganization(ctx, tx, organizationID); err != nil {
			return err
		}
		choice, err := s.choiceWithDB(ctx, tx, organizationID, workspaceIDs)
		if err != nil {
			return err
		}
		if !choice.allows(channelIDs) {
			return ErrNoChoice
		}
		kept := slices.Concat(choice.elsewhere, channelIDs)
		if _, err := tx.NewUpdate().TableExpr("social_accounts AS account").
			Set("plan_kept = (account.id = ANY (?))", pgdialect.Array(kept)).
			Where("account.workspace_id IN (SELECT id FROM workspaces WHERE organization_id = ?)", organizationID).
			Exec(ctx); err != nil {
			return fmt.Errorf("saving the channels to keep: %w", err)
		}
		return queueChange(ctx, tx, Change{OrganizationID: organizationID, ChannelsOnly: true})
	})
}
