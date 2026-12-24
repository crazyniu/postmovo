package main

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/openpost/backend/internal/platform"
	"github.com/openpost/backend/internal/postmovocloud"
	"github.com/openpost/backend/internal/services/providerreadiness"
)

func TestAPostMovoKeyServesNetworksWithoutAnAppOfTheirOwn(t *testing.T) {
	cloud, err := postmovocloud.New("https://api.example.test/v1", "key")
	require.NoError(t, err)
	networks := cloudNetworks(cloud.Adapters())

	places := map[string]platform.Adapter{"threads": platform.NewThreadsAdapter("", "", "")}
	for _, entry := range networks.entries(places) {
		require.NotContains(t, places, entry.Key)
		places[entry.Key] = entry.Adapter
	}
	require.Nil(t, postmovocloud.Of(places["threads"]), "the server's own app stays")
	for _, key := range []string{"threads:postmovo", "tumblr", "tumblr:postmovo", "instagram", "instagram:postmovo"} {
		require.Same(t, cloud, postmovocloud.Of(places[key]), key)
	}

	catalog, err := providerreadiness.NewConfigurationCatalog(
		providerreadiness.RuntimeApps(networks.apps(), providerreadiness.ConfigurationSourceEnvironment, providerreadiness.ProviderEnvironmentProduction),
	)
	require.NoError(t, err)
	state := func(network, connection string) providerreadiness.ConfigurationState {
		return catalog.Resolve(network, connection, providerreadiness.ProviderEnvironmentProduction).Evidence.State
	}
	require.Equal(t, state("tumblr", "postmovo"), state("tumblr", ""))
	require.NotEqual(t, providerreadiness.ConfigurationStateMissing, state("tumblr", ""))
	require.Equal(t, providerreadiness.ConfigurationStateMissing, state("instagram", platform.ConnectionModeInstagramLogin), "the cloud signs in to Instagram through Facebook")
}
