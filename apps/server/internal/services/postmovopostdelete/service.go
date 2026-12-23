// Package postmovopostdelete deletes a published post from its network
// (PostMovo, as Buffer). A request records the destination as deleting and
// queues one durable provider write; the post stays in Sent, marked deleted.
package postmovopostdelete

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/uptrace/bun"

	"github.com/openpost/backend/internal/jobregistry"
	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/platform"
	"github.com/openpost/backend/internal/services/analytics"
	"github.com/openpost/backend/internal/services/providerwrite"
)

// Deletion states.
const (
	StateDeleting = "deleting"
	StateDeleted  = "deleted"
	StateFailed   = "failed"
	// StateGone is read-only: analytics found the post missing on its
	// network without PostMovo deleting it.
	StateGone = "gone"
)

// runningJobStatuses are the states in which a deletion's job can still
// record its outcome.
var runningJobStatuses = []string{"pending", "processing"}

// CodeReconnectRequired marks a failure that reconnecting the account fixes.
const CodeReconnectRequired = "reconnect_required"

var (
	ErrNotFound     = errors.New("published destination not found")
	ErrNotPublished = errors.New("the destination is not published")
)

// UnsupportedError is a network or connection that cannot delete posts.
type UnsupportedError struct{ Reason string }

func (e *UnsupportedError) Error() string { return e.Reason }

// ReconnectError is a connection whose grant lacks the delete permission.
type ReconnectError struct{ Network string }

func (e *ReconnectError) Error() string {
	return e.Network + " needs one more permission. Reconnect the account to allow PostMovo to delete posts, then try again."
}

// Deletion is one destination's network deletion.
type Deletion struct {
	bun.BaseModel `bun:"table:network_post_deletions"`

	RenditionID   string    `bun:"rendition_id,pk"`
	WorkspaceID   string    `bun:"workspace_id,notnull"`
	PublicationID string    `bun:"publication_id,notnull"`
	State         string    `bun:"state,notnull"`
	JobID         string    `bun:"job_id,notnull"`
	RequestedBy   string    `bun:"requested_by,notnull"`
	ErrorCode     string    `bun:"error_code,notnull"`
	ErrorMessage  string    `bun:"error_message,notnull"`
	DeletedAt     time.Time `bun:"deleted_at,nullzero"`
	CreatedAt     time.Time `bun:"created_at,notnull"`
	UpdatedAt     time.Time `bun:"updated_at,notnull"`
}

// TokenSource supplies a valid provider token for an account.
type TokenSource interface {
	GetValidAccessToken(ctx context.Context, accountID string) (string, error)
	ForceRefreshAccessToken(ctx context.Context, accountID string) (string, error)
}

type Service struct {
	db          *bun.DB
	tokens      TokenSource
	providersMu sync.RWMutex
	providers   map[string]platform.PublishedPostDeleter
	now         func() time.Time
}

func New(db *bun.DB, tokens TokenSource) *Service {
	return &Service{
		db: db, tokens: tokens,
		providers: map[string]platform.PublishedPostDeleter{},
		now:       func() time.Time { return time.Now().UTC() },
	}
}

// SetProvider registers an adapter when it can delete posts.
func (s *Service) SetProvider(name string, adapter any) {
	deleter, ok := adapter.(platform.PublishedPostDeleter)
	s.providersMu.Lock()
	defer s.providersMu.Unlock()
	if ok {
		s.providers[name] = deleter
	} else {
		delete(s.providers, name)
	}
}

func (s *Service) provider(key string) platform.PublishedPostDeleter {
	s.providersMu.RLock()
	defer s.providersMu.RUnlock()
	return s.providers[key]
}

type jobPayload struct {
	RenditionID string `json:"rendition_id"`
}

type destination struct {
	Rendition     models.Rendition
	Account       models.SocialAccount
	GrantedScopes string
}

