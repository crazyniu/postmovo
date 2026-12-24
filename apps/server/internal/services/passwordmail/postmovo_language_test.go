package passwordmail

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/openpost/backend/internal/services/transactionalmail"
)

func TestEveryMailSpeaksTheReadersLanguage(t *testing.T) {
	expires := time.Date(2027, 1, 2, 3, 4, 0, 0, time.UTC)
	mails := map[string]func(language string) (messageContent, error){
		"reset": func(language string) (messageContent, error) {
			return resetContent(ResetMessage{Language: language, ResetURL: "https://app.example.com/reset", ExpiresAt: expires})
		},
		"code": func(language string) (messageContent, error) {
			return verificationContent(VerificationMessage{Language: language, Code: "123456", ExpiresAt: expires})
		},
		"invitation": func(language string) (messageContent, error) {
			return workspaceInvitationContent(transactionalmail.WorkspaceInvitationMessage{
				Language: language, WorkspaceName: "Studio", InviterName: "Mia", Role: "approver",
				AcceptURL: "https://app.example.com/invite?token=x", ExpiresAt: expires,
			})
		},
		"notice": func(language string) (messageContent, error) {
			return notificationContent(notificationMessage{
				Language: language, Title: "Studio", Code: "123456", ActionURL: "https://app.example.com/publications/1",
				PreferencesURL: "https://app.example.com/settings?tab=notifications",
			})
		},
	}
	for name, mail := range mails {
		english, err := mail("en")
		require.NoError(t, err)
		require.Contains(t, english.html(""), `<html lang="en" dir="ltr">`)
		for _, language := range []string{"ar", "de", "es", "fr", "it", "ja", "ko", "pl", "pt", "pt-BR", "ru", "sk", "tr", "zh", "zh-TW"} {
			content, err := mail(language)
			require.NoError(t, err)
			page := content.html("https://app.example.com")
			require.NotEqual(t, english.Text, content.Text, "%s in %s", name, language)
			require.NotContains(t, content.Subject+content.Text+page, "{", "%s in %s", name, language)
			require.Contains(t, page, `<html lang="`+language+`"`)
			require.Equal(t, language == "ar", content.Words.RightToLeft())
		}
	}
	arabic, err := mails["code"]("ar")
	require.NoError(t, err)
	require.Contains(t, arabic.html(""), `<table role="presentation" dir="rtl"`)
}
