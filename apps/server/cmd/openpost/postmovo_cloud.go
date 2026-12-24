package main

import (
	"context"
	"log"
	"maps"
	"slices"
	"strings"

	"github.com/openpost/backend/internal/config"
	"github.com/openpost/backend/internal/platform"
	"github.com/openpost/backend/internal/postmovocloud"
)

// cloudNetworks are the networks a self-hosted server signs in to with
// PostMovo's own apps, through the PostMovo API key in its settings file.
type cloudNetworks map[string]platform.Adapter

func newCloudNetworks(cfg *config.Config) (cloudNetworks, error) {
	if cfg.PostmovoAPIKey == "" {
		return nil, nil
	}
	cloud, err := postmovocloud.New(cfg.PostmovoCloudURL, cfg.PostmovoAPIKey)
	if err != nil {
		return nil, err
	}
	go logCloudNetworks(cloud)
	return cloud.Adapters(), nil
}

// logCloudNetworks shows a mistyped key before somebody tries to connect a
// channel with it.
func logCloudNetworks(cloud *postmovocloud.Cloud) {
	open, err := cloud.Networks(context.Background())
	if err != nil {
		log.Printf("WARNING: no channel can be connected with POSTMOVO_API_KEY now: %v", err)
		return
	}
	log.Printf("Networks to connect with POSTMOVO_API_KEY: %s", strings.Join(slices.Sorted(maps.Keys(open)), ", "))
}

// apps describes the networks to the readiness checks.
func (n cloudNetworks) apps() []platform.AppConfig {
	apps := make([]platform.AppConfig, 0, len(n))
	for network := range n {
		apps = append(apps, platform.AppConfig{
			Provider: network, ConnectionMode: platform.ConnectionModePostMovo, ClientID: platform.ConnectionModePostMovo,
		})
	}
	return apps
}

// entries are the networks' places in the registry. A network with an app of
// this server's own keeps its place there: the key then only serves channels
// that were connected with it.
func (n cloudNetworks) entries(providers map[string]platform.Adapter) []platform.RegistryEntry {
	var entries []platform.RegistryEntry
	for _, network := range slices.Sorted(maps.Keys(n)) {
		keys := []string{network + ":" + platform.ConnectionModePostMovo}
		if providers[network] == nil {
			keys = append(keys, network)
		}
		for _, key := range keys {
			entries = append(entries, platform.RegistryEntry{Key: key, Provider: network, Adapter: n[network]})
		}
	}
	return entries
}
