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

func TestEveryLanguageWritesDatesItsOwnWay(t *testing.T) {
	moment := time.Date(2027, 1, 2, 23, 4, 0, 0, time.FixedZone("Taipei", 8*60*60))
	for language, want := range map[string]string{
		"en": "January 2, 2027 at 15:04 UTC", "de": "2. Januar 2027 um 15:04 UTC", "pl": "2 stycznia 2027 o 15:04 UTC", "zh-TW": "2027年1月2日 15:04 UTC",
	} {
		require.Equal(t, want, In(language).Time(moment))
	}
	for language := range languages {
		written := map[string]bool{}
		for month := time.January; month <= time.December; month++ {
			date := In(language).Date(time.Date(2027, month, 24, 0, 0, 0, 0, time.UTC))
			require.Contains(t, date, "24", language)
			require.NotContains(t, date, "{", language)
			written[date] = true
		}
		require.Len(t, written, 12, language)
	}
}

func TestValuesKeepTheirOrderInArabic(t *testing.T) {
	said := In("ar").Say("postmovo_notification_comment_by", "author", "@mia", "network", "Instagram")
	require.Contains(t, said, "\u2068@mia\u2069")
	require.Contains(t, In("ar").Say("postmovo_mail_code_sentence", "code", "123456"), " 123456", "a code is copied without anything around it")
	require.NotContains(t, In("de").Say("postmovo_notification_comment_by", "author", "@mia", "network", "Instagram"), "\u2068")
	require.Equal(t, "\u200f\u2068X\u2069، \u2068Threads\u2069", In("ar").List([]string{"X", "Threads"}))
	require.Empty(t, In("ar").List(nil))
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
