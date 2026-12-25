package api

import (
	"context"
	"errors"
	"net/http"
	"net/url"
)

// SocialAccount mirrors the served AccountResponse shape. The human
// table renderers select the columns they need; --json re-emits the full
// projection.
type SocialAccount struct {
	ID                     string `json:"id"`
	Slug                   string `json:"slug"`
	Platform               string `json:"platform"`
	AccountID              string `json:"account_id"`
	AccountKind            string `json:"account_kind,omitempty"`
	Alias                  string `json:"alias,omitempty"`
	AccountUsername        string `json:"account_username"`
	AccountAvatarURL       string `json:"account_avatar_url"`
	DisplayName            string `json:"display_name,omitempty"`
	ConnectedAt            string `json:"connected_at,omitempty"`
	InstanceURL            string `json:"instance_url"`
	IsActive               bool   `json:"is_active"`
	NeedsReconnect         bool   `json:"needs_reconnect,omitempty"`
	ThreadRepliesSupported bool   `json:"thread_replies_supported"`
	LimitProfile           string `json:"limit_profile,omitempty"`
	CapabilityCheckedAt    string `json:"capability_checked_at,omitempty"`
	FediverseSoftware      string `json:"fediverse_software,omitempty"`
	GrantDestinationCount  int    `json:"grant_destination_count"`
	SharedGrant            bool   `json:"shared_grant"`
}

type UpdateAccountInput struct {
	Alias *string `json:"alias,omitempty"`
	Slug  string  `json:"slug"`
}

func (c *Client) ListAccounts(ctx context.Context, workspaceID string) ([]SocialAccount, error) {
	return getList[SocialAccount](ctx, c, "/api/v1/accounts", url.Values{"workspace_id": {workspaceID}})
}

func (c *Client) UpdateAccount(ctx context.Context, accountID string, in UpdateAccountInput) (*SocialAccount, error) {
	return doJSON[SocialAccount](ctx, c, http.MethodPatch, "/api/v1/accounts/"+url.PathEscape(accountID), in)
}

// DisconnectAccount removes a connected account. The server refuses with 409
// when no other account uses the same sign-in; then the sign-in goes too.
func (c *Client) DisconnectAccount(ctx context.Context, accountID string) error {
	path := "/api/v1/accounts/" + url.PathEscape(accountID)
	err := c.DeleteJSON(ctx, path, nil)
	var answer *Error
	if errors.As(err, &answer) && answer.StatusCode == http.StatusConflict {
		return c.DeleteJSON(ctx, path+"/grant", nil)
	}
	return err
}
