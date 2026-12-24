package passwordmail

import (
	"fmt"
	"html"
	"net/url"
	"regexp"
	"strings"

	"github.com/openpost/backend/internal/services/transactionalmail"
	"github.com/openpost/backend/internal/wording"
)

var verificationCodePattern = regexp.MustCompile(`^[0-9]{6}$`)

type messageContent struct {
	Words   wording.Words
	Subject string
	Text    string
	// Preview is the line an inbox shows after the subject.
	Preview string
	Parts   []string
}

func (c messageContent) html(appURL string) string {
	return mailPage(c.Words, appURL, c.Preview, c.Parts...)
}

func resetContent(message ResetMessage) (messageContent, error) {
	resetURL := strings.TrimSpace(message.ResetURL)
	if resetURL == "" {
		return messageContent{}, fmt.Errorf("password reset URL is required")
	}
	words := wording.In(message.Language)
	body, button := words.Say("postmovo_mail_reset_body"), words.Say("auth_reset_heading")
	expires := words.Say("postmovo_mail_link_expires", "time", words.Time(message.ExpiresAt))
	ignore := words.Say("postmovo_mail_ignore")
	return messageContent{
		Words: words, Subject: words.Say("postmovo_mail_reset_subject"), Preview: body,
		Text: plainText(body, button+":\n"+resetURL, expires+"\n"+ignore),
		Parts: []string{
			mailHeading(words.Say("auth_forgot_heading")), mailText(words, body, ""),
			mailButton(button, resetURL), mailNote(expires), mailNote(ignore),
		},
	}, nil
}

func verificationContent(message VerificationMessage) (messageContent, error) {
	code := strings.TrimSpace(message.Code)
	if !verificationCodePattern.MatchString(code) {
		return messageContent{}, fmt.Errorf("email verification code must contain six digits")
	}
	words := wording.In(message.Language)
	body := words.Say("postmovo_mail_code_body")
	expires := words.Say("postmovo_mail_code_expires", "time", words.Time(message.ExpiresAt))
	ignore := words.Say("postmovo_mail_ignore")
	return messageContent{
		Words: words, Subject: words.Say("postmovo_mail_code_subject"), Preview: codeSentence(words, code),
		Text: plainText(body, code, expires+"\n"+ignore),
		Parts: []string{
			mailHeading(words.Say("postmovo_mail_code_heading")), mailText(words, body, ""),
			mailCode(code), mailNote(expires), mailNote(ignore),
		},
	}, nil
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
	words := wording.In(message.Language)
	preview, _, _ := strings.Cut(body, "\n")
	if code != "" {
		preview = codeSentence(words, code)
	}
	action := strings.TrimSpace(message.ActionLabel)
	if action == "" {
		action = words.Say("postmovo_mail_open")
	}

	subject := title
	if !strings.Contains(title, "PostMovo") {
		subject = "PostMovo: " + title
	}
	return messageContent{
		Words:   words,
		Subject: subject,
		Text:    notificationText(words, title, code, body, action, actionURL, preferencesURL),
		Preview: preview,
		Parts:   notificationParts(words, title, code, body, action, actionURL, preferencesURL),
	}, nil
}

func notificationText(words wording.Words, title, code, body, action, actionURL, preferencesURL string) string {
	parts := []string{title}
	if code != "" {
		parts = append(parts, codeSentence(words, code))
	}
	if body != "" {
		parts = append(parts, body)
	}
	if actionURL != "" {
		parts = append(parts, action+":\n"+actionURL)
	}
	if preferencesURL != "" {
		parts = append(parts, words.Say("notifications_open_settings")+":\n"+preferencesURL)
	}
	return plainText(parts...)
}

func notificationParts(words wording.Words, title, code, body, action, actionURL, preferencesURL string) []string {
	parts := []string{mailHeading(title)}
	if code != "" {
		parts = append(parts, mailCode(code))
	}
	if body != "" {
		parts = append(parts, mailText(words, body, webOrigin(preferencesURL)))
	}
	if actionURL != "" {
		parts = append(parts, mailButton(action, actionURL))
	}
	if preferencesURL != "" {
		parts = append(parts, `<p style="margin:0 0 8px;font-size:14px"><a href="`+
			html.EscapeString(preferencesURL)+`" style="color:`+mailQuiet+`">`+
			html.EscapeString(words.Say("notifications_open_settings"))+`</a></p>`)
	}
	return parts
}

func codeSentence(words wording.Words, code string) string {
	return words.Say("postmovo_mail_code_sentence", "code", code)
}

func plainText(paragraphs ...string) string {
	return strings.Join(paragraphs, "\n\n") + "\n"
}

var roleNames = map[string]wording.Key{
	"admin":    wording.Key("settings_role_admin"),
	"editor":   wording.Key("settings_role_editor"),
	"approver": wording.Key("settings_role_approver"),
	"viewer":   wording.Key("settings_role_viewer"),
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
	role, known := roleNames[strings.ToLower(strings.TrimSpace(message.Role))]
	if !known {
		return messageContent{}, fmt.Errorf("workspace invitation role is invalid")
	}
	acceptURL, err := absoluteHTTPURL(message.AcceptURL)
	if err != nil || acceptURL == "" {
		return messageContent{}, fmt.Errorf("invalid workspace invitation acceptance URL")
	}
	if message.ExpiresAt.IsZero() {
		return messageContent{}, fmt.Errorf("workspace invitation expiry is required")
	}
	words := wording.In(message.Language)
	body := words.Say("postmovo_mail_invite_body", "inviter", inviterName, "workspace", workspaceName)
	yourRole := words.Say("postmovo_mail_invite_role", "role", words.Say(role))
	accept := words.Say("postmovo_mail_invite_accept")
	expires := words.Say("postmovo_mail_link_expires", "time", words.Time(message.ExpiresAt))
	ignore := words.Say("postmovo_mail_invite_ignore")
	return messageContent{
		Words: words, Subject: words.Say("postmovo_mail_invite_subject", "workspace", workspaceName), Preview: body,
		Text: plainText(body+"\n"+yourRole, accept+":\n"+acceptURL, expires+"\n"+ignore),
		Parts: []string{
			mailHeading(words.Say("invite_landing_heading", "workspace", workspaceName)),
			mailText(words, body+"\n"+yourRole, ""), mailButton(accept, acceptURL), mailNote(expires), mailNote(ignore),
		},
	}, nil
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