func loadDestination(ctx context.Context, db bun.IDB, where string, args ...any) (*destination, error) {
	var rendition models.Rendition
	if err := db.NewSelect().Model(&rendition).Where(where, args...).Limit(1).Scan(ctx); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("load destination: %w", err)
	}
	var account models.SocialAccount
	if err := db.NewSelect().Model(&account).Where("id = ?", rendition.SocialAccountID).Scan(ctx); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("load destination account: %w", err)
	}
	scopes := account.GrantedScopes
	if account.OAuthGrantID != "" {
		var grant string
		err := db.NewSelect().Table("oauth_grants").Column("granted_scopes").Where("id = ?", account.OAuthGrantID).Scan(ctx, &grant)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("load destination grant: %w", err)
		}
		if strings.TrimSpace(grant) != "" {
			scopes = grant
		}
	}
	return &destination{Rendition: rendition, Account: account, GrantedScopes: scopes}, nil
}

// Support reports whether the account can delete its posts.
func Support(account models.SocialAccount, grantedScopes string) platform.PostDeleteSupport {
	return platform.PostDeleteSupportFor(account.Platform, account.CapabilityState, account.PublishingConnectionID, grantedScopes)
}

// Request queues deleting one published destination of a publication. The
// caller has authorized editing the publication. Asking again while a delete
// runs, or after it finished, returns the existing record. A delete whose job
// ended without recording an outcome can be asked for again.
func (s *Service) Request(ctx context.Context, workspaceID, publicationID, accountID, userID string) (*Deletion, error) {
	var result *Deletion
	err := s.db.RunInTx(ctx, &sql.TxOptions{}, func(txCtx context.Context, tx bun.Tx) error {
		target, err := loadDestination(txCtx, tx, "publication_id = ? AND social_account_id = ?", publicationID, accountID)
		if err != nil {
			return err
		}
		if target.Rendition.Status != models.RenditionStatusPublished || strings.TrimSpace(target.Rendition.ExternalID) == "" {
			return ErrNotPublished
		}
		var existing Deletion
		err = tx.NewSelect().Model(&existing).Where("rendition_id = ?", target.Rendition.ID).For("UPDATE").Scan(txCtx)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("load deletion: %w", err)
		}
		if err == nil {
			settled, stateErr := stillStands(txCtx, tx, existing)
			if stateErr != nil {
				return stateErr
			}
			if settled {
				result = &existing
				return nil
			}
		}
		support := Support(target.Account, target.GrantedScopes)
		if !support.Supported {
			return &UnsupportedError{Reason: support.Reason}
		}
		if support.ReconnectRequired {
			return &ReconnectError{Network: networkName(target.Account.Platform)}
		}
		now := s.now()
		deletion := &Deletion{
			RenditionID: target.Rendition.ID, WorkspaceID: workspaceID, PublicationID: publicationID,
			State: StateDeleting, JobID: uuid.NewString(), RequestedBy: userID,
			CreatedAt: now, UpdatedAt: now,
		}
		if _, err := tx.NewInsert().Model(deletion).
			On("CONFLICT (rendition_id) DO UPDATE").
			Set("state = EXCLUDED.state, job_id = EXCLUDED.job_id, requested_by = EXCLUDED.requested_by").
			Set("error_code = '', error_message = '', deleted_at = NULL, updated_at = EXCLUDED.updated_at").
			Exec(txCtx); err != nil {
			return fmt.Errorf("record deletion: %w", err)
		}
		payload, _ := json.Marshal(jobPayload{RenditionID: target.Rendition.ID})
		if _, _, err := jobregistry.Enqueue(txCtx, tx, jobregistry.Spec{
			Type: jobregistry.TypePostmovoPostDelete, Payload: string(payload), ID: deletion.JobID,
		}); err != nil {
			return fmt.Errorf("queue deletion: %w", err)
		}
		result = deletion
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

// stillStands reports whether a recorded deletion finished or is still running.
func stillStands(ctx context.Context, db bun.IDB, deletion Deletion) (bool, error) {
	if deletion.State != StateDeleting {
		return deletion.State == StateDeleted, nil
	}
	running, err := db.NewSelect().Model((*models.Job)(nil)).
		Where("id = ?", deletion.JobID).
		Where("status IN (?)", bun.List(runningJobStatuses)).
		Exists(ctx)
	if err != nil {
		return false, fmt.Errorf("load deletion job: %w", err)
	}
	return running, nil
}

// HandleJob deletes the post on its network and records the outcome. A
// provider failure is recorded on the deletion and completes the job: people
// retry from the post, which starts a new write.
func (s *Service) HandleJob(ctx context.Context, payload string) error {
	var input jobPayload
	if err := json.Unmarshal([]byte(payload), &input); err != nil || input.RenditionID == "" {
		return fmt.Errorf("invalid post delete payload")
	}
	execution, _ := providerwrite.JobExecutionFromContext(ctx)
	var deletion Deletion
	if err := s.db.NewSelect().Model(&deletion).Where("rendition_id = ?", input.RenditionID).Scan(ctx); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil // The post was removed from PostMovo meanwhile.
		}
		return fmt.Errorf("load deletion: %w", err)
	}
	if deletion.State != StateDeleting || (execution.ID != "" && deletion.JobID != execution.ID) {
		return nil
	}
	target, err := loadDestination(ctx, s.db, "id = ?", input.RenditionID)
	if err != nil {
		return err
	}
	deleteErr := s.deleteOnNetwork(ctx, deletion, target)
	if deleteErr == nil {
		return s.finish(ctx, deletion, target, StateDeleted, "", "")
	}
	code, message := failureFor(target.Account.Platform, deleteErr)
	log.Printf("postmovo post delete for %s rendition %s failed: %v", target.Account.Platform, target.Rendition.ID, deleteErr)
	return s.finish(ctx, deletion, target, StateFailed, code, message)
}

