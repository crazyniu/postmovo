package passwordmail

import (
	"fmt"
	"html"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/openpost/backend/internal/services/transactionalmail"
)

var verificationCodePattern = regexp.MustCompile(`^[0-9]{6}$`)

type messageContent struct {
	Subject string
	Text    string
	HTML    string
}

func resetContent(message ResetMessage) (messageContent, error) {
	resetURL := strings.TrimSpace(message.ResetURL)
	if resetURL == "" {
		return messageContent{}, fmt.Errorf("password reset URL is required")
	}
	expires := message.ExpiresAt.UTC().Format(time.RFC1123)
	text := "A password reset was requested for your PostMovo account.\n\n" +
		"Open this link to choose a new password:\n" + resetURL + "\n\n" +
		"This single-use link expires at " + expires + ".\n" +
		"If you did not request this change, you can ignore this email.\n"
	htmlBody := mailPage(
		mailHeading("Reset your password"),
		mailText("A password reset was requested for your PostMovo account."),
		mailButton("Choose a new password", resetURL),
		mailNote("This single-use link expires at "+expires+"."),
		mailNote("If you did not request this change, you can ignore this email."),
	)
	return messageContent{Subject: "Reset your PostMovo password", Text: text, HTML: htmlBody}, nil
}

func verificationContent(message VerificationMessage) (messageContent, error) {
	code := strings.TrimSpace(message.Code)
	if !verificationCodePattern.MatchString(code) {
		return messageContent{}, fmt.Errorf("email verification code must contain six digits")
	}
	expires := message.ExpiresAt.UTC().Format(time.RFC1123)
	text := "Use this code to verify your PostMovo email address:\n\n" + code + "\n\n" +
		"This code expires at " + expires + ".\n" +
		"If you did not create a PostMovo account, you can ignore this email.\n"
	htmlBody := mailPage(
		mailHeading("Verify your email"),
		mailText("Use this code to verify your PostMovo email address:"),
		mailCode(code),
		mailNote("This code expires at "+expires+"."),
		mailNote("If you did not create a PostMovo account, you can ignore this email."),
	)
	return messageContent{Subject: "Verify your PostMovo email", Text: text, HTML: htmlBody}, nil
}

func notificationContent(message notificationMessage) (messageContent, error) {
	title := strings.Join(strings.Fields(strings.TrimSpace(message.Title)), " ")
	if title == "" {
		return messageContent{}, fmt.Errorf("notification title is required")
	}
	if len([]rune(title)) > 160 {
		return messageContent{}, fmt.Errorf("notification title must not exceed 160 characters")
	}
	body := strings.TrimSpace(message.Body)
	if len([]rune(body)) > 2_000 {
		return messageContent{}, fmt.Errorf("notification body must not exceed 2000 characters")
	}
	actionURL, err := absoluteHTTPURL(message.ActionURL)
	if err != nil {
		return messageContent{}, fmt.Errorf("invalid notification action URL: %w", err)
	}
	preferencesURL, err := absoluteHTTPURL(message.PreferencesURL)
	if err != nil {
		return messageContent{}, fmt.Errorf("invalid notification preferences URL: %w", err)
	}

	textParts := []string{title}
	if body != "" {
		textParts = append(textParts, body)
	}
	if actionURL != "" {
		textParts = append(textParts, "Review in PostMovo:\n"+actionURL)
	}
	if preferencesURL != "" {
		textParts = append(textParts, "Manage notification preferences:\n"+preferencesURL)
	}

	htmlParts := []string{mailHeading(title)}
	if body != "" {
		htmlParts = append(htmlParts, mailText(body))
	}
	if actionURL != "" {
		htmlParts = append(htmlParts, mailButton("Review in PostMovo", actionURL))
	}
	if preferencesURL != "" {
		htmlParts = append(htmlParts, `<p style="margin:0;font-size:13px"><a href="`+
			html.EscapeString(preferencesURL)+`" style="color:`+mailQuiet+`">Manage notification preferences</a></p>`)
	}

	return messageContent{
		Subject: "PostMovo: " + title,
		Text:    strings.Join(textParts, "\n\n") + "\n",
		HTML:    mailPage(htmlParts...),
	}, nil
}

func workspaceInvitationContent(message transactionalmail.WorkspaceInvitationMessage) (messageContent, error) {
	workspaceName := strings.Join(strings.Fields(strings.TrimSpace(message.WorkspaceName)), " ")
	if workspaceName == "" {
		return messageContent{}, fmt.Errorf("workspace name is required")
	}
	inviterName := strings.Join(strings.Fields(strings.TrimSpace(message.InviterName)), " ")
	if inviterName == "" {
		return messageContent{}, fmt.Errorf("workspace invitation inviter is required")
	}
	role := strings.ToLower(strings.TrimSpace(message.Role))
	roleLabel := map[string]string{"admin": "Administrator", "editor": "Editor", "approver": "Approver", "viewer": "Viewer"}[role]
	if roleLabel == "" {
		return messageContent{}, fmt.Errorf("workspace invitation role is invalid")
	}
	acceptURL, err := absoluteHTTPURL(message.AcceptURL)
	if err != nil || acceptURL == "" {
		return messageContent{}, fmt.Errorf("invalid workspace invitation acceptance URL")
	}
	if message.ExpiresAt.IsZero() {
		return messageContent{}, fmt.Errorf("workspace invitation expiry is required")
	}
	expires := message.ExpiresAt.UTC().Format(time.RFC1123)
	subject := "You are invited to " + workspaceName + " on PostMovo"
	text := inviterName + " invited you to join " + workspaceName + " on PostMovo.\n\n" +
		"Role: " + roleLabel + "\n" +
		"Accept the invitation:\n" + acceptURL + "\n\n" +
		"This single-use link expires at " + expires + ".\n" +
		"If you were not expecting this invitation, you can ignore this email.\n"
	htmlBody := mailPage(
		mailHeading("Join "+workspaceName),
		mailText(inviterName+" invited you to join "+workspaceName+" on PostMovo as "+roleLabel+"."),
		mailButton("Accept invitation", acceptURL),
		mailNote("This single-use link expires at "+expires+"."),
		mailNote("If you were not expecting this invitation, you can ignore this email."),
	)
	return messageContent{Subject: subject, Text: text, HTML: htmlBody}, nil
}

func absoluteHTTPURL(value string) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return "", nil
	}
	parsed, err := url.Parse(value)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" || parsed.User != nil {
		return "", fmt.Errorf("URL must be absolute HTTP or HTTPS")
	}
	return parsed.String(), nil
}
