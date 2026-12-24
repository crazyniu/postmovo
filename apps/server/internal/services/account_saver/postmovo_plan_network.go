package account_saver

import (
	"context"
	"errors"

	"github.com/uptrace/bun"

	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/postmovoplans"
)

// planConnectionGate is the part of PostMovo's plan service that decides which
// channels a plan connects.
type planConnectionGate interface {
	CheckConnecting(ctx context.Context, db bun.IDB, workspaceID string, channels []postmovoplans.Channel) error
}

// checkPlanConnecting rejects new channels the plan leaves out (PostMovo: X on
// the Free plan, a channel that already had a free trial elsewhere).
// Reconnecting a channel is always allowed.
func (s *AccountSaver) checkPlanConnecting(ctx context.Context, tx bun.Tx, workspaceID string, connecting []*models.SocialAccount) error {
	gate, ok := s.entitlement.(planConnectionGate)
	if !ok || len(connecting) == 0 {
		return nil
	}
	channels := make([]postmovoplans.Channel, 0, len(connecting))
	for _, account := range connecting {
		name := account.AccountUsername
		if name == "" {
			name = account.Platform
		}
		channels = append(channels, postmovoplans.Channel{
			Platform: account.Platform, AccountID: account.AccountID, InstanceURL: account.InstanceURL, Name: name,
		})
	}
	err := gate.CheckConnecting(ctx, tx, workspaceID, channels)
	if limit := (*postmovoplans.LimitError)(nil); errors.As(err, &limit) {
		return SocialAccountLimitError(limit.Message)
	}
	return err
}
