package telegram

// PostMovo fork: delete a published post in its Telegram chat.

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/openpost/backend/internal/platform"
)

// DeletingBotAPI removes messages from a chat.
type DeletingBotAPI interface {
	DeleteMessages(ctx context.Context, chatID string, messageIDs []int64) error
}

// DeleteMessages deletes up to 100 messages. Telegram skips the ones that are
// already gone.
func (api *HTTPBotAPI) DeleteMessages(ctx context.Context, chatID string, messageIDs []int64) error {
	return api.call(ctx, "deleteMessages", map[string]any{"chat_id": chatID, "message_ids": messageIDs}, &struct{}{})
}

// DeletePublishedPost deletes every message of the post that starts with
// externalID: an album is one message per file, and a long text continues in
// further messages.
func (service *Service) DeletePublishedPost(ctx context.Context, _, accountID, externalID string) error {
	api, ok := service.api.(DeletingBotAPI)
	if !ok {
		return fmt.Errorf("telegram delete post: %w", platform.ErrPostDeleteUnsupported)
	}
	first, err := strconv.ParseInt(externalID, 10, 64)
	if err != nil {
		return errors.New("telegram delete post: invalid message ID")
	}
	var messageIDs []int64
	if err := service.db.NewRaw(`SELECT part.message_id::bigint FROM telegram_publish_receipts AS part
		WHERE part.status = ? AND part.operation_id IN (
			SELECT lead.operation_id FROM telegram_publish_receipts AS lead
			JOIN renditions ON renditions.id = lead.rendition_id
			JOIN social_accounts AS account ON account.id = renditions.social_account_id
			WHERE lead.message_id = ? AND lead.status = ? AND account.platform = 'telegram' AND account.account_id = ?
		) ORDER BY part.message_index`,
		telegramReceiptAccepted, externalID, telegramReceiptAccepted, accountID).Scan(ctx, &messageIDs); err != nil {
		return ErrPersistenceFailed
	}
	if len(messageIDs) == 0 {
		messageIDs = []int64{first}
	}
	err = api.DeleteMessages(ctx, accountID, messageIDs)
	var answer *platform.HTTPError
	if errors.As(err, &answer) && (answer.StatusCode == http.StatusBadRequest || answer.StatusCode == http.StatusForbidden) {
		// The bot left the chat, or the message is older than the 48 hours
		// Telegram gives bots.
		return fmt.Errorf("telegram delete post: %w", platform.ErrPostDeleteUnsupported)
	}
	return err
}
