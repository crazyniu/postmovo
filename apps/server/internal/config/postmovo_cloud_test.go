package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestThePostMovoKeyComesFromTheSettingsFile(t *testing.T) {
	t.Setenv("OPENPOST_PUBLIC_URL", "https://app.example.test")
	cfg := Load()
	require.Empty(t, cfg.PostmovoAPIKey)
	require.Equal(t, "https://api.postmovo.com/v1", cfg.PostmovoCloudURL)
	require.NoError(t, cfg.validateSecurityRuntime())

	path := filepath.Join(t.TempDir(), "key")
	require.NoError(t, os.WriteFile(path, []byte("op_cli_file\n"), 0o600))
	t.Setenv(PostmovoAPIKeyEnv+"_FILE", path)
	t.Setenv(PostmovoCloudURLEnv, " http://localhost:8080/api/v1/ ")
	cfg = Load()
	require.Equal(t, "op_cli_file", cfg.PostmovoAPIKey)
	require.Equal(t, "http://localhost:8080/api/v1", cfg.PostmovoCloudURL)
	require.NoError(t, cfg.validateSecurityRuntime())

	cfg.PostmovoCloudURL = "api.example.test/v1"
	require.EqualError(t, cfg.validateSecurityRuntime(), "POSTMOVO_CLOUD_URL must be an absolute http(s) address")
	cfg.PostmovoAPIKey = "op_cli_one op_cli_two"
	require.EqualError(t, cfg.validateSecurityRuntime(), "POSTMOVO_API_KEY must be one key without spaces")
}
