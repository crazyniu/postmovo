package lifecycle

import (
	"github.com/openpost/backend/internal/deliveryfailure"
	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/disabledaccounts"
)

// failedBeforeSending reports a failed destination that has no delivery
// record because it was stopped before anything was sent: its account had to
// be reconnected, the plan did not cover its channel, or its owner was
// disabled. Every provider write records a delivery before it reaches the
// network, so nothing can have been posted, and the check that stopped it runs
// again on the retry.
func failedBeforeSending(rendition models.Rendition, delivery *models.ProviderDelivery) bool {
	if delivery != nil {
		return false
	}
	return rendition.ErrorAction == deliveryfailure.ActionReconnect ||
		rendition.ErrorAction == deliveryfailure.ActionBilling ||
		rendition.ErrorCode == disabledaccounts.ErrorCode
}
