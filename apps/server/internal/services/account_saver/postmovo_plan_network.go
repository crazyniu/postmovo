package account_saver

import (
	"context"
	"errors"

	"github.com/openpost/backend/internal/services/postmovoplans"
)

// planNetworkGate is the part of PostMovo's plan service that decides which
// networks a plan connects.
type planNetworkGate interface {
	CheckNetwork(ctx context.Context, workspaceID, platform string) error
}

// checkPlanNetwork rejects a new channel on a network the plan leaves out
// (PostMovo: X is on paid plans). Reconnecting a channel is always allowed.
func (s *AccountSaver) checkPlanNetwork(ctx context.Context, workspaceID, platform string, newAccounts int64) error {
	gate, ok := s.entitlement.(planNetworkGate)
	if !ok || newAccounts <= 0 {
		return nil
	}
	err := gate.CheckNetwork(ctx, workspaceID, platform)
	if limit := (*postmovoplans.LimitError)(nil); errors.As(err, &limit) {
		return SocialAccountLimitError(limit.Message)
	}
	return err
}
