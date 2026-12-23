// Package providerinbox owns authenticated durable intake of provider comment
// callbacks. The engagement service owns canonical application of events.
package providerinbox

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/openpost/backend/internal/jobregistry"
	"github.com/openpost/backend/internal/models"
	servicecrypto "github.com/openpost/backend/internal/services/crypto"
	"github.com/uptrace/bun"
)

const MaxBodyBytes = 1 << 20

// drainBatch bounds how many receipts one drain job applies.
const drainBatch = 100

// CommentRefresher collects the comments one provider change announces. It
// must be idempotent: a process can stop after it returns and before the
// receipt is acknowledged. Never log the change.
type CommentRefresher func(ctx context.Context, accountID string, change json.RawMessage) error

type Service struct {
	db        *bun.DB
	encryptor *servicecrypto.TokenEncryptor
	refresh   CommentRefresher
	now       func() time.Time
}

func NewService(db *bun.DB, encryptor *servicecrypto.TokenEncryptor, refresh CommentRefresher) *Service {
	return &Service{db: db, encryptor: encryptor, refresh: refresh, now: func() time.Time { return time.Now().UTC() }}
}

// ScheduleDrain queues the job that applies stored receipts. Callers share one
// pending job.
func (s *Service) ScheduleDrain(ctx context.Context) error {
	_, _, err := jobregistry.Enqueue(ctx, s.db, jobregistry.Spec{
		Type: jobregistry.TypeProviderInboxDrain, Payload: "{}", RunAt: s.now(),
		Identity: jobregistry.Identity{ScopeID: "provider-inbox", DedupeKey: "drain"}, Coalesce: true,
	})
	return err
}

// HandleJob applies the receipts that are due.
func (s *Service) HandleJob(ctx context.Context, _ string) error {
	_, err := s.processPending(ctx)
	return err
}

type receipt struct {
	bun.BaseModel    `bun:"table:provider_inbox_receipts"`
	ID               string `bun:",pk"`
	ProviderAppID    string
	AccountID        string
	OAuthGrantID     string `bun:"oauth_grant_id"`
	EventKey         string
	Kind             string
	PayloadEncrypted []byte
	CreatedAt        time.Time
	ProcessedAt      time.Time `bun:",nullzero"`
	Attempts         int
	NextAttemptAt    time.Time
	LeaseOwner       string
	LeaseUntil       time.Time `bun:",nullzero"`
}

// receiptKindComment is the stored kind of a comment change.
const receiptKindComment = "engagement"

func eventKey(body []byte) string { hash := sha256.Sum256(body); return hex.EncodeToString(hash[:]) }

// processPending claims one batch of receipts and retains failures for retry.
// It runs from the durable job, in worker/all roles, so a web process never
// processes before ack.
func (s *Service) processPending(ctx context.Context) (int, error) {
	if s.refresh == nil || s.encryptor == nil {
		return 0, errors.New("provider inbox processor unavailable")
	}
	now := s.now()
	var candidates []receipt
	if err := s.db.NewSelect().Model(&candidates).Where("processed_at IS NULL AND next_attempt_at <= ? AND (lease_until IS NULL OR lease_until <= ?)", now, now).Order("created_at ASC").Limit(drainBatch).Scan(ctx); err != nil {
		return 0, err
	}
	count := 0
	for _, candidate := range candidates {
		now = s.now()
		owner := uuid.NewString()
		claimed, err := s.db.NewUpdate().Model((*receipt)(nil)).Set("lease_owner = ?", owner).Set("lease_until = ?", now.Add(time.Minute)).Where("id = ? AND processed_at IS NULL AND (lease_until IS NULL OR lease_until <= ?)", candidate.ID, now).Exec(ctx)
		if err != nil {
			return count, err
		}
		rows, err := claimed.RowsAffected()
		if err != nil {
			return count, err
		}
		if rows == 0 {
			continue
		}
		applyErr := s.processReceipt(ctx, candidate)
		update := s.db.NewUpdate().Model((*receipt)(nil)).Set("lease_owner = ''").Set("lease_until = NULL").Where("id = ? AND lease_owner = ?", candidate.ID, owner)
		if applyErr == nil {
			update = update.Set("processed_at = ?", s.now()).Set("payload_encrypted = ?", []byte{})
		} else {
			attempt := candidate.Attempts + 1
			delay := time.Second * time.Duration(1<<min(attempt, 10))
			update = update.Set("attempts = ?", attempt).Set("next_attempt_at = ?", s.now().Add(delay))
		}
		if _, err = update.Exec(ctx); err != nil {
			return count, err
		}
		if applyErr == nil {
			count++
		}
	}
	return count, nil
}

// Recheck authorization before decrypting a receipt from a prior process.
func (s *Service) processReceipt(ctx context.Context, candidate receipt) error {
	// Receipts of other kinds are leftovers nothing applies any more.
	if candidate.Kind != receiptKindComment {
		return nil
	}
	valid, err := s.bindingStillValid(ctx, candidate)
	if err != nil {
		return err
	}
	if !valid {
		return nil
	}
	payload, err := s.encryptor.Decrypt(candidate.PayloadEncrypted)
	if err != nil {
		return errors.New("provider receipt decryption failed")
	}
	var event metaEvent
	if err := json.Unmarshal([]byte(payload), &event); err != nil {
		return err
	}
	applyCtx, cancel := context.WithTimeout(ctx, 45*time.Second)
	defer cancel()
	return s.refresh(applyCtx, candidate.AccountID, event.Change)
}

func (s *Service) bindingStillValid(ctx context.Context, row receipt) (bool, error) {
	var account models.SocialAccount
	if err := s.db.NewSelect().Model(&account).Where("id = ? AND oauth_grant_id = ? AND is_active = ?", row.AccountID, row.OAuthGrantID, true).Scan(ctx); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return false, nil
		}
		return false, err
	}
	var grant models.OAuthGrant
	if err := s.db.NewSelect().Model(&grant).Where("id = ? AND workspace_id = ? AND revoked_at IS NULL", row.OAuthGrantID, account.WorkspaceID).Scan(ctx); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return false, nil
		}
		return false, err
	}
	return grant.ValidationStatus == "valid", nil
}

// Prune removes only acknowledged receipts after the provider retry window.
// Failed receipts remain inspectable and retryable. Completed payloads are
// erased immediately; the small deduplication key is retained for seven days.
func (s *Service) Prune(ctx context.Context) error {
	_, err := s.db.NewDelete().Model((*receipt)(nil)).Where("processed_at < ?", s.now().Add(-7*24*time.Hour)).Exec(ctx)
	return err
}
