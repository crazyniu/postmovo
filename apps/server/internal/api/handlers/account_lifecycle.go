package handlers

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/openpost/backend/internal/api/middleware"
	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/accountdeletion"
	"github.com/openpost/backend/internal/services/auth"
	"github.com/openpost/backend/internal/services/identity"
	"github.com/uptrace/bun"
)

const (
	reauthActionAccountExport = "account.export"
	reauthActionAccountDelete = "account.delete"
)

type AccountLifecycleHandler struct {
	db        *bun.DB
	auth      *auth.Service
	authn     middleware.Authenticator
	deletions *accountdeletion.Service
	identity  *identity.Service
}

func (h *AccountLifecycleHandler) SetIdentityService(service *identity.Service) {
	h.identity = service
}

func NewAccountLifecycleHandler(db *bun.DB, authService *auth.Service, authenticator middleware.Authenticator, deletions *accountdeletion.Service) *AccountLifecycleHandler {
	return &AccountLifecycleHandler{db: db, auth: authService, authn: authenticator, deletions: deletions}
}

type AccountReauthenticationInput struct {
	Body struct {
		CurrentPassword string `json:"current_password" doc:"Current account password"`
		ReauthGrant     string `json:"reauth_grant,omitempty" doc:"One-time action-bound reauthentication grant"`
	}
}

type AccountExportUser struct {
	ID              string    `json:"id"`
	Email           string    `json:"email"`
	DisplayName     string    `json:"display_name"`
	AvatarURL       string    `json:"avatar_url"`
	IsAdmin         bool      `json:"is_admin"`
	TermsVersion    string    `json:"terms_version,omitempty"`
	PrivacyVersion  string    `json:"privacy_version,omitempty"`
	LegalAcceptedAt time.Time `json:"legal_accepted_at,omitempty"`
	CreatedAt       time.Time `json:"created_at"`
}

type AccountExportOrganization struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Role      string    `json:"role"`
	CreatedAt time.Time `json:"created_at"`
}

type AccountExportWorkspace struct {
	ID             string    `json:"id"`
	OrganizationID string    `json:"organization_id,omitempty"`
	Name           string    `json:"name"`
	Role           string    `json:"role"`
	Timezone       string    `json:"timezone"`
	CreatedAt      time.Time `json:"created_at"`
}

type AccountExportSocialAccount struct {
	ID              string    `json:"id"`
	WorkspaceID     string    `json:"workspace_id"`
	Platform        string    `json:"platform"`
	AccountID       string    `json:"account_id"`
	AccountUsername string    `json:"account_username"`
	DisplayName     string    `json:"display_name,omitempty"`
	InstanceURL     string    `json:"instance_url,omitempty"`
	IsActive        bool      `json:"is_active"`
	GrantedScopes   string    `json:"granted_scopes,omitempty"`
	CreatedAt       time.Time `json:"created_at"`
}

type AccountExportPublication struct {
	ID             string    `json:"id"`
	WorkspaceID    string    `json:"workspace_id"`
	Title          string    `json:"title"`
	ContentProfile string    `json:"content_profile"`
	SourceText     string    `json:"source_text"`
	SourceURL      string    `json:"source_url,omitempty"`
	Status         string    `json:"status"`
	ScheduledAt    time.Time `json:"scheduled_at,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type AccountExportPost struct {
	ID            string    `json:"id"`
	WorkspaceID   string    `json:"workspace_id"`
	PublicationID string    `json:"publication_id,omitempty"`
	Content       string    `json:"content"`
	Status        string    `json:"status"`
	ScheduledAt   time.Time `json:"scheduled_at,omitempty"`
	PublishedAt   time.Time `json:"published_at,omitempty"`
	CreatedAt     time.Time `json:"created_at"`
}

type AccountExportMedia struct {
	ID               string    `json:"id"`
	WorkspaceID      string    `json:"workspace_id"`
	MimeType         string    `json:"mime_type"`
	Size             int64     `json:"size"`
	OriginalFilename string    `json:"original_filename"`
	Width            int       `json:"width"`
	Height           int       `json:"height"`
	DurationMS       int64     `json:"duration_ms"`
	AltText          string    `json:"alt_text"`
	CreatedAt        time.Time `json:"created_at"`
}

type AccountExportToken struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	TokenPrefix string    `json:"token_prefix"`
	Scope       string    `json:"scope"`
	WorkspaceID string    `json:"workspace_id,omitempty"`
	LastUsedAt  time.Time `json:"last_used_at,omitempty"`
	RevokedAt   time.Time `json:"revoked_at,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
}

