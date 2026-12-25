package postmovocloud_test

import (
	"reflect"
	"slices"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/openpost/backend/internal/platform"
	"github.com/openpost/backend/internal/postmovocloud"
)

// partsOfTheCloud are what a network's own adapter does in PostMovo's cloud
// only: signing in, choosing among accounts, sending files to the network,
// first comments and checking a post before it goes out.
var partsOfTheCloud = []string{
	"PKCEAuthorizationURL", "GenerateAuthURLWithCapabilities", "RequestedScopes", "ScopeCapabilities", "GetWorkspaceID",
	"ListAccountSelections", "SelectAccount", "Channel",
	"UploadMediaResumable", "UploadMediaWithMetadata", "ResumePublish", "ReconcilePublishRequest",
	"PostFirstComment", "ReadWebhookComment", "ValidatePublishingTarget",
}

// The app finds out what a channel can do by the methods its adapter has, so a
// channel signed in on PostMovo's cloud needs those of the network's own one.
// A new method belongs in both, or in the list above.
func TestAdaptersCanDoWhatTheNetworksOwnCan(t *testing.T) {
	t.Parallel()
	cloud, err := postmovocloud.New("https://api.example.com/v1", "key")
	require.NoError(t, err)
	adapters := cloud.Adapters()
	require.NotContains(t, adapters, "youtube", "a server connects YouTube with a Google app of its own")
	apps := make([]platform.AppConfig, 0, len(adapters))
	for network, adapter := range adapters {
		require.Same(t, cloud, postmovocloud.Of(adapter), network)
		requireEveryPartKnowsTheCloud(t, network, reflect.ValueOf(adapter))
		apps = append(apps, platform.AppConfig{Provider: network, ClientID: "1.2", ClientSecret: "secret", RedirectURI: "https://app.example.com/callback"})
	}
	own, _, err := platform.BuildAdapterRegistry(apps, platform.RegistryOptions{EnableLinkedInOrganizations: true})
	require.NoError(t, err)

	for network, adapter := range adapters {
		require.NotNil(t, own[network], network)
		require.Nil(t, postmovocloud.Of(own[network]), network)
		if network == "x" {
			continue // It bills every read, so the cloud's own app keeps those.
		}
		own, here := reflect.TypeOf(own[network]), reflect.TypeOf(adapter)
		for i := range own.NumMethod() {
			name := own.Method(i).Name
			_, exists := here.MethodByName(name)
			require.True(t, exists || slices.Contains(partsOfTheCloud, name), "%s: %s", network, name)
		}
	}
}

// A part left out of an adapter's literal still has its methods, and would
// crash at the first call.
func requireEveryPartKnowsTheCloud(t *testing.T, network string, part reflect.Value) {
	t.Helper()
	for i := range part.NumField() {
		field, name := part.Field(i), part.Type().Field(i).Name
		if name == "cloud" {
			require.False(t, field.IsNil(), "%s: %s has no cloud", network, part.Type().Name())
		} else if part.Type().Field(i).Anonymous && field.Kind() == reflect.Struct {
			requireEveryPartKnowsTheCloud(t, network, field)
		}
	}
}
