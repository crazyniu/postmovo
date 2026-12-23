package providerreadiness

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/openpost/backend/internal/capabilities"
	"github.com/openpost/backend/internal/models"
	"github.com/uptrace/bun"
)

var ErrLedgerFactNotFound = errors.New("provider readiness ledger fact not found")

type Ledger interface {
	LatestApprovalReview(context.Context, Subject) (*ApprovalReview, error)
	LatestCertification(context.Context, Subject, EvidenceKind, string) (*CertificationEvidence, error)
	EffectiveRuntimeControl(context.Context, Subject, time.Time) (RuntimeControl, error)
}

// AuthorizationSource resolves the canonical grant or bot installation for an
// account. It is intentionally separate from Ledger so pure evaluation tests
// can use a fact-only ledger while runtime callers share one authorization
// boundary.
type AuthorizationSource interface {
	AuthorizationForAccount(context.Context, models.SocialAccount, time.Time) (AuthorizationEvidence, error)
}

type Repository struct {
	db bun.IDB
}

func NewRepository(db bun.IDB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) AuthorizationForAccount(
	ctx context.Context,
	account models.SocialAccount,
	now time.Time,
) (AuthorizationEvidence, error) {
	if r == nil || r.db == nil {
		return AuthorizationEvidence{}, errors.New("provider readiness repository is unavailable")
	}
	if account.PublishingConnectionID != "" {
		return r.publishingAuthorization(ctx, account)
	}
	if account.Platform == capabilities.ProviderTelegram {
		return r.telegramAuthorization(ctx, account, now)
	}
	if strings.TrimSpace(account.OAuthGrantID) == "" {
		return AuthorizationForAccount(account, nil, now), nil
	}
	var grant models.OAuthGrant
	err := r.db.NewSelect().Model(&grant).
		Where("id = ?", account.OAuthGrantID).
		Where("workspace_id = ?", account.WorkspaceID).
		Where("provider = ?", account.Platform).
		Where("instance_url = ?", account.InstanceURL).
		Limit(1).
		Scan(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return AuthorizationForAccount(account, nil, now), nil
	}
	if err != nil {
		return AuthorizationEvidence{}, fmt.Errorf("load provider authorization: %w", err)
	}
	return AuthorizationForAccount(account, &grant, now), nil
}

// Telegram grants posting access to the installed bot, without a user OAuth grant.
func (r *Repository) telegramAuthorization(ctx context.Context, account models.SocialAccount, now time.Time) (AuthorizationEvidence, error) {
	denied := AuthorizationForAccount(account, nil, now)
	if !account.IsActive {
		return denied, nil
	}
	var connection models.TelegramConnection
	err := r.db.NewSelect().Model(&connection).
		Where("social_account_id = ?", account.ID).
		Where("workspace_id = ?", account.WorkspaceID).
		Where("chat_id = ?", account.AccountID).
		Scan(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return denied, nil
	}
	if err != nil {
		return AuthorizationEvidence{}, fmt.Errorf("load Telegram installation authorization: %w", err)
	}
	if connection.InstalledAt.IsZero() || connection.PermissionsVerifiedAt.IsZero() {
		return denied, nil
	}
	return AuthorizationEvidence{State: AuthorizationStateValid, ValidatedAt: connection.PermissionsVerifiedAt}, nil
}

func (r *Repository) LatestApprovalReview(ctx context.Context, subject Subject) (*ApprovalReview, error) {
	if r == nil || r.db == nil {
		return nil, errors.New("provider readiness repository is unavailable")
	}
	var row models.ProviderApprovalReview
	err := r.db.NewSelect().Model(&row).
		Where("provider = ?", subject.Provider).
		Where("app_fingerprint = ?", subject.AppFingerprint).
		Where("provider_environment = ?", subject.ProviderEnvironment).
		Where("instance_fingerprint = ?", subject.InstanceFingerprint).
		OrderExpr("reviewed_at DESC, created_at DESC, id DESC").
		Limit(1).
		Scan(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrLedgerFactNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("load provider approval review: %w", err)
	}
	return approvalReviewFromModel(row), nil
}