// AccountExportPublicationAuthorization exposes consent/audit facts without
// exporting raw payloads, fingerprints, or session/token identifiers.
type AccountExportPublicationAuthorization struct {
	ID                    string    `json:"id"`
	BatchID               string    `json:"batch_id"`
	PublicationID         string    `json:"publication_id"`
	RenditionID           string    `json:"rendition_id"`
	Action                string    `json:"action"`
	ActorOrigin           string    `json:"actor_origin"`
	ActorClientID         string    `json:"actor_client_id,omitempty"`
	ActorClientName       string    `json:"actor_client_name,omitempty"`
	SessionIdentityStored bool      `json:"session_identity_stored"`
	TokenIdentityStored   bool      `json:"token_identity_stored"`
	PublicationRevision   int       `json:"publication_revision"`
	SocialAccountID       string    `json:"social_account_id"`
	TargetKey             string    `json:"target_key"`
	ScheduledAt           time.Time `json:"scheduled_at"`
	PolicyMode            string    `json:"policy_mode"`
	ConfirmedAt           time.Time `json:"confirmed_at"`
	FingerprintsRecorded  bool      `json:"fingerprints_recorded"`
}

type AccountExport struct {
	FormatVersion                  string                                  `json:"format_version"`
	GeneratedAt                    time.Time                               `json:"generated_at"`
	User                           AccountExportUser                       `json:"user"`
	Organizations                  []AccountExportOrganization             `json:"organizations"`
	Workspaces                     []AccountExportWorkspace                `json:"workspaces"`
	SocialAccounts                 []AccountExportSocialAccount            `json:"social_accounts"`
	Publications                   []AccountExportPublication              `json:"publications"`
	Posts                          []AccountExportPost                     `json:"posts"`
	Media                          []AccountExportMedia                    `json:"media"`
	APITokens                      []AccountExportToken                    `json:"api_tokens"`
	PublicationAuthorizations      []AccountExportPublicationAuthorization `json:"publication_authorizations"`
	SharedWorkspaceContentExcluded bool                                    `json:"shared_workspace_content_excluded"`
}

type AccountExportOutput struct {
	ContentDisposition string        `header:"Content-Disposition"`
	Body               AccountExport `json:"body"`
}

// AccountDeletionImpact is the API's name for it.
type AccountDeletionImpact accountdeletion.Impact

type AccountDeletionImpactOutput struct {
	Body AccountDeletionImpact
}

type DeleteAccountInput struct {
	Body struct {
		CurrentPassword string `json:"current_password" doc:"Current account password"`
		ReauthGrant     string `json:"reauth_grant,omitempty" doc:"One-time action-bound reauthentication grant"`
		ConfirmEmail    string `json:"confirm_email" format:"email" doc:"Exact account email confirmation"`
	}
}

type DeleteAccountOutput struct {
	SetCookie string `header:"Set-Cookie"`
	Body      struct {
		Deleted bool `json:"deleted"`
	}
}

func (h *AccountLifecycleHandler) RegisterRoutes(api huma.API) {
	authMiddleware := middleware.AuthMiddleware(api, h.authn)
	huma.Register(api, huma.Operation{
		OperationID: "export-account-data",
		Method:      http.MethodPost,
		Path:        "/auth/account/export",
		Summary:     "Export the current user's account data",
		Tags:        []string{tagAuth},
		Middlewares: huma.Middlewares{middleware.RequestMetadataMiddleware(), authMiddleware},
		Errors:      []int{401},
	}, h.exportAccount)

	huma.Register(api, huma.Operation{
		OperationID: "get-account-deletion-impact",
		Method:      http.MethodGet,
		Path:        "/auth/account/deletion-impact",
		Summary:     "Preview the impact and blockers for account deletion",
		Tags:        []string{tagAuth},
		Middlewares: huma.Middlewares{authMiddleware},
		Errors:      []int{401},
	}, h.deletionImpact)

	huma.Register(api, huma.Operation{
		OperationID: "delete-account",
		Method:      http.MethodDelete,
		Path:        "/auth/account",
		Summary:     "Permanently delete the current account",
		Tags:        []string{tagAuth},
		Middlewares: huma.Middlewares{middleware.RequestMetadataMiddleware(), authMiddleware},
		Errors:      []int{400, 401, 409},
	}, h.deleteAccount)
}

func (h *AccountLifecycleHandler) exportAccount(ctx context.Context, input *AccountReauthenticationInput) (*AccountExportOutput, error) {
	user, err := h.reauthenticate(ctx, input.Body.CurrentPassword, input.Body.ReauthGrant, reauthActionAccountExport)
	if err != nil {
		return nil, err
	}
	exported, err := h.buildExport(ctx, user)
	if err != nil {
		return nil, huma.Error500InternalServerError("failed to export account data")
	}
	out := &AccountExportOutput{Body: exported}
	out.ContentDisposition = fmt.Sprintf("attachment; filename=%q", "postmovo-account-export-"+time.Now().UTC().Format("2006-01-02")+".json")
	return out, nil
}

