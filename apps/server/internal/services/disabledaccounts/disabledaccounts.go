// Package disabledaccounts answers whether an operator turned an account off
// (PostMovo). Sessions, API keys and sign-in check the account itself; this
// package covers what its organizations still do in the background.
package disabledaccounts

import (
	"context"

	"github.com/uptrace/bun"

	"github.com/openpost/backend/internal/deliveryfailure"
	"github.com/openpost/backend/internal/models"
)

// SignInMessage is what a disabled person reads when they sign in.
const SignInMessage = "This account is disabled. Contact support to use it again."

// ErrorCode marks a destination that failed because its account was disabled.
const ErrorCode = "account_disabled"

// Error stops a delivery from a workspace whose owner is disabled. The post
// fails and can be sent again once the account is on.
type Error struct{}

func (Error) Error() string { return "This account is disabled, so nothing was posted." }

// DeliveryFailure implements deliveryfailure.ClassifiedError.
func (e Error) DeliveryFailure() deliveryfailure.Failure {
	return deliveryfailure.Failure{
		Kind:    deliveryfailure.KindValidation,
		Code:    ErrorCode,
		Action:  deliveryfailure.ActionRetry,
		Message: e.Error(),
	}
}

// Workspace reports whether every owner of the workspace's organization is
// disabled. A disabled member does not stop a team that someone else owns.
func Workspace(ctx context.Context, db bun.IDB, workspaceID string) (bool, error) {
	var owners struct {
		All      int `bun:"all_owners"`
		Disabled int `bun:"disabled_owners"`
	}
	err := db.NewSelect().
		Model((*models.OrganizationMember)(nil)).
		ColumnExpr("count(*) AS all_owners").
		ColumnExpr("count(u.disabled_at) AS disabled_owners").
		Join("JOIN users AS u ON u.id = organization_member.user_id").
		Join("JOIN workspaces AS w ON w.organization_id = organization_member.organization_id").
		Where("w.id = ? AND organization_member.role = ?", workspaceID, models.OrganizationRoleOwner).
		Scan(ctx, &owners)
	if err != nil {
		return false, err
	}
	return owners.All > 0 && owners.All == owners.Disabled, nil
}
