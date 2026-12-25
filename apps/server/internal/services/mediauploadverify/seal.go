package mediauploadverify

import (
	"context"
	"crypto/rand"
	"fmt"
	"log/slog"
	"path/filepath"
	"strings"
	"time"

	"github.com/uptrace/bun"

	"github.com/openpost/backend/internal/jobregistry"
	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/mediastore"
)

const (
	incomingPrefix = "incoming-"
	// addressLifetime is longer than any address for an upload stays valid.
	addressLifetime = 7 * time.Hour
	cleanupTimeout  = 10 * time.Second
)

// IncomingKey names the object a signed address may write. The address stays
// valid for a while after the upload is finished, so a file never keeps that name.
func IncomingKey(objectKey string) string { return incomingPrefix + objectKey }

func incoming(media *models.MediaAttachment) bool {
	return strings.HasPrefix(filepath.Base(media.FilePath), incomingPrefix)
}

// Seal copies a finished upload to a name nobody was told, before its content is
// checked. What was checked, and approved by a person, can then not be replaced
// through the address the file came in by. The row is read again when another
// request was faster.
func Seal(ctx context.Context, db *bun.DB, storage mediastore.BlobStorage, media *models.MediaAttachment) error {
	copier, ok := storage.(mediastore.CopyStorage)
	if !ok || !incoming(media) {
		return nil
	}
	from := filepath.Base(media.FilePath)
	extension := filepath.Ext(from)
	name := strings.TrimSuffix(strings.TrimPrefix(from, incomingPrefix), extension)
	to := name + "-" + strings.ToLower(rand.Text()) + extension

	if err := copier.Copy(ctx, from, to); err != nil {
		if again := db.NewSelect().Model(media).WherePK().Scan(ctx); again == nil && !incoming(media) {
			return nil
		}
		return fmt.Errorf("copy uploaded media: %w", err)
	}
	sealed := false
	err := db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		result, err := tx.NewUpdate().Model((*models.MediaAttachment)(nil)).Set("file_path = ?", to).
			Where("id = ? AND file_path = ? AND file_hash LIKE ?", media.ID, media.FilePath, "pending:%").Exec(ctx)
		if err != nil {
			return err
		}
		changed, err := result.RowsAffected()
		if err != nil || changed != 1 {
			return err
		}
		sealed = true
		return jobregistry.EnqueueStorageDeleteAt(ctx, tx, from, time.Now().Add(addressLifetime))
	})
	if err != nil || !sealed {
		remove(ctx, storage, to)
		if err != nil {
			return fmt.Errorf("record uploaded media: %w", err)
		}
		return db.NewSelect().Model(media).WherePK().Scan(ctx)
	}
	media.FilePath = to
	// The job deletes it again, also what is written there until then.
	remove(ctx, storage, from)
	return nil
}

func remove(ctx context.Context, storage mediastore.BlobStorage, key string) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), cleanupTimeout)
	defer cancel()
	if err := storage.Delete(ctx, key); err != nil {
		slog.WarnContext(ctx, "a copy of an upload stays behind", "key", key, "error", err)
	}
}