func (h *AccountLifecycleHandler) deletionImpact(ctx context.Context, _ *struct{}) (*AccountDeletionImpactOutput, error) {
	userID := middleware.GetUserID(ctx)
	impact, err := h.deletions.Impact(ctx, userID)
	if err != nil {
		return nil, huma.Error500InternalServerError("failed to inspect account deletion impact")
	}
	return &AccountDeletionImpactOutput{Body: AccountDeletionImpact(impact)}, nil
}

func (h *AccountLifecycleHandler) deleteAccount(ctx context.Context, input *DeleteAccountInput) (*DeleteAccountOutput, error) {
	user, err := h.reauthenticate(ctx, input.Body.CurrentPassword, input.Body.ReauthGrant, reauthActionAccountDelete)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(strings.ToLower(input.Body.ConfirmEmail)) != strings.ToLower(user.Email) {
		return nil, huma.Error400BadRequest("email confirmation does not match this account")
	}
	var blocked *accountdeletion.BlockedError
	if err := h.deletions.Delete(ctx, user); errors.As(err, &blocked) {
		return nil, huma.Error409Conflict(blocked.Blockers[0].Message)
	} else if err != nil {
		log.Printf("delete account %s: %v", user.ID, err)
		return nil, huma.Error500InternalServerError("failed to delete the account")
	}

	out := &DeleteAccountOutput{}
	out.SetCookie = expiredSessionCookie(middleware.IsSecureRequest(ctx)).String()
	out.Body.Deleted = true
	return out, nil
}

func (h *AccountLifecycleHandler) reauthenticate(
	ctx context.Context,
	password,
	grant,
	action string,
) (*models.User, error) {
	var user models.User
	if err := h.db.NewSelect().Model(&user).Where("id = ?", middleware.GetUserID(ctx)).Scan(ctx); err != nil {
		return nil, huma.Error401Unauthorized("account not found")
	}
	if h.identity != nil && strings.TrimSpace(grant) != "" {
		if err := h.identity.ConsumeReauthGrant(
			ctx,
			grant,
			user.ID,
			middleware.GetSessionID(ctx),
			action,
		); err == nil {
			return &user, nil
		}
		return nil, huma.Error401Unauthorized("recent reauthentication is required")
	}
	passwordAllowed := true
	if h.identity != nil {
		allowed, err := h.identity.PasswordCredentialAllowed(ctx, user.ID)
		if err != nil {
			return nil, huma.Error500InternalServerError("failed to evaluate reauthentication policy")
		}
		passwordAllowed = allowed
	}
	if !passwordAllowed || h.auth == nil || !h.auth.CheckPassword(password, user.PasswordHash) {
		return nil, huma.Error401Unauthorized("recent reauthentication is required")
	}
	return &user, nil
}

func (h *AccountLifecycleHandler) buildExport(ctx context.Context, user *models.User) (AccountExport, error) {
	exported := AccountExport{
		FormatVersion: "2",
		GeneratedAt:   time.Now().UTC(),
		User: AccountExportUser{
			ID: user.ID, Email: user.Email, DisplayName: user.DisplayName, AvatarURL: user.AvatarURL,
			IsAdmin: user.IsAdmin, TermsVersion: user.TermsVersion, PrivacyVersion: user.PrivacyVersion,
			LegalAcceptedAt: user.LegalAcceptedAt, CreatedAt: user.CreatedAt,
		},
		Organizations:             []AccountExportOrganization{},
		Workspaces:                []AccountExportWorkspace{},
		SocialAccounts:            []AccountExportSocialAccount{},
		Publications:              []AccountExportPublication{},
		Posts:                     []AccountExportPost{},
		Media:                     []AccountExportMedia{},
		APITokens:                 []AccountExportToken{},
		PublicationAuthorizations: []AccountExportPublicationAuthorization{},
	}
	if err := h.loadExportMemberships(ctx, user.ID, &exported); err != nil {
		return AccountExport{}, err
	}
	if err := h.loadExportPersonalWorkspaceData(ctx, user.ID, &exported); err != nil {
		return AccountExport{}, err
	}
	if err := h.loadExportUserContent(ctx, user.ID, &exported); err != nil {
		return AccountExport{}, err
	}
	return exported, nil
}

