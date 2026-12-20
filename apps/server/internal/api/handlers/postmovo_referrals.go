package handlers

import (
	"context"
	"crypto/rand"
	"database/sql"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/uptrace/bun"

	"github.com/openpost/backend/internal/api/middleware"
	"github.com/openpost/backend/internal/models"
)

// PostMovo, as Buffer's Refer a Friend without a reward: a person shares a
// link with their code, and an account that signs up through it is counted
// for them. The web app keeps the code from the link through sign-up and
// claims it once the new person is signed in, so registration is unchanged.

const tagReferrals = "Referrals"

// referralClaimWindow is how long after signing up an account can still be
// counted as referred. It keeps old accounts from being claimed afterwards.
const referralClaimWindow = 7 * 24 * time.Hour

const referralCodeLength = 8

// Lowercase letters and digits without the look-alikes 0, o, 1 and l.
const referralAlphabet = "abcdefghijkmnpqrstuvwxyz23456789"

// ReferralsHandler serves a person's referral code and records referrals.
type ReferralsHandler struct {
	db   *bun.DB
	auth middleware.Authenticator
}

func NewReferralsHandler(db *bun.DB, auth middleware.Authenticator) *ReferralsHandler {
	return &ReferralsHandler{db: db, auth: auth}
}

type ReferralOutput struct {
	Body struct {
		Code   string `json:"code" doc:"The code in this person's referral link"`
		Joined int64  `json:"joined" doc:"Accounts that signed up through the link"`
	}
}

type ClaimReferralInput struct {
	Body struct {
		Code string `json:"code" minLength:"4" maxLength:"32" doc:"The code from the referral link the person signed up through"`
	}
}

func (h *ReferralsHandler) RegisterRoutes(api huma.API) {
	op := func(id, method, path, summary string) huma.Operation {
		return huma.Operation{
			OperationID: id, Method: method, Path: "/referrals" + path, Summary: summary,
			Tags:        []string{tagReferrals},
			Middlewares: huma.Middlewares{middleware.AuthMiddleware(api, h.auth)},
			Errors:      []int{400, 404, 409},
		}
	}

	huma.Register(api, op("get-referral", http.MethodGet, "", "Read your referral code and how many accounts joined through it"), h.getReferral)
	claim := op("claim-referral", http.MethodPost, "/claim", "Record that your new account signed up through a referral link")
	claim.DefaultStatus = http.StatusNoContent
	huma.Register(api, claim, h.claimReferral)
}

func (h *ReferralsHandler) getReferral(ctx context.Context, _ *struct{}) (*ReferralOutput, error) {
	userID := middleware.GetUserID(ctx)
	code, err := h.codeOf(ctx, userID)
	if err != nil {
		return nil, huma.Error500InternalServerError("failed to load the referral code")
	}
	joined, err := h.db.NewSelect().Model((*models.Referral)(nil)).Where("referrer_user_id = ?", userID).Count(ctx)
	if err != nil {
		return nil, huma.Error500InternalServerError("failed to count the referrals")
	}
	out := &ReferralOutput{}
	out.Body.Code = code
	out.Body.Joined = joined
	return out, nil
}

// codeOf returns the person's code, making one the first time.
func (h *ReferralsHandler) codeOf(ctx context.Context, userID string) (string, error) {
	for range 5 {
		code, err := newReferralCode()
		if err != nil {
			return "", err
		}
		// A taken code inserts nothing; the read below then finds no row and
		// the loop tries another code.
		if _, err := h.db.NewInsert().Model(&models.ReferralCode{UserID: userID, Code: code}).
			On("CONFLICT DO NOTHING").Exec(ctx); err != nil {
			return "", err
		}
		var stored models.ReferralCode
		err = h.db.NewSelect().Model(&stored).Where("user_id = ?", userID).Scan(ctx)
		if err == nil {
			return stored.Code, nil
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return "", err
		}
	}
	return "", errors.New("no free referral code")
}

func newReferralCode() (string, error) {
	raw := make([]byte, referralCodeLength)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	var code strings.Builder
	for _, b := range raw {
		code.WriteByte(referralAlphabet[int(b)%len(referralAlphabet)])
	}
	return code.String(), nil
}

func (h *ReferralsHandler) claimReferral(ctx context.Context, input *ClaimReferralInput) (*struct{}, error) {
	userID := middleware.GetUserID(ctx)
	var owner models.ReferralCode
	err := h.db.NewSelect().Model(&owner).
		Where("code = ?", strings.ToLower(strings.TrimSpace(input.Body.Code))).Scan(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, huma.Error404NotFound("This referral link is not valid.")
	}
	if err != nil {
		return nil, huma.Error500InternalServerError("failed to read the referral code")
	}
	if owner.UserID == userID {
		return nil, huma.Error409Conflict("You cannot refer yourself.")
	}
	var user models.User
	if err := h.db.NewSelect().Model(&user).Column("id", "created_at").Where("id = ?", userID).Scan(ctx); err != nil {
		return nil, huma.Error500InternalServerError("failed to read the account")
	}
	if time.Since(user.CreatedAt) > referralClaimWindow {
		return nil, huma.Error409Conflict("Only a new account can be referred.")
	}
	// The first link a person signed up through stays; a repeat changes nothing.
	if _, err := h.db.NewInsert().
		Model(&models.Referral{ReferredUserID: userID, ReferrerUserID: owner.UserID}).
		On("CONFLICT (referred_user_id) DO NOTHING").Exec(ctx); err != nil {
		return nil, huma.Error500InternalServerError("failed to record the referral")
	}
	return nil, nil
}
