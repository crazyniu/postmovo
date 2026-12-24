package handlers

import (
	"context"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"
	"github.com/uptrace/bun"

	"github.com/openpost/backend/internal/api/middleware"
	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/passwordmail"
	"github.com/openpost/backend/internal/services/ratelimit"
)

// PostMovo: the Feedback box in the app's top bar. What a person writes there
// goes to the support mailbox, with the address to answer to.

// FeedbackAuthor finds the address a signed-in person can be answered at.
type FeedbackAuthor func(ctx context.Context, userID string) (string, error)

// FeedbackAuthorFrom reads the address from the person's account.
func FeedbackAuthorFrom(db *bun.DB) FeedbackAuthor {
	return func(ctx context.Context, userID string) (string, error) {
		var address string
		err := db.NewSelect().Model((*models.User)(nil)).Column("email").Where("id = ?", userID).Scan(ctx, &address)
		return address, err
	}
}

// FeedbackHandler mails what people write in the Feedback box.
type FeedbackHandler struct {
	auth      middleware.Authenticator
	author    FeedbackAuthor
	sender    passwordmail.IdentitySender
	limiter   *ratelimit.Limiter
	recipient string
	appURL    string
}

// NewFeedbackHandler sends to recipient, or to PostMovo's own mailbox when the
// instance names none. Without a sender the endpoint answers 503.
func NewFeedbackHandler(auth middleware.Authenticator, author FeedbackAuthor, sender passwordmail.IdentitySender, limiter *ratelimit.Limiter, recipient, appURL string) *FeedbackHandler {
	recipient = strings.TrimSpace(recipient)
	if recipient == "" {
		recipient = supportAddress
	}
	return &FeedbackHandler{auth: auth, author: author, sender: sender, limiter: limiter, recipient: recipient, appURL: strings.TrimRight(strings.TrimSpace(appURL), "/")}
}

type SendFeedbackInput struct {
	Body struct {
		Message string `json:"message" minLength:"1" maxLength:"1800" doc:"What the person wants to tell us"`
	}
}

func (h *FeedbackHandler) RegisterRoutes(api huma.API) {
	huma.Register(api, huma.Operation{
		OperationID: "send-feedback", Method: http.MethodPost, Path: "/feedback",
		Summary: "Send feedback", Description: "Mails a message from the signed-in person to the support mailbox.",
		Tags:          []string{tagAccounts},
		DefaultStatus: http.StatusNoContent,
		Middlewares:   huma.Middlewares{middleware.AuthMiddleware(api, h.auth)},
		Errors:        []int{400, 401, 429, 503},
	}, h.send)
}

func (h *FeedbackHandler) send(ctx context.Context, input *SendFeedbackInput) (*struct{}, error) {
	message := strings.TrimSpace(input.Body.Message)
	if message == "" {
		return nil, huma.Error400BadRequest("write a message first")
	}
	if h.sender == nil {
		return nil, huma.Error503ServiceUnavailable("feedback cannot be sent from this instance")
	}
	userID := middleware.GetUserID(ctx)
	if !h.limiter.Allow("feedback:"+userID, 10, time.Hour) {
		return nil, huma.Error429TooManyRequests("too many messages, try again later")
	}
	address, err := h.author(ctx, userID)
	if err != nil {
		return nil, huma.Error500InternalServerError("failed to send feedback")
	}
	if err := h.sender.SendIdentityEmail(ctx, passwordmail.IdentityMessage{
		Language:       "en",
		Recipient:      h.recipient,
		Title:          "Feedback from " + address,
		Body:           message,
		ActionLabel:    "Open PostMovo",
		ActionURL:      h.appURL,
		PreferencesURL: h.appURL + "/settings?tab=notifications",
		IdempotencyKey: "feedback:" + uuid.NewString(),
	}); err != nil {
		log.Printf("feedback delivery failed: %v", err)
		return nil, huma.Error503ServiceUnavailable("feedback could not be sent")
	}
	return nil, nil
}