func (h *AccountLifecycleHandler) loadExportMemberships(ctx context.Context, userID string, exported *AccountExport) error {
	if err := h.db.NewSelect().TableExpr("organizations AS o").
		ColumnExpr("o.id, o.name, om.role, o.created_at").
		Join("JOIN organization_members AS om ON om.organization_id = o.id").
		Where("om.user_id = ?", userID).OrderExpr("o.created_at ASC").Scan(ctx, &exported.Organizations); !isNoRowsOrNil(err) {
		return err
	}
	if err := h.db.NewSelect().TableExpr("workspaces AS w").
		ColumnExpr("w.id, w.organization_id, w.name, wm.role, w.timezone, w.created_at").
		Join("JOIN workspace_members AS wm ON wm.workspace_id = w.id").
		Where("wm.user_id = ?", userID).OrderExpr("w.created_at ASC").Scan(ctx, &exported.Workspaces); !isNoRowsOrNil(err) {
		return err
	}
	return nil
}

func (h *AccountLifecycleHandler) loadExportPersonalWorkspaceData(ctx context.Context, userID string, exported *AccountExport) error {
	workspaceIDs := make([]string, 0, len(exported.Workspaces))
	for _, workspace := range exported.Workspaces {
		workspaceIDs = append(workspaceIDs, workspace.ID)
	}
	personalWorkspaceIDs, err := h.deletions.PersonalWorkspaceIDs(ctx, userID)
	if err != nil {
		return err
	}
	exported.SharedWorkspaceContentExcluded = len(personalWorkspaceIDs) < len(workspaceIDs)
	if len(personalWorkspaceIDs) == 0 {
		return nil
	}
	if err := h.db.NewSelect().Model((*models.SocialAccount)(nil)).
		Column("id", "workspace_id", "platform", "account_id", "account_username", "display_name", "instance_url", "is_active", "granted_scopes", "created_at").
		Where("workspace_id IN (?)", bun.List(personalWorkspaceIDs)).Order("created_at ASC").Scan(ctx, &exported.SocialAccounts); !isNoRowsOrNil(err) {
		return err
	}
	if err := h.db.NewSelect().Model((*models.MediaAttachment)(nil)).
		Column("id", "workspace_id", "mime_type", "size", "original_filename", "width", "height", "duration_ms", "alt_text", "created_at").
		Where("workspace_id IN (?)", bun.List(personalWorkspaceIDs)).Order("created_at ASC").Scan(ctx, &exported.Media); !isNoRowsOrNil(err) {
		return err
	}
	return nil
}

func (h *AccountLifecycleHandler) loadExportUserContent(ctx context.Context, userID string, exported *AccountExport) error {
	if err := h.db.NewSelect().Model((*models.Publication)(nil)).
		Column("id", "workspace_id", "title", "content_profile", "source_text", "source_url", "status", "scheduled_at", "created_at", "updated_at").
		Where("created_by = ?", userID).Order("created_at ASC").Scan(ctx, &exported.Publications); !isNoRowsOrNil(err) {
		return err
	}
	if err := h.db.NewSelect().Model((*models.APIToken)(nil)).
		Column("id", "name", "token_prefix", "scope", "workspace_id", "last_used_at", "revoked_at", "created_at").
		Where("user_id = ?", userID).Order("created_at ASC").Scan(ctx, &exported.APITokens); !isNoRowsOrNil(err) {
		return err
	}
	var authorizations []models.PublicationAuthorization
	if err := h.db.NewSelect().Model(&authorizations).
		Where("actor_user_id = ?", userID).
		Order("confirmed_at ASC", "id ASC").Scan(ctx); !isNoRowsOrNil(err) {
		return err
	}
	for _, authorization := range authorizations {
		exported.PublicationAuthorizations = append(exported.PublicationAuthorizations, AccountExportPublicationAuthorization{
			ID: authorization.ID, BatchID: authorization.BatchID,
			PublicationID: authorization.PublicationID, RenditionID: authorization.RenditionID,
			Action: authorization.Action, ActorOrigin: authorization.ActorOrigin,
			ActorClientID: authorization.ActorClientID, ActorClientName: authorization.ActorClientName,
			SessionIdentityStored: authorization.ActorSessionID != "",
			TokenIdentityStored:   authorization.ActorTokenID != "",
			PublicationRevision:   authorization.PublicationRevision,
			SocialAccountID:       authorization.SocialAccountID, TargetKey: authorization.TargetKey,
			ScheduledAt: authorization.ScheduledAt, PolicyMode: authorization.PolicyMode,
			ConfirmedAt:          authorization.ConfirmedAt,
			FingerprintsRecorded: authorization.ContentHash != "" && authorization.MediaHash != "" && authorization.SettingsHash != "",
		})
	}
	return nil
}

func isNoRowsOrNil(err error) bool {
	return err == nil || errors.Is(err, sql.ErrNoRows)
}