func (s *Service) deleteOnNetwork(ctx context.Context, deletion Deletion, target *destination) error {
	account := target.Account
	support := Support(account, target.GrantedScopes)
	if !support.Supported {
		return &UnsupportedError{Reason: support.Reason}
	}
	key := platform.AccountProviderKey(account.Platform, account.InstanceURL, account.CapabilityState)
	adapter := s.provider(key)
	if adapter == nil {
		return &UnsupportedError{Reason: "PostMovo can't reach " + networkName(account.Platform) + " right now. Try again later."}
	}
	// A network PostMovo's own bot posts to has no account token.
	_, instanceCredential := adapter.(platform.InstanceCredentialPublisher)
	if s.tokens == nil && !instanceCredential {
		return errors.New("account token source unavailable")
	}
	externalID := strings.TrimSpace(target.Rendition.ExternalID)
	posts, err := s.threadPosts(ctx, target.Rendition.ID, externalID)
	if err != nil {
		return err
	}
	fingerprint, err := providerwrite.Fingerprint("postmovo-post-delete-v1", map[string]string{
		"rendition_id": target.Rendition.ID, "external_id": externalID,
	})
	if err != nil {
		return err
	}
	_, err = providerwrite.New(s.db).Execute(ctx, providerwrite.Input{
		OperationID: "postmovo-post-delete:" + deletion.JobID, JobID: deletion.JobID,
		WorkspaceID: deletion.WorkspaceID, SocialAccountID: account.ID, TargetKey: key,
		Provider: account.Platform, Operation: "post_delete", PayloadFingerprint: fingerprint,
	}, func(sendCtx context.Context, control *providerwrite.Control) (platform.PublishResult, error) {
		var token string
		if !instanceCredential {
			var tokenErr error
			if token, tokenErr = s.tokens.GetValidAccessToken(sendCtx, account.ID); tokenErr != nil {
				return platform.PublishResult{}, tokenErr
			}
		}
		if beginErr := control.Begin(platform.PublishResult{ProviderState: "post_delete", RetrySafety: platform.PublishRetryIdempotent}); beginErr != nil {
			return platform.PublishResult{}, beginErr
		}
		for _, post := range posts {
			callErr := adapter.DeletePublishedPost(sendCtx, token, account.AccountID, post)
			if isExpiredToken(callErr) && !instanceCredential {
				if refreshed, refreshErr := s.tokens.ForceRefreshAccessToken(sendCtx, account.ID); refreshErr == nil {
					token = refreshed
					callErr = adapter.DeletePublishedPost(sendCtx, token, account.AccountID, post)
				}
			}
			if callErr != nil {
				return platform.PublishResult{}, callErr
			}
		}
		// A delete leaves no new ID; name the deleted post so the write
		// records as accepted rather than ambiguous.
		return platform.AcceptedPublishResult(externalID), nil
	}, nil)
	return err
}

