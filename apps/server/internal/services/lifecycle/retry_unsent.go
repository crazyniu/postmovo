package lifecycle

import (
	"github.com/openpost/backend/internal/deliveryfailure"
	"github.com/openpost/backend/internal/models"
)

// failedBeforeSending reports a failed destination that has no delivery
// record because the provider never accepted its credentials: the account had
// to be reconnected before anything was sent. Every provider write records a
// delivery before it reaches the network, so nothing can have been posted,
// and the account check that runs before sending guards the retry again.
func failedBeforeSending(rendition models.Rendition, delivery *models.ProviderDelivery) bool {
	return delivery == nil && rendition.ErrorAction == deliveryfailure.ActionReconnect
}
