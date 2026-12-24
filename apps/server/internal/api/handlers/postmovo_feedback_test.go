package handlers

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humaecho"
	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/require"

	"github.com/openpost/backend/internal/services/passwordmail"
	"github.com/openpost/backend/internal/services/ratelimit"
)

type feedbackMailbox struct {
	sent []passwordmail.IdentityMessage
	err  error
}

func (m *feedbackMailbox) SendIdentityEmail(_ context.Context, message passwordmail.IdentityMessage) error {
	if m.err != nil {
		return m.err
	}
	m.sent = append(m.sent, message)
	return nil
}

func postFeedback(t *testing.T, sender passwordmail.IdentitySender, recipient, token string, messages ...string) []int {
	t.Helper()
	e := echo.New()
	api := humaecho.NewV4WithGroup(e, e.Group("/api/v1"), huma.DefaultConfig("Test", "1.0.0"))
	author := func(_ context.Context, userID string) (string, error) { return userID + "@example.com", nil }
	NewFeedbackHandler(browserSessionTestAuthenticator(), author, sender, ratelimit.New(), recipient, "https://app.example.test/").RegisterRoutes(api)

	codes := make([]int, 0, len(messages))
	for _, message := range messages {
		req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/api/v1/feedback", strings.NewReader(`{"message":"`+message+`"}`))
		req.Header.Set("Content-Type", "application/json")
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)
		codes = append(codes, rec.Code)
	}
	return codes
}

func TestFeedbackReachesTheSupportMailboxWithTheAuthorsAddress(t *testing.T) {
	t.Parallel()
	mailbox := &feedbackMailbox{}
	require.Equal(t, []int{http.StatusNoContent}, postFeedback(t, mailbox, "help@example.test", "web-token", " The calendar is great "))
	require.Len(t, mailbox.sent, 1)
	require.Equal(t, "help@example.test", mailbox.sent[0].Recipient)
	require.Equal(t, "Feedback from user-1@example.com", mailbox.sent[0].Title)
	require.Equal(t, "The calendar is great", mailbox.sent[0].Body)

	unnamed := &feedbackMailbox{}
	require.Equal(t, []int{http.StatusNoContent}, postFeedback(t, unnamed, "", "web-token", "Hi"))
	require.Equal(t, supportAddress, unnamed.sent[0].Recipient)
}

func TestFeedbackRefusals(t *testing.T) {
	t.Parallel()
	mailbox := &feedbackMailbox{}
	require.Equal(t, []int{http.StatusUnauthorized}, postFeedback(t, mailbox, "", "", "Hi"))
	require.Equal(t, []int{http.StatusBadRequest}, postFeedback(t, mailbox, "", "web-token", "   "))
	require.Equal(t, []int{http.StatusServiceUnavailable}, postFeedback(t, nil, "", "web-token", "Hi"))
	require.Equal(t, []int{http.StatusServiceUnavailable}, postFeedback(t, &feedbackMailbox{err: errors.New("down")}, "", "web-token", "Hi"))
	require.Empty(t, mailbox.sent)

	many := make([]string, 11)
	for i := range many {
		many[i] = "Hi"
	}
	codes := postFeedback(t, mailbox, "", "web-token", many...)
	require.Equal(t, http.StatusNoContent, codes[9])
	require.Equal(t, http.StatusTooManyRequests, codes[10])
	require.Len(t, mailbox.sent, 10)
}
