package commands

import (
	"encoding/binary"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf16"

	"github.com/zalando/go-keyring"
)

func TestAuthTokenListShowsNeverForTokensWithoutExpiry(t *testing.T) {
	listed := false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/api/v1/api-tokens" {
			http.NotFound(w, r)
			return
		}
		listed = true
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[
			{"id":"tok-open","name":"Home server","token_prefix":"aaaa1111","scope":"api:read","created_at":"2026-11-01T00:00:00Z","status":"active"},
			{"id":"tok-dated","name":"CI","token_prefix":"bbbb2222","scope":"api:write","expires_at":"2027-02-01T00:00:00Z","created_at":"2026-11-01T00:00:00Z","status":"active"}
		]`))
	}))
	defer srv.Close()

	out, err := executeRootCaptureStdout(t, "--instance", srv.URL, "--token", "op_cli_test", "auth", "token", "list")
	if err != nil {
		t.Fatalf("auth token list returned error: %v", err)
	}
	if !listed {
		t.Fatal("auth token list did not request /api/v1/api-tokens")
	}
	rows := map[string]string{}
	for line := range strings.SplitSeq(out, "\n") {
		if fields := strings.Fields(line); len(fields) > 0 {
			rows[fields[0]] = line
		}
	}
	if !strings.Contains(rows["tok-open"], "never") {
		t.Fatalf("token without expiry row = %q, want it to show never\noutput:\n%s", rows["tok-open"], out)
	}
	if !strings.Contains(rows["tok-dated"], "2027-02-01T00:00:00Z") || strings.Contains(rows["tok-dated"], "never") {
		t.Fatalf("dated token row = %q, want its expiry date\noutput:\n%s", rows["tok-dated"], out)
	}
}

// signInServer answers with the workspaces to the key "op_right" and refuses every other one.
func signInServer(t *testing.T, workspaces string) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path != "/api/v1/workspaces" || r.Header.Get("Authorization") != "Bearer op_right" {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"detail":"invalid or expired token"}`))
			return
		}
		_, _ = w.Write([]byte(workspaces))
	}))
	t.Cleanup(srv.Close)
	return srv
}

func pipeToStdin(t *testing.T, text string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "stdin")
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	in, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	before := os.Stdin
	os.Stdin = in
	t.Cleanup(func() { os.Stdin = before; _ = in.Close() })
}

const oneWorkspace = `[{"id":"ws-1","name":"My workspace"}]`

// The text Windows PowerShell pipes to a program can start with a byte order mark and ends with CRLF.
func TestSignInTakesAKeyPipedByWindowsPowerShell(t *testing.T) {
	srv := signInServer(t, oneWorkspace)
	pipeToStdin(t, "\ufeffop_right\r\n")
	out, err := executeRootCaptureStdout(t, "--instance", srv.URL, "auth", "login", "--with-token")
	if err != nil {
		t.Fatalf("sign-in failed: %v", err)
	}
	if stored, _ := keyring.Get("postmovo-cli", "profile:default"); stored != "op_right" {
		t.Fatalf("stored key = %q", stored)
	}
	if !strings.Contains(out, `Using workspace "My workspace".`) {
		t.Fatalf("the only workspace was not chosen: %s", out)
	}
}

func TestSignInRefusesAKeyTheServerDoesNotKnow(t *testing.T) {
	srv := signInServer(t, oneWorkspace)
	pipeToStdin(t, "op_wrong\n")
	out, err := executeRootCaptureStdout(t, "--instance", srv.URL, "auth", "login", "--with-token")
	if err == nil || !strings.Contains(err.Error(), "does not accept this key") {
		t.Fatalf("a wrong key was accepted: %v %s", err, out)
	}
	if stored, _ := keyring.Get("postmovo-cli", "profile:default"); stored != "" {
		t.Fatalf("the wrong key was stored: %q", stored)
	}
}

// The guides for the bridge sign in with a profile of their own.
func TestSignInCreatesANamedProfile(t *testing.T) {
	srv := signInServer(t, `[{"id":"ws-1","name":"One"},{"id":"ws-2","name":"Two"}]`)
	pipeToStdin(t, "op_right\n")
	out, err := executeRootCaptureStdout(t, "--instance", srv.URL, "--profile", "postmovo", "auth", "login", "--with-token")
	if err != nil {
		t.Fatalf("sign-in failed: %v", err)
	}
	if !strings.Contains(out, "postmovo workspace use") {
		t.Fatalf("nothing says how to choose between two workspaces: %s", out)
	}
	config, err := os.ReadFile(filepath.Join(os.Getenv("POSTMOVO_CONFIG_DIR"), "config.toml"))
	if err != nil || !strings.Contains(string(config), "[profiles.postmovo]") {
		t.Fatalf("the profile was not saved: %v %s", err, config)
	}
	if _, err := executeRootCaptureStdout(t, "--instance", srv.URL, "--profile", "unknown", "workspace", "list"); err == nil || !strings.Contains(err.Error(), "not found") {
		t.Fatalf("a misspelled profile must still be refused: %v", err)
	}
}

func TestTextFromWindowsProgramsIsReadAsUTF8(t *testing.T) {
	want := "Grüße, 你好 🎉"
	units := append([]uint16{0xFEFF}, utf16.Encode([]rune(want))...)
	little, big := make([]byte, 2*len(units)), make([]byte, 2*len(units))
	for index, unit := range units {
		binary.LittleEndian.PutUint16(little[2*index:], unit)
		binary.BigEndian.PutUint16(big[2*index:], unit)
	}
	for name, data := range map[string][]byte{"UTF-8": []byte(want), "marked UTF-8": []byte("\ufeff" + want), "UTF-16 LE": little, "UTF-16 BE": big} {
		if got := string(plainText(data)); got != want {
			t.Errorf("%s = %q", name, got)
		}
	}
}
