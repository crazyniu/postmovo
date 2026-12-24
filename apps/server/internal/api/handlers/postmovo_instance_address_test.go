package handlers

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNormalizeFediverseInstanceURL(t *testing.T) {
	t.Parallel()
	for given, want := range map[string]string{
		"lemmy.example":                   "https://lemmy.example",
		"https://Tube.example/videos?a=1": "https://Tube.example",
		"https://tube.example:8443":       "https://tube.example:8443",
	} {
		got, err := normalizeFediverseInstanceURL(given)
		require.NoError(t, err, given)
		require.Equal(t, want, got)
	}
	for _, given := range []string{"", "http://tube.example", "ftp://tube.example"} {
		_, err := normalizeFediverseInstanceURL(given)
		require.Error(t, err, given)
	}
}
