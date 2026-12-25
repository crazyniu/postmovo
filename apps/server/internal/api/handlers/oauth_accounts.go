package handlers

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/openpost/backend/internal/api/middleware"
	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/accountavatar"
	"github.com/openpost/backend/internal/services/mediastore"
	"github.com/openpost/backend/internal/services/workspaceaccess"
	"github.com/openpost/backend/internal/textutil"
)

func (h *OAuthHandler) ListAccounts(api huma.API) {
	huma.Register(api, huma.Operation{
		OperationID: "list-accounts",
		Method:      http.MethodGet,
		Path:        "/accounts",
		Summary:     "List connected social accounts for a workspace",
		Tags:        []string{tagAccounts},
		Middlewares: huma.Middlewares{middleware.AuthMiddleware(api, h.auth)},
	}, func(ctx context.Context, input *ListAccountsInput) (*ListAccountsOutput, error) {
		userID := middleware.GetUserID(ctx)
		if err := requireWorkspaceLevel(ctx, h.db, input.WorkspaceID, userID, workspaceaccess.LevelRead); err != nil {
			return nil, err
		}
		accounts, err := h.listWorkspaceAccounts(ctx, input.WorkspaceID)
		if err != nil {
			return nil, err
		}
		if granted, grantErr := grantedExternalAccountIDs(ctx, h.db, input.WorkspaceID, socialAccountIDs(accounts)); grantErr != nil {
			return nil, grantErr
		} else if granted != nil {
			accounts = slices.DeleteFunc(accounts, func(account models.SocialAccount) bool {
				_, ok := granted[account.ID]
				return !ok
			})
		}
		grantCounts := countGrantDestinations(accounts)
		response := buildListResponses(accounts, grantCounts, h.disableLinkedInThreadReplies)
		return &ListAccountsOutput{Body: response}, nil
	})
}

func (h *OAuthHandler) listWorkspaceAccounts(ctx context.Context, workspaceID string) ([]models.SocialAccount, error) {
	var accounts []models.SocialAccount
	err := h.db.NewSelect().Model(&accounts).Where("workspace_id = ?", workspaceID).Where("is_active = ?", true).Order("created_at DESC").Scan(ctx)
	if err != nil {
		return nil, huma.Error500InternalServerError("failed to list accounts")
	}
	return accounts, nil
}

func countGrantDestinations(accounts []models.SocialAccount) map[string]int {
	counts := make(map[string]int, len(accounts))
	for _, acc := range accounts {
		if acc.OAuthGrantID != "" {
			counts[acc.OAuthGrantID]++
		}
	}
	return counts
}

func buildListResponses(accounts []models.SocialAccount, grantCounts map[string]int, disableLinkedInReplies bool) []AccountResponse {
	response := make([]AccountResponse, len(accounts))
	for i, acc := range accounts {
		resp := accountResponse(acc, disableLinkedInReplies)
		resp.GrantDestinationCount = max(grantCounts[acc.OAuthGrantID], 1)
		resp.SharedGrant = resp.GrantDestinationCount > 1
		response[i] = resp
	}
	return response
}

func (h *OAuthHandler) UpdateAccount(api huma.API) {
	huma.Register(api, huma.Operation{
		OperationID: "update-account",
		Method:      http.MethodPatch,
		Path:        "/accounts/{account_id}",
		Summary:     "Update a social account",
		Tags:        []string{tagAccounts},
		Middlewares: huma.Middlewares{middleware.AuthMiddleware(api, h.auth)},
		Errors:      []int{400, 403, 404, 409},
	}, func(ctx context.Context, input *UpdateAccountInput) (*UpdateAccountOutput, error) {
		slug := strings.TrimSpace(input.Body.Slug)
		if err := validateAccountSlug(slug); err != nil {
			return nil, err
		}
		account, err := h.getEditableAccount(ctx, input.AccountID, middleware.GetUserID(ctx))
		if err != nil {
			return nil, err
		}
		if err := h.ensureSlugAvailable(ctx, account.WorkspaceID, account.ID, slug); err != nil {
			return nil, err
		}
		if err := h.updateAccountIdentity(ctx, account.ID, slug, input.Body.Alias); err != nil {
			return nil, err
		}
		updated, err := h.fetchUpdatedAccount(ctx, account.ID)
		if err != nil {
			return nil, err
		}
		resp := accountResponse(updated, h.disableLinkedInThreadReplies)
		return &UpdateAccountOutput{Body: resp}, nil
	})
}

func (h *OAuthHandler) SetAccountAvatarStorage(storage mediastore.BlobStorage) {
	if storage == nil {
		h.accountAvatars = nil
		if h.accountSaver != nil {
			h.accountSaver.SetAvatarCache(nil)
		}
		return
	}
	h.accountAvatars = accountavatar.New(storage)
	if h.accountSaver != nil {
		h.accountSaver.SetAvatarCache(h.accountAvatars)
	}
}

