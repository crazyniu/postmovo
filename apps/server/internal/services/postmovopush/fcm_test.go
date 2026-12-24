package postmovopush

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/openpost/backend/internal/services/notifications"
)

// fakeGoogle answers the token exchange and one send as Google documents them.
func fakeGoogle(t *testing.T, status int, answer string, check func(*http.Request, map[string]any)) *Sender {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("POST /token", func(w http.ResponseWriter, r *http.Request) {
		require.NoError(t, r.ParseForm())
		require.Equal(t, "urn:ietf:params:oauth:grant-type:jwt-bearer", r.PostForm.Get("grant_type"))
		require.NotEmpty(t, r.PostForm.Get("assertion"))
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"access_token":"access-1","token_type":"Bearer","expires_in":3599}`))
	})
	mux.HandleFunc("POST /v1/projects/postmovo-test/messages:send", func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		require.NoError(t, json.NewDecoder(r.Body).Decode(&body))
		if check != nil {
			check(r, body)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(answer))
	})
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)

	key, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)
	account, err := json.Marshal(map[string]string{
		"type": "service_account", "project_id": "postmovo-test", "client_email": "push@postmovo-test.example",
		"private_key_id": "key-1", "token_uri": server.URL + "/token",
		"private_key": string(pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(key)})),
	})
	require.NoError(t, err)
	sender, err := newSender(string(account), server.URL)
	require.NoError(t, err)
	return sender
}

var push = notifications.PushMessage{
	InstallationID: "phone-1", Title: "Your post is live", Body: "On Bluesky", Channel: "updates",
	Data: map[string]string{"path": "/post/post-1"},
}

func TestSendPushReachesOnePhoneOnBothSystems(t *testing.T) {
	called := false
	sender := fakeGoogle(t, http.StatusOK, `{"name":"projects/postmovo-test/messages/1"}`, func(r *http.Request, body map[string]any) {
		called = true
		require.Equal(t, "Bearer access-1", r.Header.Get("Authorization"))
		message := body["message"].(map[string]any)
		require.Equal(t, "phone-1", message["fid"])
		require.Equal(t, map[string]any{"title": "Your post is live", "body": "On Bluesky"}, message["notification"])
		require.Equal(t, map[string]any{"path": "/post/post-1"}, message["data"])
		require.Equal(t, "updates", message["android"].(map[string]any)["notification"].(map[string]any)["channelId"])
		require.Equal(t, "default", message["apns"].(map[string]any)["payload"].(map[string]any)["aps"].(map[string]any)["sound"])
	})
	require.NoError(t, sender.SendPush(t.Context(), push))
	require.True(t, called)
}

func TestSendPushTellsADeadPhoneFromATroubledService(t *testing.T) {
	const detail = `"@type":"type.googleapis.com/google.firebase.fcm.v1.FcmError","errorCode":`
	for name, test := range map[string]struct {
		status int
		answer string
		gone   bool
	}{
		"uninstalled":   {404, `{"error":{"code":404,"status":"NOT_FOUND","details":[{` + detail + `"UNREGISTERED"}]}}`, true},
		"other project": {403, `{"error":{"code":403,"status":"PERMISSION_DENIED","details":[{` + detail + `"SENDER_ID_MISMATCH"}]}}`, true},
		"malformed ID":  {400, `{"error":{"code":400,"status":"INVALID_ARGUMENT","details":[{` + detail + `"INVALID_ARGUMENT"},{"@type":"type.googleapis.com/google.rpc.BadRequest","fieldViolations":[{"field":"message.fid","description":"bad"}]}]}}`, true},
		"bad message":   {400, `{"error":{"code":400,"status":"INVALID_ARGUMENT","details":[{` + detail + `"INVALID_ARGUMENT"}]}}`, false},
		"busy":          {503, `{"error":{"code":503,"status":"UNAVAILABLE","details":[{` + detail + `"UNAVAILABLE"}]}}`, false},
	} {
		t.Run(name, func(t *testing.T) {
			err := fakeGoogle(t, test.status, test.answer, nil).SendPush(t.Context(), push)
			require.Error(t, err)
			require.Equal(t, test.gone, err == notifications.ErrPushDeviceGone)
			require.NotContains(t, err.Error(), "phone-1")
		})
	}
}

func TestPushIsOffWithoutAKeyAndRefusesAnotherKind(t *testing.T) {
	sender, err := New("")
	require.NoError(t, err)
	require.Nil(t, sender)
	_, err = New(`{"type":"authorized_user","client_secret":"hidden"}`)
	require.Error(t, err)
	require.NotContains(t, err.Error(), "hidden")
}
