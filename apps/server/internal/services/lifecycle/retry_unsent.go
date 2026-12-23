package lifecycle

import (
	"github.com/openpost/backend/internal/deliveryfailure"
	"github.com/openpost/backend/internal/models"
)

// failedBeforeSending reports a failed destination that has no delivery
// record because it was stopped before anything was sent: its account had to
// be reconnected, or the plan did not cover its channel. Every provider write
// records a delivery before it reaches the network, so nothing can have been
// posted, and the check that stopped it runs again on the retry.
func failedBeforeSending(rendition models.Rendition, delivery *models.ProviderDelivery) bool {
	return delivery == nil &&
		(rendition.ErrorAction == deliveryfailure.ActionReconnect || rendition.ErrorAction == deliveryfailure.ActionBilling)
}
