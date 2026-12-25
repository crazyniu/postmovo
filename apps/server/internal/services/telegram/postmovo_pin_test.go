package telegram

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/openpost/backend/internal/platform"
)

func TestTelegramPinsQuietlyAndExplainsARefusal(t *testing.T) {
	t.Parallel()
	status, answer := http.StatusOK, `{"ok":true,"result":true}`
	var asked []map[string]any
	service := botAPI(t, nil, func(method string, body []byte) (int, string) {
		var request map[string]any
		require.NoError(t, json.Unmarshal(body, &request))
		request["method"] = method
		asked = append(asked, request)
		return status, answer
	})
	post := platform.PublishedPost{AccountID: "-100123", ExternalID: "42"}

	require.NoError(t, service.PinPublishedPost(t.Context(), "", post, true))
	require.NoError(t, service.PinPublishedPost(t.Context(), "", post, false))
	require.Equal(t, []map[string]any{
		{"method": "pinChatMessage", "chat_id": "-100123", "message_id": 42.0, "disable_notification": true},
		{"method": "unpinChatMessage", "chat_id": "-100123", "message_id": 42.0},
	}, asked)

	status, answer = http.StatusBadRequest, `{"ok":false,"error_code":400,"description":"Bad Request: not enough rights to manage pinned messages in the chat"}`
	var refused *platform.RefusedError
	require.ErrorAs(t, service.PinPublishedPost(t.Context(), "", post, true), &refused)
}
