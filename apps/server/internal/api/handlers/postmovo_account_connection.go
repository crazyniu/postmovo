package handlers

// PostMovo fork: what the Connections page shows about one account: when it
// was connected, how long its sign-in lasts, and what it may do.

import (
	"context"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/openpost/backend/internal/api/middleware"
	"github.com/openpost/backend/internal/models"
)

type AccountConnectionInput struct {
	AccountID string `path:"account_id"`
}

type AccountConnectionDetails struct {
	AccountID      string     `json:"account_id"`
	ConnectedAt    time.Time  `json:"connected_at" doc:"When the account was first connected"`
	RenewedAt      *time.Time `json:"renewed_at,omitempty" doc:"When someone last signed in to the network for this account"`
	NeedsReconnect bool       `json:"needs_reconnect" doc:"Whether the sign-in stopped working"`
	CheckedAt      *time.Time `json:"checked_at,omitempty" doc:"When the sign-in was last checked"`
	ExpiresAt      *time.Time `json:"expires_at,omitempty" doc:"When the current sign-in ends. Missing when it does not end or renews itself"`
	RenewsItself   bool       `json:"renews_itself" doc:"Whether PostMovo renews the sign-in without anyone signing in again"`
	Permissions    []string   `json:"permissions" doc:"What the network allows PostMovo to do with the account"`
}

type AccountConnectionOutput struct{ Body AccountConnectionDetails }

// GetAccountConnection registers reading how an account is connected.
func (h *OAuthHandler) GetAccountConnection(api huma.API) {
	huma.Register(api, huma.Operation{
		OperationID: "get-account-connection", Method: http.MethodGet, Path: "/accounts/{account_id}/connection",
		Summary: "Show how an account is connected",
		Tags:    []string{tagAccounts}, Errors: []int{403, 404},
		Middlewares: huma.Middlewares{middleware.AuthMiddleware(api, h.auth)},
	}, func(ctx context.Context, input *AccountConnectionInput) (*AccountConnectionOutput, error) {
		account, err := h.getAccessibleAccount(ctx, input.AccountID, middleware.GetUserID(ctx))
		if err != nil {
			return nil, err
		}
		var grant models.OAuthGrant
		if account.OAuthGrantID != "" {
			if err := h.db.NewSelect().Model(&grant).
				Where("id = ? AND workspace_id = ?", account.OAuthGrantID, account.WorkspaceID).Scan(ctx); !isNoRowsOrNil(err) {
				return nil, huma.Error500InternalServerError("failed to load the connection")
			}
		}
		return &AccountConnectionOutput{Body: accountConnectionDetails(account, grant)}, nil
	})
}

func accountConnectionDetails(account models.SocialAccount, grant models.OAuthGrant) AccountConnectionDetails {
	details := AccountConnectionDetails{
		AccountID: account.ID, ConnectedAt: account.CreatedAt, RenewedAt: knownTime(grant.ConsentedAt),
		NeedsReconnect: needsReconnect(account), CheckedAt: knownTime(account.PreflightCheckedAt),
		RenewsItself: len(grant.RefreshTokenEnc) > 0,
		Permissions:  grantedPermissions(account.GrantedScopes, grant.GrantedScopes),
	}
	if !details.RenewsItself {
		details.ExpiresAt = knownTime(grant.AccessTokenExpiresAt)
	}
	return details
}

func knownTime(value time.Time) *time.Time {
	if value.IsZero() {
		return nil
	}
	return &value
}

// grantedPermissions splits what networks send with spaces or commas.
func grantedPermissions(values ...string) []string {
	permissions := []string{}
	for _, value := range values {
		permissions = append(permissions, strings.FieldsFunc(value, func(r rune) bool { return r == ',' || r == ' ' })...)
	}
	slices.Sort(permissions)
	return slices.Compact(permissions)
}
