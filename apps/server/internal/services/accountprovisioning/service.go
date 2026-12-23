// Package accountprovisioning creates ready-to-use accounts on behalf of an
// instance operator, also while registration is closed.
package accountprovisioning

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/auth"
	"github.com/openpost/backend/internal/services/workspaceprovisioning"
	"github.com/openpost/backend/internal/usernames"
	"github.com/uptrace/bun"
)

var (
	ErrEmailRequired      = errors.New("email is required")
	ErrEmailExists        = errors.New("email already registered")
	ErrUsernameExists     = errors.New("username already registered")
	ErrInvalidTimezone    = errors.New("unknown timezone")
	errWorkspaceNameLimit = errors.New("workspace name is too long")
)

// InputError marks a validation failure the caller can correct.
type InputError struct{ Err error }

func (e InputError) Error() string { return e.Err.Error() }
func (e InputError) Unwrap() error { return e.Err }

// IsInputError reports whether err is a correctable validation failure.
func IsInputError(err error) bool {
	var target InputError
	return errors.As(err, &target)
}

const maxWorkspaceNameLength = 100

type Input struct {
	Email         string
	Password      string
	DisplayName   string
	WorkspaceName string
	Timezone      string
}

type Result struct {
	UserID         string `json:"user_id"`
	Email          string `json:"email"`
	OrganizationID string `json:"organization_id,omitempty"`
	WorkspaceID    string `json:"workspace_id,omitempty"`
}

// Provision creates a verified user and, when a workspace name is given, a
// personal organization with that workspace, in one transaction. Legal
// acceptance stays unset so the person accepts the Terms on first sign-in.
func Provision(ctx context.Context, db *bun.DB, hasher *auth.Service, input Input, now time.Time) (Result, error) {
	normalized, err := normalizeInput(input)
	if err != nil {
		return Result{}, err
	}
	email, timezone := normalized.Email, normalized.Timezone
	displayName, workspaceName := normalized.DisplayName, normalized.WorkspaceName
	passwordHash, err := hasher.HashPassword(input.Password)
	if err != nil {
		return Result{}, err
	}

	now = now.UTC()
	userID := uuid.NewString()
	user := &models.User{
		ID:              userID,
		Email:           email,
		Username:        usernames.Candidate(usernames.Suggest(displayName, email), userID, 1),
		DisplayName:     displayName,
		PasswordHash:    passwordHash,
		EmailVerifiedAt: now,
		CreatedAt:       now,
	}
	result := Result{UserID: userID, Email: email}

	err = db.RunInTx(ctx, &sql.TxOptions{}, func(txCtx context.Context, tx bun.Tx) error {
		if exists, err := tx.NewSelect().Model((*models.User)(nil)).Where("email = ?", email).Exists(txCtx); err != nil {
			return err
		} else if exists {
			return ErrEmailExists
		}
		if exists, err := tx.NewSelect().Model((*models.User)(nil)).Where("username = ?", user.Username).Exists(txCtx); err != nil {
			return err
		} else if exists {
			return ErrUsernameExists
		}
		if _, err := tx.NewInsert().Model(user).Exec(txCtx); err != nil {
			return err
		}
		if workspaceName == "" {
			return nil
		}
		organizationID := uuid.NewString()
		workspace := models.Workspace{
			ID: uuid.NewString(), OrganizationID: organizationID, Name: workspaceName,
			Timezone: timezone, WeekStart: 1, CreatedAt: now,
		}
		if err := workspaceprovisioning.Create(txCtx, tx, workspaceprovisioning.Boundary{
			Organization:       &models.Organization{ID: organizationID, Name: workspaceName, CreatedByID: userID, CreatedAt: now, UpdatedAt: now},
			OrganizationMember: &models.OrganizationMember{OrganizationID: organizationID, UserID: userID, Role: models.OrganizationRoleOwner, CreatedAt: now},
			Workspace:          &workspace,
			WorkspaceMember:    &models.WorkspaceMember{WorkspaceID: workspace.ID, UserID: userID, Role: models.WorkspaceRoleAdmin, Status: models.WorkspaceMemberStatusActive, CreatedAt: now, UpdatedAt: now},
		}); err != nil {
			return err
		}
		result.OrganizationID, result.WorkspaceID = organizationID, workspace.ID
		return nil
	})
	if err != nil {
		return Result{}, err
	}
	return result, nil
}

// normalizeInput trims and checks the input before anything is written. Its
// errors are InputErrors, which callers report as the person's mistake.
func normalizeInput(input Input) (Input, error) {
	email := strings.ToLower(strings.TrimSpace(input.Email))
	if email == "" {
		return Input{}, InputError{ErrEmailRequired}
	}
	if err := auth.ValidateNewPassword(input.Password); err != nil {
		return Input{}, InputError{err}
	}
	timezone := strings.TrimSpace(input.Timezone)
	if timezone == "" {
		timezone = "UTC"
	}
	if _, err := time.LoadLocation(timezone); err != nil {
		return Input{}, InputError{ErrInvalidTimezone}
	}
	displayName := strings.TrimSpace(input.DisplayName)
	workspaceName := strings.TrimSpace(input.WorkspaceName)
	if len([]rune(workspaceName)) > maxWorkspaceNameLength {
		return Input{}, InputError{errWorkspaceNameLimit}
	}
	return Input{Email: email, Password: input.Password, Timezone: timezone, DisplayName: displayName, WorkspaceName: workspaceName}, nil
}