func (r *Repository) LatestCertification(
	ctx context.Context,
	subject Subject,
	kind EvidenceKind,
	accountReferenceHash string,
) (*CertificationEvidence, error) {
	if r == nil || r.db == nil {
		return nil, errors.New("provider readiness repository is unavailable")
	}
	var row models.ProviderCertificationRun
	query := r.db.NewSelect().Model(&row).
		Where("provider = ?", subject.Provider).
		Where("app_fingerprint = ?", subject.AppFingerprint).
		Where("deployment_environment = ?", subject.DeploymentEnvironment).
		Where("provider_environment = ?", subject.ProviderEnvironment).
		Where("instance_fingerprint = ?", subject.InstanceFingerprint).
		Where("account_kind = ?", subject.AccountKind).
		Where("output_profile = ?", subject.OutputProfile).
		Where("operation = ?", subject.Operation).
		Where("policy_mode = ?", subject.PolicyMode).
		Where("evidence_kind = ?", kind)
	if kind == EvidenceKindLive {
		if !digestPattern.MatchString(accountReferenceHash) {
			return nil, errors.New("live provider certification account reference is invalid")
		}
		query = query.Where("account_reference_hash = ?", accountReferenceHash)
	}
	err := query.
		OrderExpr("tested_at DESC, created_at DESC, id DESC").
		Limit(1).
		Scan(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrLedgerFactNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("load provider certification: %w", err)
	}

	var checks []models.ProviderCertificationCheck
	if err := r.db.NewSelect().Model(&checks).
		Where("certification_run_id = ?", row.ID).
		OrderExpr("kind ASC, id ASC").
		Scan(ctx); err != nil {
		return nil, fmt.Errorf("load provider certification checks: %w", err)
	}
	return certificationFromModels(row, checks)
}

func (r *Repository) EffectiveRuntimeControl(ctx context.Context, subject Subject, now time.Time) (RuntimeControl, error) {
	if r == nil || r.db == nil {
		return RuntimeControl{}, errors.New("provider readiness repository is unavailable")
	}
	var rows []models.ProviderRuntimeControlEvent
	err := r.db.NewSelect().Model(&rows).
		Where("provider = ?", subject.Provider).
		Where("app_fingerprint = '' OR app_fingerprint = ?", subject.AppFingerprint).
		Where("deployment_environment = '' OR deployment_environment = ?", subject.DeploymentEnvironment).
		Where("provider_environment = '' OR provider_environment = ?", subject.ProviderEnvironment).
		Where("instance_fingerprint = '' OR instance_fingerprint = ?", subject.InstanceFingerprint).
		Where("account_kind = '' OR account_kind = ?", subject.AccountKind).
		Where("output_profile = '' OR output_profile = ?", subject.OutputProfile).
		Where("operation = '' OR operation = ?", subject.Operation).
		Where("policy_mode = '' OR policy_mode = ?", subject.PolicyMode).
		Where("starts_at <= ?", now).
		Where("expires_at IS NULL OR expires_at > ?", now).
		OrderExpr("created_at DESC, id DESC").
		Scan(ctx)
	if err != nil {
		return RuntimeControl{}, fmt.Errorf("load provider runtime controls: %w", err)
	}
	if len(rows) == 0 {
		return RuntimeControl{}, ErrLedgerFactNotFound
	}

	seenScopes := make(map[string]struct{}, len(rows))
	effective := RuntimeControl{State: RuntimeControlStateEnabled}
	found := false
	for _, row := range rows {
		key := runtimeControlScopeKey(row)
		if _, seen := seenScopes[key]; seen {
			continue
		}
		seenScopes[key] = struct{}{}
		found = true
		candidate := RuntimeControl{
			State:      RuntimeControlState(row.State),
			ReasonCode: row.ReasonCode,
			ExpiresAt:  row.ExpiresAt,
		}
		if runtimeControlSeverity(candidate.State) > runtimeControlSeverity(effective.State) {
			effective = candidate
		}
	}
	if !found {
		return RuntimeControl{}, ErrLedgerFactNotFound
	}
	return effective, nil
}

func SubjectDigest(subject Subject) (string, error) {
	if !validSubject(subject) {
		return "", errors.New("provider readiness subject is invalid")
	}
	values := []string{
		subject.Provider,
		subject.AppFingerprint,
		string(subject.DeploymentEnvironment),
		string(subject.ProviderEnvironment),
		subject.InstanceFingerprint,
		subject.AccountKind,
		subject.OutputProfile,
		string(subject.Operation),
		subject.PolicyMode,
	}
	encoded, err := json.Marshal(values)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(encoded)
	return "sha256:" + hex.EncodeToString(sum[:]), nil
}

func approvalReviewFromModel(row models.ProviderApprovalReview) *ApprovalReview {
	return &ApprovalReview{
		ID:                  row.ID,
		Provider:            row.Provider,
		AppFingerprint:      row.AppFingerprint,
		ProviderEnvironment: ProviderEnvironment(row.ProviderEnvironment),
		InstanceFingerprint: row.InstanceFingerprint,
		Evidence: ApprovalEvidence{
			State:      ApprovalState(row.ApprovalState),
			Tier:       row.ApprovalTier,
			SourceURL:  row.SourceURL,
			ReviewedAt: row.ReviewedAt,
			ExpiresAt:  row.ExpiresAt,
		},
		OperatorRef: row.OperatorRef,
		CreatedAt:   row.CreatedAt,
	}
}

