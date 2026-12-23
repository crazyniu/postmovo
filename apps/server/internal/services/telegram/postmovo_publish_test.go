package telegram

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/uptrace/bun"

	"github.com/openpost/backend/internal/deliveryfailure"
	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/platform"
	"github.com/openpost/backend/internal/testdb"
)

// botAPI answers each Bot API method with a status and body.
func botAPI(t *testing.T, db *bun.DB, answer func(method string, body []byte) (int, string)) *Service {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		status, text := answer(strings.TrimPrefix(r.URL.Path, "/botlocal-test-token/"), body)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = io.WriteString(w, text)
	}))
	t.Cleanup(server.Close)
	api := NewHTTPBotAPI("local-test-token", server.Client())
	api.baseURL = server.URL
	return NewService(db, api, "testbot", "local-secret")
}

func TestTelegramCheckBeforeSendingSaysWhetherToRetry(t *testing.T) {
	db := testdb.NewNoFK(t) // The connection alone decides; its account is not read.
	now := time.Now().UTC()
	_, err := db.NewInsert().Model(&models.TelegramConnection{
		SocialAccountID: "account-1", WorkspaceID: "workspace-1", ChatID: "-100123", ChatType: "channel",
		InstalledAt: now, CoverageStartedAt: now, CoverageKind: CoverageSinceInstallation,
		PermissionsVerifiedAt: now, CreatedAt: now,
	}).Exec(t.Context())
	require.NoError(t, err)
	healthy := map[string]string{
		"getMe":         `{"ok":true,"result":{"id":7,"username":"testbot"}}`,
		"getChat":       `{"ok":true,"result":{"id":-100123,"type":"channel"}}`,
		"getChatMember": `{"ok":true,"result":{"status":"administrator","can_post_messages":true}}`,
	}
	for _, tc := range []struct {
		name, method string
		status       int
		body         string
		retry        bool
	}{
		{"bot lookup fails", "getMe", http.StatusBadGateway, `{"ok":false,"error_code":502}`, true},
		{"chat lookup fails", "getChat", http.StatusInternalServerError, `{"ok":false,"error_code":500}`, true},
		{"too many requests", "getChatMember", http.StatusTooManyRequests, `{"ok":false,"error_code":429}`, true},
		{"cut answer", "getChat", http.StatusOK, `{"ok":true,"res`, true},
		{"bot removed", "getChat", http.StatusForbidden, `{"ok":false,"error_code":403,"description":"Forbidden: bot was kicked from the channel chat"}`, false},
		{"chat gone", "getChat", http.StatusBadRequest, `{"ok":false,"error_code":400,"description":"Bad Request: chat not found"}`, false},
		{"posting right removed", "getChatMember", http.StatusOK, `{"ok":true,"result":{"status":"administrator","can_post_messages":false}}`, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			service := botAPI(t, db, func(method string, _ []byte) (int, string) {
				if method == tc.method {
					return tc.status, tc.body
				}
				return http.StatusOK, healthy[method]
			})
			// The publisher wraps the check this way.
			checked := fmt.Errorf("publishing target validation failed: %w", service.ValidatePublishingTarget(t.Context(), "", "-100123", nil))
			failure := deliveryfailure.Classify(checked)
			require.Equal(t, tc.retry, failure.Retryable)
			if tc.retry {
				require.Equal(t, deliveryfailure.KindNetwork, failure.Kind)
				return
			}
			require.Equal(t, deliveryfailure.KindPermission, failure.Kind)
			require.Contains(t, failure.Message, "@testbot")
		})
	}
}

func TestDeletingATelegramPostRemovesEveryMessageOfIt(t *testing.T) {
	db := testdb.NewNoFK(t) // Receipts, renditions and accounts are the only rows the lookup reads.
	now := time.Now().UTC()
	insert := func(model any) {
		t.Helper()
		_, err := db.NewInsert().Model(model).Exec(t.Context())
		require.NoError(t, err)
	}
	for index, chat := range []string{"-100123", "-100999"} {
		account, rendition := fmt.Sprintf("account-%d", index), fmt.Sprintf("rendition-%d", index)
		insert(&models.SocialAccount{ID: account, WorkspaceID: "workspace-1", Slug: account, Platform: "telegram", AccountID: chat, AccessTokenEnc: []byte{}, IsActive: true, CreatedAt: now})
		insert(&models.Rendition{ID: rendition, PublicationID: "publication-1", SocialAccountID: account, TargetKey: account, Platform: "telegram", Profile: "image_post", Status: models.RenditionStatusPublished, ExternalID: "42", CreatedAt: now, UpdatedAt: now})
		// The same message number exists in every chat.
		for message := range 3 {
			insert(&models.TelegramPublishReceipt{
				ID: fmt.Sprintf("receipt-%d-%d", index, message), OperationID: "operation-" + rendition, RenditionID: rendition,
				MessageIndex: message, RequestKind: "media_group", Status: telegramReceiptAccepted,
				MessageID: fmt.Sprint(42 + message*(index+1)), AcceptedAt: now, CreatedAt: now, UpdatedAt: now,
			})
		}
	}
	status, answer := http.StatusOK, `{"ok":true,"result":true}`
	var asked []map[string]any
	service := botAPI(t, db, func(method string, body []byte) (int, string) {
		var request map[string]any
		require.NoError(t, json.Unmarshal(body, &request))
		request["method"] = method
		asked = append(asked, request)
		return status, answer
	})

	require.NoError(t, service.DeletePublishedPost(t.Context(), "", "-100123", "42"))
	require.NoError(t, service.DeletePublishedPost(t.Context(), "", "-100123", "77"), "a message without a receipt is deleted alone")
	require.Equal(t, []map[string]any{
		{"method": "deleteMessages", "chat_id": "-100123", "message_ids": []any{42.0, 43.0, 44.0}},
		{"method": "deleteMessages", "chat_id": "-100123", "message_ids": []any{77.0}},
	}, asked)

	status, answer = http.StatusBadRequest, `{"ok":false,"error_code":400,"description":"Bad Request: message can't be deleted"}`
	require.ErrorIs(t, service.DeletePublishedPost(t.Context(), "", "-100123", "42"), platform.ErrPostDeleteUnsupported)
}
