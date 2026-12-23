package passwordmail

import (
	"fmt"
	"html"
	"net/url"
	"regexp"
	"strings"

	"github.com/openpost/backend/internal/services/transactionalmail"
)

var verificationCodePattern = regexp.MustCompile(`^[0-9]{6}$`)

type messageContent struct {
	Subject string
	Text    string
	// Preview is the line an inbox shows after the subject.
	Preview string
	Parts   []string
}

func (c messageContent) html(appURL string) string {
	return mailPage(appURL, c.Preview, c.Parts...)
}

func resetContent(message ResetMessage) (messageContent, error) {
	resetURL := strings.TrimSpace(message.ResetURL)
	if resetURL == "" {
		return messageContent{}, fmt.Errorf("password reset URL is required")
	}
	expires := mailTime(message.ExpiresAt)
	text := "A password reset was requested for your PostMovo account.\n\n" +
		"Open this link to choose a new password:\n" + resetURL + "\n\n" +
		"This single-use link expires on " + expires + ".\n" +
		"If you did not request this change, you can ignore this email.\n"
	parts := []string{
		mailHeading("Reset your password"),
		mailText("A password reset was requested for your PostMovo account.", ""),
		mailButton("Choose a new password", resetURL),
		mailNote("This single-use link expires on " + expires + "."),
		mailNote("If you did not request this change, you can ignore this email."),
	}
	return messageContent{Subject: "Reset your PostMovo password", Text: text, Preview: "Choose a new password.", Parts: parts}, nil
}

func verificationContent(message VerificationMessage) (messageContent, error) {
	code := strings.TrimSpace(message.Code)
	if !verificationCodePattern.MatchString(code) {
		return messageContent{}, fmt.Errorf("email verification code must contain six digits")
	}
	expires := mailTime(message.ExpiresAt)
	text := "Use this code to verify your PostMovo email address:\n\n" + code + "\n\n" +
		"This code expires on " + expires + ".\n" +
		"If you did not create a PostMovo account, you can ignore this email.\n"
	parts := []string{
		mailHeading("Verify your email"),
		mailText("Use this code to verify your PostMovo email address:", ""),
		mailCode(code),
		mailNote("This code expires on " + expires + "."),
		mailNote("If you did not create a PostMovo account, you can ignore this email."),
	}
	return messageContent{Subject: "Verify your PostMovo email", Text: text, Preview: codeSentence(code), Parts: parts}, nil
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

	code := strings.TrimSpace(message.Code)
	if code != "" && !verificationCodePattern.MatchString(code) {
		return messageContent{}, fmt.Errorf("confirmation code must contain six digits")
	}
	preview, _, _ := strings.Cut(body, "\n")
	if code != "" {
		preview = codeSentence(code)
	}

	subject := title
	if !strings.Contains(title, "PostMovo") {
		subject = "PostMovo: " + title
	}
	return messageContent{
		Subject: subject,
		Text:    notificationText(title, code, body, actionURL, preferencesURL),
		Preview: preview,
		Parts:   notificationParts(title, code, body, actionURL, preferencesURL),
	}, nil
}

func notificationText(title, code, body, actionURL, preferencesURL string) string {
	parts := []string{title}
	if code != "" {
		parts = append(parts, codeSentence(code))
	}
	if body != "" {
		parts = append(parts, body)
	}
	if actionURL != "" {
		parts = append(parts, "Review in PostMovo:\n"+actionURL)
	}
	if preferencesURL != "" {
		parts = append(parts, "Manage notification preferences:\n"+preferencesURL)
	}
	return strings.Join(parts, "\n\n") + "\n"
}

func notificationParts(title, code, body, actionURL, preferencesURL string) []string {
	parts := []string{mailHeading(title)}
	if code != "" {
		parts = append(parts, mailCode(code))
	}
	if body != "" {
		parts = append(parts, mailText(body, webOrigin(preferencesURL)))
	}
	if actionURL != "" {
		parts = append(parts, mailButton("Review in PostMovo", actionURL))
	}
	if preferencesURL != "" {
		parts = append(parts, `<p style="margin:0 0 8px;font-size:14px"><a href="`+
			html.EscapeString(preferencesURL)+`" style="color:`+mailQuiet+`">Manage notification preferences</a></p>`)
	}
	return parts
}

func codeSentence(code string) string {
	return "Your code is " + code + "."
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
	expires := mailTime(message.ExpiresAt)
	subject := "You are invited to " + workspaceName + " on PostMovo"
	text := inviterName + " invited you to join " + workspaceName + " on PostMovo.\n\n" +
		"Role: " + roleLabel + "\n" +
		"Accept the invitation:\n" + acceptURL + "\n\n" +
		"This single-use link expires on " + expires + ".\n" +
		"If you were not expecting this invitation, you can ignore this email.\n"
	parts := []string{
		mailHeading("Join " + workspaceName),
		mailText(inviterName+" invited you to join "+workspaceName+" on PostMovo as "+roleLabel+".", ""),
		mailButton("Accept invitation", acceptURL),
		mailNote("This single-use link expires on " + expires + "."),
		mailNote("If you were not expecting this invitation, you can ignore this email."),
	}
	return messageContent{Subject: subject, Text: text, Preview: inviterName + " invited you as " + roleLabel + ".", Parts: parts}, nil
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

func webOrigin(value string) string {
	parsed, err := url.Parse(value)
	if err != nil || parsed.Host == "" {
		return ""
	}
	return parsed.Scheme + "://" + parsed.Host
}
