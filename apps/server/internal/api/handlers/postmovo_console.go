package handlers

import (
	"context"

	"github.com/danielgtaylor/huma/v2"
	"github.com/labstack/echo/v4"
	"github.com/uptrace/bun"

	"github.com/openpost/backend/internal/api/middleware"
	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/mfa"
)

// PostMovo fork: the admin console is a separate site that hands its API calls
// to this server under the app's own host.

// consoleOriginHeader is how the console says which site a request came from.
// It only picks the host whose passkeys the request may use, so a client that
// sends it itself gains nothing.
const consoleOriginHeader = "X-PostMovo-Console-Origin"

type adminTwoStepKey struct{}

// AdminConsole prepares requests for an instance with an admin console: the
// instance admin API asks for two-step verification, and requests from the
// console use its passkeys.
func AdminConsole(origin string) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			request := c.Request()
			ctx := context.WithValue(request.Context(), adminTwoStepKey{}, true)
			if request.Header.Get(consoleOriginHeader) == origin {
				ctx = mfa.WithConsole(ctx)
			}
			c.SetRequest(request.WithContext(ctx))
			return next(c)
		}
	}
}

// requireAdminTwoStep refuses an instance admin without a second factor, and a
// session that signed in without using one.
func requireAdminTwoStep(ctx context.Context, db *bun.DB, userID string) error {
	if required, _ := ctx.Value(adminTwoStepKey{}).(bool); !required {
		return nil
	}
	protected, err := db.NewSelect().Model((*models.User)(nil)).
		Where("id = ?", userID).
		Where("totp_secret_encrypted IS NOT NULL OR EXISTS (?)",
			db.NewSelect().Model((*models.UserPasskey)(nil)).ColumnExpr("1").Where("user_id = ?", userID)).
		Exists(ctx)
	if err != nil {
		return huma.Error500InternalServerError("failed to load account security")
	}
	if !protected {
		return huma.Error403Forbidden("Turn on two-step verification to use the admin console.")
	}
	if !middleware.HasSecondStep(ctx) {
		return huma.Error403Forbidden("Sign in again with your second step or a passkey to use the admin console.")
	}
	return nil
}
