package publicationauth

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/uptrace/bun"

	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/youtubepolicy"
)

// PostMovo: a video that a program plans for YouTube waits until a person
// approved it (package youtubepolicy). An approval covers exactly one version:
// a new video, text or setting needs a new one, a new time does not.

// ByPerson reports whether the signed-in person confirmed a write. Every other
// origin is a program acting for them. Legacy is a sign-in from before
// sessions had IDs.
func (actor Actor) ByPerson() bool {
	return actor.Origin == OriginBrowser || actor.Origin == OriginLegacy
}

// ApproveUpload records that a person approved the current version of a post's
// YouTube videos: of one channel, or of every one if accountID is empty.
func ApproveUpload(ctx context.Context, db bun.IDB, publicationID, accountID, userID string) error {
	renditionIDs := []string{}
	query := db.NewSelect().Model((*models.Rendition)(nil)).Column("id").
		Where("publication_id = ? AND platform = ?", publicationID, youtubepolicy.Platform)
	if accountID != "" {
		query = query.Where("social_account_id = ?", accountID)
	}
	if err := query.Scan(ctx, &renditionIDs); err != nil {
		return fmt.Errorf("load YouTube destinations: %w", err)
	}
	if len(renditionIDs) == 0 {
		return nil
	}
	versions, err := snapshotsForRenditions(ctx, db, publicationID, renditionIDs)
	if err != nil {
		return err
	}
	for _, version := range versions {
		if err := storeApproval(ctx, db, models.YouTubeUploadApproval{
			PublicationID: publicationID, SocialAccountID: version.SocialAccountID,
			ContentHash: version.ContentHash, MediaHash: version.MediaHash, SettingsHash: version.SettingsHash,
			ApprovedByID: userID, ApprovedAt: time.Now().UTC(),
		}); err != nil {
			return err
		}
	}
	return nil
}

// WithdrawApprovals forgets what was approved of a post: taking it out of the
// queue takes the approval back.
func WithdrawApprovals(ctx context.Context, db bun.IDB, publicationID string) error {
	if _, err := db.NewDelete().Model((*models.YouTubeUploadApproval)(nil)).
		Where("publication_id = ?", publicationID).Exec(ctx); err != nil {
		return fmt.Errorf("withdraw YouTube approvals: %w", err)
	}
	return nil
}

// UploadApproved reports whether a person approved the version of the video
// this receipt was given for.
func UploadApproved(ctx context.Context, db bun.IDB, receipt models.PublicationAuthorization) (bool, error) {
	approved, err := db.NewSelect().Model((*models.YouTubeUploadApproval)(nil)).
		Where("publication_id = ? AND social_account_id = ?", receipt.PublicationID, receipt.SocialAccountID).
		Where("content_hash = ? AND media_hash = ? AND settings_hash = ?", receipt.ContentHash, receipt.MediaHash, receipt.SettingsHash).
		Exists(ctx)
	if err != nil {
		return false, fmt.Errorf("load YouTube approval: %w", err)
	}
	return approved, nil
}

// AwaitingApproval returns which of these YouTube destinations were last sent
// or planned in a version that no person approved.
func AwaitingApproval(ctx context.Context, db bun.IDB, publicationIDs, renditionIDs []string) ([]string, error) {
	waiting := []string{}
	if len(renditionIDs) == 0 {
		return waiting, nil
	}
	latest := db.NewSelect().Model((*models.PublicationAuthorization)(nil)).
		DistinctOn("rendition_id").
		Column("rendition_id", "publication_id", "social_account_id", "content_hash", "media_hash", "settings_hash").
		Where("publication_id IN (?) AND rendition_id IN (?)", bun.List(publicationIDs), bun.List(renditionIDs)).
		Where("action = ?", ActionPublish).
		Order("rendition_id", "confirmed_at DESC", "created_at DESC")
	err := db.NewSelect().TableExpr("(?) AS receipt", latest).
		ColumnExpr("receipt.rendition_id").
		Where("NOT EXISTS (?)", db.NewSelect().Model((*models.YouTubeUploadApproval)(nil)).ModelTableExpr("youtube_upload_approvals AS approval").
			ColumnExpr("1").
			Where("approval.publication_id = receipt.publication_id AND approval.social_account_id = receipt.social_account_id").
			Where("approval.content_hash = receipt.content_hash AND approval.media_hash = receipt.media_hash AND approval.settings_hash = receipt.settings_hash")).
		Scan(ctx, &waiting)
	if err != nil {
		return nil, fmt.Errorf("load YouTube videos awaiting approval: %w", err)
	}
	return waiting, nil
}

