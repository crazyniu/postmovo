package providerlimits

import (
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"mvdan.cc/xurls/v2"
)

var xEmailGroup = xURLPattern.SubexpIndex("relaxedEmail")

// XLink returns the first link X makes of a post's text, or nothing. X bills an
// app far more for a post with a link. It also links a bare domain such as
// example.com, but no email address and no part of a handle.
func XLink(text string) string {
	for _, match := range xURLPattern.FindAllStringSubmatchIndex(text, -1) {
		if match[2*xEmailGroup] >= 0 {
			continue
		}
		link := text[match[0]:match[1]]
		scheme, _, hasScheme := strings.Cut(link, "://")
		if hasScheme && (strings.EqualFold(scheme, "http") || strings.EqualFold(scheme, "https")) {
			return link
		}
		if !hasScheme && xLinksDomain(text[:match[0]], link) {
			return link
		}
	}
	return ""
}

func xLinksDomain(before, link string) bool {
	host, _, _ := strings.Cut(link, "/")
	host, _, _ = strings.Cut(host, ":")
	dot := strings.LastIndexByte(host, '.')
	if dot < 0 {
		return false
	}
	// The end of an IP address or a version number has no letter.
	top := strings.ToLower(host[dot+1:])
	if strings.IndexFunc(top, unicode.IsLetter) < 0 || slices.Contains(xurls.PseudoTLDs, top) {
		return false
	}
	last, _ := utf8.DecodeLastRuneInString(before)
	return !strings.ContainsRune("@＠$#＃-_./", last)
}
