package telegram

import (
	"context"
	"errors"
	"net/http"
	"strconv"

	"github.com/openpost/backend/internal/platform"
)

// PinningBotAPI pins messages in a chat.
type PinningBotAPI interface {
	PinMessage(ctx context.Context, chatID string, messageID int64, pinned bool) error
}

// PinMessage pins a message without telling the members, or takes the pin away.
func (api *HTTPBotAPI) PinMessage(ctx context.Context, chatID string, messageID int64, pinned bool) error {
	input := map[string]any{"chat_id": chatID, "message_id": messageID}
	if !pinned {
		return api.call(ctx, "unpinChatMessage", input, &struct{}{})
	}
	input["disable_notification"] = true
	return api.call(ctx, "pinChatMessage", input, &struct{}{})
}

// PinPublishedPost pins the first message of a post.
func (service *Service) PinPublishedPost(ctx context.Context, _ string, post platform.PublishedPost, pinned bool) error {
	api, ok := service.api.(PinningBotAPI)
	if !ok {
		return ErrProviderUnavailable
	}
	messageID, err := strconv.ParseInt(post.ExternalID, 10, 64)
	if err != nil {
		return errors.New("telegram pin: invalid message ID")
	}
	err = api.PinMessage(ctx, post.AccountID, messageID, pinned)
	var answer *platform.HTTPError
	if errors.As(err, &answer) && (answer.StatusCode == http.StatusBadRequest || answer.StatusCode == http.StatusForbidden) {
		// Telegram explains itself in words only, for a missing right and for a
		// missing message alike.
		return &platform.RefusedError{Message: "Telegram didn't change the pin. Let the bot pin messages in the group, or edit messages in the channel, and check that the post is still there."}
	}
	return err
}