func validateAccountSlug(slug string) error {
	if !accountSlugPattern.MatchString(slug) || strings.Contains(slug, "--") {
		return huma.Error400BadRequest("slug must be 1-63 lowercase letters, numbers, and single hyphens")
	}
	return nil
}

func (h *OAuthHandler) ensureSlugAvailable(ctx context.Context, workspaceID, accountID, slug string) error {
	var existing models.SocialAccount
	err := h.db.NewSelect().Model(&existing).Where("workspace_id = ?", workspaceID).Where("slug = ?", slug).Where("id != ?", accountID).Where("is_active = ?", true).Scan(ctx)
	if err == nil {
		return huma.Error409Conflict("slug is already used by another active account in this workspace")
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return huma.Error500InternalServerError("failed to check slug uniqueness")
	}
	return nil
}

func (h *OAuthHandler) updateAccountIdentity(ctx context.Context, accountID, slug string, alias *string) error {
	query := h.db.NewUpdate().Model((*models.SocialAccount)(nil)).Set("slug = ?", slug).Where("id = ?", accountID)
	if alias != nil {
		query.Set("alias = ?", strings.TrimSpace(*alias))
	}
	if _, err := query.Exec(ctx); err != nil {
		return huma.Error500InternalServerError("failed to update account")
	}
	return nil
}

func (h *OAuthHandler) fetchUpdatedAccount(ctx context.Context, accountID string) (models.SocialAccount, error) {
	var account models.SocialAccount
	if err := h.db.NewSelect().Model(&account).Where("id = ?", accountID).Scan(ctx); err != nil {
		return account, huma.Error500InternalServerError("failed to fetch account")
	}
	return account, nil
}

func (h *OAuthHandler) getAccessibleAccount(ctx context.Context, accountID, userID string) (models.SocialAccount, error) {
	var account models.SocialAccount
	err := h.db.NewSelect().
		Model(&account).
		Where("id = ?", accountID).
		Scan(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return account, huma.Error404NotFound("account not found")
		}
		return account, huma.Error500InternalServerError("failed to fetch account")
	}

	if err := requireWorkspaceLevel(ctx, h.db, account.WorkspaceID, userID, workspaceaccess.LevelRead); err != nil {
		return account, err
	}
	return account, nil
}

func (h *OAuthHandler) getEditableAccount(ctx context.Context, accountID, userID string) (models.SocialAccount, error) {
	account, err := h.getAccessibleAccount(ctx, accountID, userID)
	if err != nil {
		return account, err
	}
	if err := requireWorkspaceLevel(ctx, h.db, account.WorkspaceID, userID, workspaceaccess.LevelEdit); err != nil {
		return account, err
	}
	return account, nil
}

func accountResponse(acc models.SocialAccount, disableLinkedInThreadReplies bool) AccountResponse {
	threadRepliesSupported := !disableLinkedInThreadReplies || acc.Platform != "linkedin"
	var capabilityCheckedAt *time.Time
	if !acc.CapabilityCheckedAt.IsZero() {
		checkedAt := acc.CapabilityCheckedAt
		capabilityCheckedAt = &checkedAt
	}
	capabilityState := map[string]string{}
	_ = json.Unmarshal([]byte(acc.CapabilityState), &capabilityState)
	fediverseSoftware := capabilityState["fediverse_software"]
	if fediverseSoftware == "" {
		switch acc.Platform {
		case mastodonProvider, pixelfedProvider, "peertube", "lemmy", "piefed":
			fediverseSoftware = acc.Platform
		}
	}
	accountKind := textutil.FirstNonEmpty(
		capabilityState["linkedin_account_type"],
		capabilityState["instagram_account_type"],
		capabilityState["connection_type"],
	)

	return AccountResponse{
		ID:                     acc.ID,
		Slug:                   acc.Slug,
		Alias:                  acc.Alias,
		Platform:               acc.Platform,
		AccountID:              acc.AccountID,
		AccountUsername:        acc.AccountUsername,
		DisplayName:            acc.DisplayName,
		AccountAvatarURL:       acc.AccountAvatarURL,
		InstanceURL:            acc.InstanceURL,
		IsActive:               acc.IsActive,
		NeedsReconnect:         needsReconnect(acc),
		LimitProfile:           accountLimitProfile(acc),
		CapabilityCheckedAt:    capabilityCheckedAt,
		ThreadRepliesSupported: threadRepliesSupported,
		AccountKind:            accountKind,
		FediverseSoftware:      fediverseSoftware,
		GrantDestinationCount:  1,
		ConnectedAt:            knownTime(acc.CreatedAt),
	}
}
