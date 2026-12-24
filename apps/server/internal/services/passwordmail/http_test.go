package passwordmail

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/openpost/backend/internal/services/transactionalmail"
	"github.com/stretchr/testify/require"
)

func TestResendSenderUsesBearerAuthAndIdempotency(t *testing.T) {
	t.Parallel()

	var received map[string]any
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "/emails", r.URL.Path)
		require.Equal(t, "Bearer resend-secret", r.Header.Get("Authorization"))
		require.Equal(t, "verify-challenge-1", r.Header.Get("Idempotency-Key"))
		require.NoError(t, json.NewDecoder(r.Body).Decode(&received))
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"id":"email-1"}`))
	}))
	defer server.Close()

	sender, err := NewResendSender(ResendConfig{
		APIKey:  "resend-secret",
		From:    "PostMovo <hello@example.com>",
		AppURL:  "https://app.example.com/",
		BaseURL: server.URL,
		Client:  server.Client(),
	})
	require.NoError(t, err)
	require.NoError(t, sender.SendEmailVerification(context.Background(), VerificationMessage{
		Recipient: "person@example.com", Code: "123456",
		ExpiresAt: time.Now().UTC().Add(10 * time.Minute), IdempotencyKey: "verify-challenge-1",
	}))
	require.Equal(t, "Verify your PostMovo email", received["subject"])
	require.Contains(t, received["text"], "123456")
	require.Contains(t, received["html"], `src="https://app.example.com/assets/brand/postmovo-mark.png`)
	require.Contains(t, received["html"], ">123456</p>")
}

func TestIdentityEmailShowsItsCodeOnItsOwn(t *testing.T) {
	content, err := notificationContent(notificationMessage(IdentityMessage{
		Title: "Confirm your PostMovo sign-in email", Body: "The code expires in 15 minutes.", Code: "123456",
	}))
	require.NoError(t, err)
	require.Contains(t, content.Text, "Your code is 123456.")
	require.Contains(t, content.html(""), ">123456</p>")
	require.Equal(t, "Your code is 123456.", content.Preview)

	_, err = notificationContent(notificationMessage{Title: "Confirm", Code: "12<b>"})
	require.Error(t, err)
}

func TestDigestKeepsItsLinesAndHidesOnlyTheAppsOwnAddresses(t *testing.T) {
	content, err := notificationContent(notificationMessage{
		Title:          "Your daily PostMovo digest",
		Body:           "1. Post failed https://app.example.com/posts/1?a=1&b=2\n2. <i>New reply</i> https://elsewhere.example/x",
		PreferencesURL: "https://app.example.com/settings?tab=notifications",
	})
	require.NoError(t, err)
	page := content.html("https://app.example.com")
	require.Contains(t, page, `1. Post failed <a href="https://app.example.com/posts/1?a=1&amp;b=2"`)
	require.Contains(t, page, `>Open</a><br>2. &lt;i&gt;New reply&lt;/i&gt; https://elsewhere.example/x</p>`)
}

func TestANoticeCanHaveASecondLinkBelowItsButton(t *testing.T) {
	message := notificationMessage{
		Title: "Your free trial ends on January 21, 2027", ActionLabel: "See my plan", ActionURL: "https://app.example.com/settings?tab=plans",
		SecondLabel: "Cancel before then & pay nothing", SecondURL: "https://app.example.com/settings?tab=plans&cancel=1",
	}
	content, err := notificationContent(message)
	require.NoError(t, err)
	require.Contains(t, content.Text, "Cancel before then & pay nothing:\nhttps://app.example.com/settings?tab=plans&cancel=1")
	page := content.html("")
	require.Contains(t, page, `href="https://app.example.com/settings?tab=plans&amp;cancel=1"`)
	require.Contains(t, page, "Cancel before then &amp; pay nothing</a>")

	message.SecondURL = "javascript:alert(1)"
	_, err = notificationContent(message)
	require.Error(t, err)
}

func TestApproverInvitationIncludesRoleAndAcceptanceLink(t *testing.T) {
	content, err := workspaceInvitationContent(transactionalmail.WorkspaceInvitationMessage{WorkspaceName: "Agency client", InviterName: "Agency", Role: "approver", ExpiresAt: time.Now().Add(time.Hour), AcceptURL: "https://openpost.test/invite/example"})
	require.NoError(t, err)
	require.Contains(t, content.Text, "Your role: Approver")
	require.Contains(t, content.html(""), "https://openpost.test/invite/example")
}

func TestNotificationContentRejectsUnsafeURLsAndHeaderInjection(t *testing.T) {
	_, err := notificationContent(notificationMessage{
		Title: "Publish failed\r\nBcc: target@example.com", ActionURL: "javascript:alert(1)",
	})
	require.Error(t, err)

	content, err := notificationContent(notificationMessage{Title: "Publish failed\r\nBcc: target@example.com"})
	require.NoError(t, err)
	require.False(t, strings.ContainsAny(content.Subject, "\r\n"))
}
