package handlers

import (
	"github.com/openpost/backend/internal/deliveryfailure"
	"github.com/openpost/backend/internal/models"
)

// PostMovo: an active channel whose last confirmed credential failure can only
// be fixed by reconnecting. Without it, a channel whose sign-in expired read
// as healthy until someone disconnected it.
func needsReconnect(account models.SocialAccount) bool {
	if !account.IsActive {
		return false
	}
	switch account.PreflightFailure {
	case deliveryfailure.KindAuthExpired, deliveryfailure.KindReconnectRequired, deliveryfailure.KindPermission:
		return true
	}
	return false
}