// threadPosts lists everything a destination published, the last reply first
// and its root last, so a failure part way leaves a thread that still reads.
func (s *Service) threadPosts(ctx context.Context, renditionID, rootID string) ([]string, error) {
	posts := make([]string, 0, 1)
	err := s.db.NewSelect().Model((*models.RenditionSegment)(nil)).Column("external_id").
		Where("rendition_id = ? AND external_id NOT IN ('', ?)", renditionID, rootID).
		OrderExpr("position DESC").Scan(ctx, &posts)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("load thread posts: %w", err)
	}
	return append(posts, rootID), nil
}

func (s *Service) finish(ctx context.Context, deletion Deletion, target *destination, state, code, message string) error {
	now := s.now()
	return s.db.RunInTx(ctx, &sql.TxOptions{}, func(txCtx context.Context, tx bun.Tx) error {
		query := tx.NewUpdate().Model((*Deletion)(nil)).
			Set("state = ?", state).
			Set("error_code = ?", code).
			Set("error_message = ?", message).
			Set("updated_at = ?", now).
			Where("rendition_id = ? AND job_id = ? AND state = ?", deletion.RenditionID, deletion.JobID, StateDeleting)
		if state == StateDeleted {
			query = query.Set("deleted_at = ?", now)
		}
		result, err := query.Exec(txCtx)
		if err != nil {
			return fmt.Errorf("record deletion outcome: %w", err)
		}
		if rows, _ := result.RowsAffected(); rows == 0 || state != StateDeleted {
			return nil
		}
		// Insights, Top posts and Sent numbers leave a deleted post out and
		// stop collecting its metrics.
		return analytics.MarkRenditionRemoved(txCtx, tx, target.Rendition.ID, target.Account, now,
			"postmovo_deleted", "Deleted from "+networkName(target.Account.Platform)+" in PostMovo.")
	})
}

func isExpiredToken(err error) bool {
	var providerErr *platform.HTTPError
	return errors.As(err, &providerErr) && providerErr.StatusCode == http.StatusUnauthorized
}

// failureFor words a failed delete for people. Provider text never reaches
// the message.
func failureFor(provider string, err error) (string, string) {
	name := networkName(provider)
	var unsupported *UnsupportedError
	switch {
	case errors.As(err, &unsupported):
		return "unsupported", unsupported.Reason
	case errors.Is(err, platform.ErrPostDeleteUnsupported) && strings.EqualFold(provider, "telegram"):
		return "unsupported", "Telegram no longer lets PostMovo delete this post. Delete it in the Telegram app."
	case errors.Is(err, platform.ErrPostDeleteUnsupported):
		return "unsupported", name + " doesn't let this connection delete posts. Delete it in the " + name + " app."
	case errors.Is(err, platform.ErrPostDeletePermission), isExpiredToken(err):
		return CodeReconnectRequired, (&ReconnectError{Network: name}).Error()
	}
	var outcome *providerwrite.OutcomeError
	if errors.As(err, &outcome) && outcome.Kind == providerwrite.StatusAmbiguous {
		return codeOutcomeUnknown, outcomeUnknownMessage(name)
	}
	var providerErr *platform.HTTPError
	if errors.As(err, &providerErr) {
		if providerErr.StatusCode == http.StatusTooManyRequests {
			return "rate_limited", name + " is limiting requests right now. Try again in a few minutes."
		}
		code := providerErr.Code
		if code == "" {
			code = fmt.Sprintf("http_%d", providerErr.StatusCode)
		}
		if message := platform.MetaFailureMessage(providerErr.Code); message != "" {
			return code, message
		}
		return code, name + " didn't delete the post. Try again."
	}
	return "delete_failed", name + " didn't delete the post. Try again."
}

const codeOutcomeUnknown = "outcome_unknown"

func outcomeUnknownMessage(network string) string {
	return "PostMovo couldn't confirm that " + network + " deleted the post. Try again."
}

func networkName(provider string) string {
	switch strings.ToLower(provider) {
	case "facebook":
		return "Facebook"
	case "instagram":
		return "Instagram"
	case "youtube":
		return "YouTube"
	case "tiktok":
		return "TikTok"
	}
	if provider == "" {
		return "The network"
	}
	return strings.ToUpper(provider[:1]) + provider[1:]
}
