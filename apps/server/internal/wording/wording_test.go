package wording

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestSayFillsInTheNamesInTheReadersLanguage(t *testing.T) {
	require.Equal(t, "Your code is 123456.", In("en").Say("postmovo_mail_code_sentence", "code", "123456"))
	require.Equal(t, "你的验证码是 123456。", In("zh").Say("postmovo_mail_code_sentence", "code", "123456"))
	require.Equal(t, "Your code is 123456.", In("tlh").Say("postmovo_mail_code_sentence", "code", "123456"), "an unknown language reads English")
	// A name that looks like a placeholder stays as the person wrote it.
	require.Equal(t, "{workspace} invited you to join Team on PostMovo.",
		In("en").Say("postmovo_mail_invite_body", "inviter", "{workspace}", "workspace", "Team"))
}

// A new sentence gets its Chinese words at once. The other languages say it in
// English until the texts are final and are translated together.
func TestEveryLanguageKnowsItsSentences(t *testing.T) {
	require.Len(t, languages, 16)
	for language, messages := range languages {
		for key := range messages {
			require.NotEmpty(t, languages[English][key], "%s has %s, which nothing says", language, key)
		}
		if strings.HasPrefix(language, "zh") {
			require.Len(t, messages, len(languages[English]), language)
		}
	}
	require.Equal(t, "Your code is 123456.", Words{language: "de"}.Say("postmovo_mail_code_sentence", "code", "123456"))
}

func TestTimeCannotBeReadAsAnotherDay(t *testing.T) {
	moment := time.Date(2027, 1, 2, 23, 4, 0, 0, time.FixedZone("Taipei", 8*60*60))
	require.Equal(t, "January 2, 2027 at 15:04 UTC", In("en").Time(moment))
	require.Equal(t, "2027-01-02 15:04 UTC", In("de").Time(moment))
}

func TestRequestedFollowsTheWebApp(t *testing.T) {
	for name, test := range map[string]struct{ cookie, accept, want string }{
		"chosen in the app":                {"openpost_session=x; PARAGLIDE_LOCALE=ja", "de-DE,de;q=0.9", "ja"},
		"first language of the browser":    {"", "de-AT,de;q=0.9,en;q=0.8", "de"},
		"a language the app does not have": {"", "nl-NL,nl;q=0.9,fr;q=0.8", "fr"},
		"Brazil and Portugal differ":       {"", "pt-BR,pt;q=0.9", "pt-BR"},
		"Portugal":                         {"", "pt-PT", "pt"},
		"Taiwan":                           {"", "zh-TW,zh;q=0.9", "zh-TW"},
		"Hong Kong":                        {"", "zh-Hant-HK", "zh-TW"},
		"mainland script":                  {"", "zh-Hans-SG,zh;q=0.9", "zh"},
		"a cookie nobody set":              {"PARAGLIDE_LOCALE=xx", "it", "it"},
		"no word about it":                 {"", "", ""},
		"anything":                         {"", "*", ""},
	} {
		t.Run(name, func(t *testing.T) {
			require.Equal(t, test.want, Requested(test.cookie, test.accept))
		})
	}
}
