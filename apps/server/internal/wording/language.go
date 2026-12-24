package wording

import (
	"net/http"
	"strings"
)

// languageCookie is where the web app keeps the language someone reads it in.
const languageCookie = "PARAGLIDE_LOCALE"

// Requested is the language a request asks for, chosen as the web app chooses
// its own: the one kept in its cookie, else the first language of the browser
// that PostMovo speaks. It is empty when the request names none of them.
func Requested(cookieHeader, acceptLanguage string) string {
	request := &http.Request{Header: http.Header{"Cookie": []string{cookieHeader}}}
	if cookie, err := request.Cookie(languageCookie); err == nil {
		if language := Spoken(cookie.Value); language != "" {
			return language
		}
	}
	for tag := range strings.SplitSeq(acceptLanguage, ",") {
		tag, _, _ = strings.Cut(tag, ";")
		if language := Spoken(tag); language != "" {
			return language
		}
	}
	return ""
}

// Spoken is PostMovo's language for a tag such as "de-AT", empty for none.
// Hong Kong and Macao read Traditional Chinese (chinese-script.ts in the web app).
func Spoken(tag string) string {
	tag = strings.ToLower(strings.TrimSpace(tag))
	for _, traditional := range []string{"zh-hant", "zh-tw", "zh-hk", "zh-mo"} {
		if tag == traditional || strings.HasPrefix(tag, traditional+"-") {
			return "zh-TW"
		}
	}
	base, _, _ := strings.Cut(tag, "-")
	match := ""
	for language := range languages {
		if strings.EqualFold(language, tag) {
			return language
		}
		if strings.EqualFold(language, base) {
			match = language
		}
	}
	return match
}
