package engagement

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"

	"github.com/uptrace/bun"

	"github.com/openpost/backend/internal/inboxactivity"
	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/notifications"
	"github.com/openpost/backend/internal/youtubepolicy"
)

// PostMovo: what a program answers on YouTube waits for a person (package
// youtubepolicy). The text is kept with its comment, Community shows it in the
// reply box, and the person sends it, changes it or throws it away.

// leftToPerson reports whether a person has to do this themselves.
func leftToPerson(ctx context.Context, network string) bool {
	return youtubepolicy.Outside(ctx) && youtubepolicy.IsYouTube(network)
}

// prepareReply keeps a program's answer with the comment, puts the comment
// back among those that wait for one and tells the person.
func prepareReply(ctx context.Context, tx bun.Tx, notes *notifications.Service, userID string, item models.EngagementItem, action, message string) error {
	if action != "reply" {
		return youtubepolicy.ErrPersonModerates
	}
	if _, err := tx.NewUpdate().Model((*models.EngagementItem)(nil)).
		Set("prepared_reply = ?", message).Set("prepared_reply_by = ?", youtubepolicy.Program(ctx)).
		Set("read_at = NULL").Set("archived_at = NULL").
		Where("id = ?", item.ID).Exec(ctx); err != nil {
		return err
	}
	if notes == nil {
		return nil
	}
	version := sha256.Sum256([]byte(message))
	return notes.AskToSendReply(ctx, tx, userID, item, hex.EncodeToString(version[:8]))
}

// withoutPreparedReply forgets the answer a program prepared.
func withoutPreparedReply(query *bun.UpdateQuery) *bun.UpdateQuery {
	return query.Set("prepared_reply = ''").Set("prepared_reply_by = ''")
}

// leaveProviderAction does the same for a comment that is named by its ID on
// the network. It reports whether the action was left to a person.
func leaveProviderAction(ctx context.Context, tx bun.Tx, input ProviderCommentActionInput) (bool, error) {
	if !youtubepolicy.Outside(ctx) {
		return false, nil
	}
	var account models.SocialAccount
	if err := tx.NewSelect().Model(&account).Where("id = ?", input.SocialAccountID).Scan(ctx); err != nil {
		return false, err
	}
	if !leftToPerson(ctx, account.Platform) {
		return false, nil
	}
	var item models.EngagementItem
	err := tx.NewSelect().Model(&item).
		Where("social_account_id = ? AND (remote_id = ? OR (native_remote_id <> '' AND native_remote_id = ?))",
			account.ID, input.ProviderCommentID, inboxactivity.NativeIdentity(account.Platform, input.ProviderCommentID)).
		Limit(1).Scan(ctx)
	if errors.Is(err, sql.ErrNoRows) && input.Action == "reply" {
		return true, youtubepolicy.ErrNoStoredComment
	}
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return true, err
	}
	return true, prepareReply(ctx, tx, input.Notifications, input.Actor.UserID, item, input.Action, input.Message)
}
