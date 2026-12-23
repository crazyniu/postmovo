package handlers

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/openpost/backend/internal/api/middleware"
	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/mfa"
)

// PostMovo fork: sign in with a passkey instead of a password. The passkey is
// something the person has and the device asks for their fingerprint, face or
// PIN, so no second step follows.

const (
	passkeySignInPurpose  = "passkey-sign-in"
	passkeySignInLifetime = 5 * time.Minute
)

// passkeySignInRequest travels through the browser encrypted: until the passkey
// answers there is no account to store a challenge for.
type passkeySignInRequest struct {
	Purpose   string    `json:"purpose"`
	Session   string    `json:"session"`
	ExpiresAt time.Time `json:"expires_at"`
}

type FinishPasskeySignInInput struct {
	Body struct {
		ChallengeID string          `json:"challenge_id" maxLength:"4096" doc:"Challenge returned with the passkey options"`
		Credential  json.RawMessage `json:"credential" doc:"The browser's answer to the passkey request"`
	}
}

func (h *AuthHandler) BeginPasskeySignIn(api huma.API) {
	huma.Register(api, huma.Operation{
		OperationID: "begin-passkey-sign-in",
		Method:      http.MethodPost,
		Path:        "/auth/passkey/options",
		Summary:     "Begin signing in with a passkey instead of a password",
		Tags:        []string{tagAuth},
		Middlewares: huma.Middlewares{middleware.RequestMetadataMiddleware()},
		Errors:      []int{429},
	}, func(ctx context.Context, _ *struct{}) (*PasskeyCeremonyOutput, error) {
		if !h.allowAuthAttempt(clientIP(ctx), "passkey-options:ip", 60, 15*time.Minute) {
			return nil, authRateLimited("sign-in", 15*time.Minute)
		}
		options, session, err := h.mfa.BeginPasskeySignIn(ctx)
		if err != nil {
			return nil, huma.Error500InternalServerError("failed to begin passkey sign-in")
		}
		sessionData, err := mfa.MarshalSessionData(session)
		if err != nil {
			return nil, huma.Error500InternalServerError("failed to protect passkey sign-in")
		}
		payload, err := json.Marshal(passkeySignInRequest{
			Purpose:   passkeySignInPurpose,
			Session:   sessionData,
			ExpiresAt: time.Now().UTC().Add(passkeySignInLifetime),
		})
		if err != nil {
			return nil, huma.Error500InternalServerError("failed to protect passkey sign-in")
		}
		sealed, err := h.encryptor.Encrypt(string(payload))
		if err != nil {
			return nil, huma.Error500InternalServerError("failed to protect passkey sign-in")
		}
		out := &PasskeyCeremonyOutput{}
		out.Body.ChallengeID = base64.RawURLEncoding.EncodeToString(sealed)
		out.Body.Options = options
		return out, nil
	})
}

func (h *AuthHandler) FinishPasskeySignIn(api huma.API) {
	huma.Register(api, huma.Operation{
		OperationID: "finish-passkey-sign-in",
		Method:      http.MethodPost,
		Path:        "/auth/passkey/verify",
		Summary:     "Sign in with a passkey instead of a password",
		Tags:        []string{tagAuth},
		Middlewares: huma.Middlewares{middleware.RequestMetadataMiddleware()},
		Errors:      []int{401, 429},
	}, h.finishPasskeySignIn)
}

func (h *AuthHandler) finishPasskeySignIn(ctx context.Context, input *FinishPasskeySignInInput) (*AuthOutput, error) {
	if !h.allowAuthAttempt(clientIP(ctx), "login:ip", 20, 15*time.Minute) {
		return nil, authRateLimited("sign-in", 15*time.Minute)
	}
	request, err := h.openPasskeySignIn(input.Body.ChallengeID)
	if err != nil {
		return nil, huma.Error401Unauthorized("This passkey request expired. Try again.")
	}
	session, err := mfa.UnmarshalSessionData(request.Session)
	if err != nil {
		return nil, huma.Error401Unauthorized("This passkey request expired. Try again.")
	}
	// Each request takes one answer, so a captured one cannot be sent again.
	if !h.allowAuthAttempt(session.Challenge, "passkey-sign-in:once", 1, 2*passkeySignInLifetime) {
		return nil, huma.Error401Unauthorized("This passkey request expired. Try again.")
	}

	var user *models.User
	credential, err := h.mfa.FinishPasskeySignIn(*session, input.Body.Credential, func(userID string) (*mfa.WebAuthnUser, error) {
		found, findErr := h.getUserByID(ctx, userID)
		if findErr != nil {
			return nil, findErr
		}
		passkeys, findErr := h.listPasskeys(ctx, found.ID)
		if findErr != nil {
			return nil, findErr
		}
		user = found
		return mfa.NewWebAuthnUser(found, passkeys)
	})
	if err != nil || user == nil {
		return nil, huma.Error401Unauthorized("That passkey didn't work. Try again or use your password.")
	}
	if h.identity != nil {
		// An organization that signs in through its own provider keeps doing so.
		allowed, policyErr := h.identity.PasswordCredentialAllowed(ctx, user.ID)
		if policyErr != nil {
			return nil, huma.Error500InternalServerError("failed to evaluate sign-in policy")
		}
		if !allowed {
			return nil, huma.Error401Unauthorized("That passkey didn't work. Try again or use your password.")
		}
	}
	if h.emailVerificationRequired && user.EmailVerifiedAt.IsZero() {
		return h.beginEmailVerification(ctx, user, false)
	}
	if err := h.markPasskeyUsed(ctx, user.ID, credential.ID); err != nil {
		return nil, huma.Error500InternalServerError("failed to update passkey state")
	}
	return h.issueSecondStepResponse(ctx, user)
}

func (h *AuthHandler) openPasskeySignIn(challengeID string) (passkeySignInRequest, error) {
	var request passkeySignInRequest
	sealed, err := base64.RawURLEncoding.DecodeString(challengeID)
	if err != nil {
		return request, err
	}
	payload, err := h.encryptor.Decrypt(sealed)
	if err != nil {
		return request, err
	}
	if err := json.Unmarshal([]byte(payload), &request); err != nil {
		return request, err
	}
	if request.Purpose != passkeySignInPurpose || time.Now().UTC().After(request.ExpiresAt) {
		return request, errors.New("passkey sign-in expired")
	}
	return request, nil
}
