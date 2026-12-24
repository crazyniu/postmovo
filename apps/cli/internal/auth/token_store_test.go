package auth

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/zalando/go-keyring"

	"github.com/openpost/cli/internal/config"
)

func TestCredentialRewriteRepairsPermissions(t *testing.T) {
	path := filepath.Join(t.TempDir(), "credentials.json")
	if err := os.WriteFile(path, []byte(`{"profiles":{"default":"old"}}`), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, 0644); err != nil {
		t.Fatal(err)
	}
	if err := NewInsecureStore(path).Set("default", "new-secret"); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0600 {
		t.Fatalf("credential permissions=%o, want0600", info.Mode().Perm())
	}
	token, err := NewInsecureStore(path).Get("default")
	if err != nil || token != "new-secret" {
		t.Fatalf("token read=%q %v", token, err)
	}
}

func TestEmptyFileCredentialDoesNotSelectFileStorage(t *testing.T) {
	path := filepath.Join(t.TempDir(), "credentials.json")
	if err := os.WriteFile(path, []byte(`{"profiles":{"default":"  "}}`), 0600); err != nil {
		t.Fatal(err)
	}
	if hasFileToken(path, "default") {
		t.Fatal("empty credentials must not hide keyring token")
	}
}

// A profile can have an old key in the keyring and the one in use in the file.
func TestStatusNamesTheStoreTheCommandsUse(t *testing.T) {
	keyring.MockInit()
	cfg := &config.Runtime{ProfileName: "default", CredentialPath: filepath.Join(t.TempDir(), "credentials.json")}
	if store, ok := HasToken(cfg); ok || store != "" {
		t.Fatalf("without a key = %q %v", store, ok)
	}
	if err := NewKeyringStore().Set("default", "old"); err != nil {
		t.Fatal(err)
	}
	if store, ok := HasToken(cfg); !ok || store != "keyring" {
		t.Fatalf("with a key in the keyring = %q %v", store, ok)
	}
	if err := NewInsecureStore(cfg.CredentialPath).Set("default", "new"); err != nil {
		t.Fatal(err)
	}
	store, ok := HasToken(cfg)
	token, err := NewStore(cfg).Get("default")
	if !ok || store != "file" || err != nil || token != "new" {
		t.Fatalf("with a key in the file = %q %v, used %q %v", store, ok, token, err)
	}
}