// WaitingUploads returns the receipts of YouTube videos that no person has
// approved in this version.
func WaitingUploads(ctx context.Context, db bun.IDB, receipts []models.PublicationAuthorization) ([]models.PublicationAuthorization, error) {
	uploads, err := youTubeReceipts(ctx, db, receipts, func(query *bun.SelectQuery) *bun.SelectQuery {
		// The person posts reminder destinations themselves.
		return query.Where("status <> ? AND delivery_mode <> ?", models.RenditionStatusPublished, models.DeliveryReminder)
	})
	if err != nil {
		return nil, err
	}
	waiting := uploads[:0]
	for _, receipt := range uploads {
		approved, err := UploadApproved(ctx, db, receipt)
		if err != nil {
			return nil, err
		}
		if !approved {
			waiting = append(waiting, receipt)
		}
	}
	return waiting, nil
}

// approveOwnUploads records the approval that lies in what a person does
// themselves: they send or plan the video, or change one that was approved.
// Moving or changing a video that still waits leaves it waiting, because the
// person did not say that it may go out.
func approveOwnUploads(ctx context.Context, db bun.IDB, input BatchInput, receipts []models.PublicationAuthorization) error {
	if input.Action != ActionPublish || !input.Actor.ByPerson() || youtubepolicy.Outside(ctx) {
		return nil
	}
	videos, err := youTubeReceipts(ctx, db, receipts, func(query *bun.SelectQuery) *bun.SelectQuery { return query })
	if err != nil {
		return err
	}
	for _, receipt := range videos {
		if input.OnlyChanged {
			waited, err := earlierVersionWaits(ctx, db, receipt)
			if err != nil {
				return err
			}
			if waited {
				continue
			}
		}
		if err := storeApproval(ctx, db, models.YouTubeUploadApproval{
			PublicationID: receipt.PublicationID, SocialAccountID: receipt.SocialAccountID,
			ContentHash: receipt.ContentHash, MediaHash: receipt.MediaHash, SettingsHash: receipt.SettingsHash,
			ApprovedByID: input.Actor.UserID, ApprovedAt: receipt.ConfirmedAt,
		}); err != nil {
			return err
		}
	}
	return nil
}

// youTubeReceipts keeps the receipts of these YouTube destinations.
func youTubeReceipts(ctx context.Context, db bun.IDB, receipts []models.PublicationAuthorization, which func(*bun.SelectQuery) *bun.SelectQuery) ([]models.PublicationAuthorization, error) {
	renditionIDs := make([]string, 0, len(receipts))
	for _, receipt := range receipts {
		renditionIDs = append(renditionIDs, receipt.RenditionID)
	}
	onYouTube := []string{}
	if err := which(db.NewSelect().Model((*models.Rendition)(nil)).Column("id").
		Where("id IN (?) AND platform = ?", bun.List(renditionIDs), youtubepolicy.Platform)).
		Scan(ctx, &onYouTube); err != nil {
		return nil, fmt.Errorf("load YouTube destinations: %w", err)
	}
	return slices.DeleteFunc(slices.Clone(receipts), func(receipt models.PublicationAuthorization) bool {
		return !slices.Contains(onYouTube, receipt.RenditionID)
	}), nil
}

// earlierVersionWaits reports whether the channel's video was already planned
// before this receipt and nobody had approved it.
func earlierVersionWaits(ctx context.Context, db bun.IDB, receipt models.PublicationAuthorization) (bool, error) {
	var earlier models.PublicationAuthorization
	err := db.NewSelect().Model(&earlier).
		Where("publication_id = ? AND social_account_id = ?", receipt.PublicationID, receipt.SocialAccountID).
		Where("action = ? AND batch_id <> ?", ActionPublish, receipt.BatchID).
		Order("confirmed_at DESC", "created_at DESC").Limit(1).Scan(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("load earlier YouTube receipt: %w", err)
	}
	approved, err := UploadApproved(ctx, db, earlier)
	return !approved, err
}

func storeApproval(ctx context.Context, db bun.IDB, approval models.YouTubeUploadApproval) error {
	if _, err := db.NewInsert().Model(&approval).On("CONFLICT DO NOTHING").Exec(ctx); err != nil {
		return fmt.Errorf("store YouTube approval: %w", err)
	}
	return nil
}