func certificationFromModels(row models.ProviderCertificationRun, checks []models.ProviderCertificationCheck) (*CertificationEvidence, error) {
	subject := certificationSubject(row)
	digest, err := SubjectDigest(subject)
	if err != nil || digest != row.SubjectDigest {
		return nil, errors.New("provider certification subject digest is invalid")
	}
	var requiredScopes, grantedScopes []string
	if err := json.Unmarshal([]byte(row.RequiredScopesJSON), &requiredScopes); err != nil {
		return nil, fmt.Errorf("decode provider certification required scopes: %w", err)
	}
	if err := json.Unmarshal([]byte(row.GrantedScopesJSON), &grantedScopes); err != nil {
		return nil, fmt.Errorf("decode provider certification granted scopes: %w", err)
	}
	results := make([]CheckResult, 0, len(checks))
	for _, check := range checks {
		results = append(results, CheckResult{
			Kind:                CheckKind(check.Kind),
			Outcome:             CheckOutcome(check.Outcome),
			ErrorClass:          check.ErrorClass,
			NotApplicableReason: check.NotApplicableReason,
			ExternalRefHash:     check.ExternalReferenceHash,
			CompletedAt:         check.CompletedAt,
		})
	}
	return &CertificationEvidence{
		ID:                   row.ID,
		Kind:                 EvidenceKind(row.EvidenceKind),
		Subject:              subject,
		AccountReferenceHash: row.AccountReferenceHash,
		TestedRevision:       row.TestedRevision,
		ContractDigest:       row.ContractDigest,
		TestedAt:             row.TestedAt,
		ExpiresAt:            row.ExpiresAt,
		ApprovalStateAtTest:  ApprovalState(row.ApprovalStateAtTest),
		ApprovalTierAtTest:   row.ApprovalTierAtTest,
		RequiredScopes:       requiredScopes,
		GrantedScopes:        grantedScopes,
		Checks:               results,
		OperatorRef:          row.OperatorRef,
	}, nil
}

func certificationSubject(row models.ProviderCertificationRun) Subject {
	return Subject{
		Provider:              row.Provider,
		AppFingerprint:        row.AppFingerprint,
		DeploymentEnvironment: DeploymentEnvironment(row.DeploymentEnvironment),
		ProviderEnvironment:   ProviderEnvironment(row.ProviderEnvironment),
		InstanceFingerprint:   row.InstanceFingerprint,
		AccountKind:           row.AccountKind,
		OutputProfile:         row.OutputProfile,
		Operation:             Operation(row.Operation),
		PolicyMode:            row.PolicyMode,
	}
}

func runtimeControlScopeKey(row models.ProviderRuntimeControlEvent) string {
	return strings.Join([]string{
		row.Provider,
		row.AppFingerprint,
		row.DeploymentEnvironment,
		row.ProviderEnvironment,
		row.InstanceFingerprint,
		row.AccountKind,
		row.OutputProfile,
		row.Operation,
		row.PolicyMode,
	}, "\x1f")
}

func runtimeControlSeverity(state RuntimeControlState) int {
	switch state {
	case RuntimeControlStateDisabled:
		return 3
	case RuntimeControlStateDegraded:
		return 2
	case RuntimeControlStateEnabled:
		return 1
	default:
		return 4
	}
}

func (r *Repository) publishingAuthorization(ctx context.Context, account models.SocialAccount) (AuthorizationEvidence, error) {
	reconnect := AuthorizationEvidence{State: AuthorizationStateReconnectRequired}
	if !account.IsActive || account.BackendAccountID == "" || account.ErrorMessage != "" || account.CapabilityCheckedAt.IsZero() {
		return reconnect, nil
	}
	var fingerprint string
	err := r.db.NewSelect().Table("publishing_connections").Column("server_key_fingerprint").
		Where("id = ? AND workspace_id = ? AND backend = ?", account.PublishingConnectionID, account.WorkspaceID, account.PublishingBackend).
		Where("(octet_length(credential_encrypted)>0 OR server_key_fingerprint <> '') AND revoked_at IS NULL").Scan(ctx, &fingerprint)
	if errors.Is(err, sql.ErrNoRows) {
		return reconnect, nil
	}
	if err != nil {
		return AuthorizationEvidence{}, fmt.Errorf("load publishing connection: %w", err)
	}
	return AuthorizationEvidence{State: AuthorizationStateValid, ValidatedAt: account.CapabilityCheckedAt, serverKeyFingerprint: fingerprint}, nil
}
