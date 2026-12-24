package handlers

import (
	"slices"

	"github.com/danielgtaylor/huma/v2"
	"github.com/openpost/backend/internal/capabilities"
	"github.com/openpost/backend/internal/config"
	"github.com/openpost/backend/internal/services/providerreadiness"
)

// SetNetworkReview keeps networks that still review PostMovo's app closed to
// every workspace the operator didn't name.
func (h *OAuthHandler) SetNetworkReview(review config.PostmovoNetworkReview) {
	h.networkReview = review
}

func (h *OAuthHandler) networkClosed(platformName, workspaceID string) bool {
	return slices.Contains(h.networkReview.Networks, platformName) &&
		!slices.Contains(h.networkReview.Workspaces, workspaceID)
}

func (h *OAuthHandler) requireOpenNetworks(workspaceID string, platforms []string) error {
	for _, name := range platforms {
		if h.networkClosed(name, workspaceID) {
			return huma.Error403Forbidden(capabilities.ProviderDisplayName(name) + " is not open for new connections yet.")
		}
	}
	return nil
}

// closeNetworksInReview shows the networks in review as planned.
func (h *OAuthHandler) closeNetworksInReview(infos []ProviderInfo, workspaceID string) []ProviderInfo {
	for i := range infos {
		if h.networkClosed(infos[i].Platform, workspaceID) {
			infos[i].plan()
		}
	}
	return infos
}

// plan shows a network that can't be connected yet.
func (info *ProviderInfo) plan() {
	info.Status = providerStatusPlanned
	info.Configured = false
	info.ConfiguredConnectionModes = nil
	info.ConnectionReadiness = nil
	info.Readiness = providerreadiness.UnavailableDecision(providerreadiness.OperationConnect)
}
