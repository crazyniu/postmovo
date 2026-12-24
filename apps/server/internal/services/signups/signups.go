// Package signups records where an account came from: the web or a phone app,
// how the person signs in, and the site or campaign that brought them. It is
// written once, in the transaction that makes the account, so a sign-up never
// goes uncounted and a later visit never changes it.
package signups

import (
	"context"
	"encoding/json"
	"regexp"
	"strings"
	"time"
	"unicode"

	"github.com/uptrace/bun"

	"github.com/openpost/backend/internal/models"
)

// Surfaces an account can be made on.
const (
	SurfaceWeb     = "web"
	SurfaceIOS     = "ios"
	SurfaceAndroid = "android"
)

// Ways to sign in when the account is made.
const (
	MethodEmail = "email"
	MethodSSO   = "sso"
)

const maxTextLength = 80

// Origin is what a visitor brought along. The browser reports it, so it is a
// hint for statistics and never decides anything.
type Origin struct {
	Surface     string `json:"surface,omitempty"`
	Source      string `json:"source,omitempty"`
	Medium      string `json:"medium,omitempty"`
	Campaign    string `json:"campaign,omitempty"`
	Referrer    string `json:"referrer,omitempty"`
	LandingPage string `json:"landing_page,omitempty"`
	Country     string `json:"country,omitempty"`
	// Reported tells a person who came directly from one nobody asked.
	Reported bool `json:"reported,omitempty"`
}

// Encode turns the origin into text that waits while the person is at an
// identity provider.
func (o Origin) Encode() string {
	encoded, err := json.Marshal(o)
	if err != nil {
		return ""
	}
	return string(encoded)
}

// Decode reads what Encode wrote. Anything else is an unknown origin.
func Decode(value string) Origin {
	var origin Origin
	if json.Unmarshal([]byte(value), &origin) != nil {
		return Origin{}
	}
	return origin
}

// Record stores where the new account came from.
func Record(ctx context.Context, db bun.IDB, userID, method string, origin Origin, at time.Time) error {
	row := models.UserSignUp{
		UserID: userID, Surface: surfaceOf(origin.Surface), Method: method,
		Campaign: cleanText(origin.Campaign), LandingPage: cleanPath(origin.LandingPage),
		Country: cleanCountry(origin.Country), CreatedAt: at,
	}
	if origin.Reported {
		source, medium := sourceOf(origin)
		row.Source, row.Medium = &source, medium
	}
	_, err := db.NewInsert().Model(&row).Exec(ctx)
	return err
}

func surfaceOf(value string) string {
	switch value {
	case SurfaceIOS, SurfaceAndroid:
		return value
	default:
		return SurfaceWeb
	}
}

type site struct{ source, medium string }

// knownSites names the sites people come from most, so that every address of
// one of them counts as one source.
var knownSites = map[string]site{
	"bing.com": {"bing", "organic"}, "duckduckgo.com": {"duckduckgo", "organic"},
	"ecosia.org": {"ecosia", "organic"}, "search.brave.com": {"brave", "organic"},
	"baidu.com": {"baidu", "organic"}, "naver.com": {"naver", "organic"},
	"chatgpt.com": {"chatgpt", "ai"}, "chat.openai.com": {"chatgpt", "ai"},
	"claude.ai": {"claude", "ai"}, "perplexity.ai": {"perplexity", "ai"},
	"gemini.google.com": {"gemini", "ai"}, "copilot.microsoft.com": {"copilot", "ai"},
	"youtube.com": {"youtube", "social"}, "youtu.be": {"youtube", "social"},
	"tiktok.com": {"tiktok", "social"}, "instagram.com": {"instagram", "social"},
	"facebook.com": {"facebook", "social"}, "threads.net": {"threads", "social"},
	"threads.com": {"threads", "social"}, "x.com": {"x", "social"}, "t.co": {"x", "social"},
	"twitter.com": {"x", "social"}, "linkedin.com": {"linkedin", "social"},
	"lnkd.in": {"linkedin", "social"}, "reddit.com": {"reddit", "social"},
	"pinterest.com": {"pinterest", "social"}, "bsky.app": {"bluesky", "social"},
	"discord.com": {"discord", "social"}, "producthunt.com": {"producthunt", "referral"},
	"news.ycombinator.com": {"hackernews", "referral"}, "github.com": {"github", "referral"},
}

var searchHost = regexp.MustCompile(`(?:^|\.)(google|yahoo|yandex)\.[a-z]{2,3}(?:\.[a-z]{2})?$`)

// sourceOf names what brought the person: what a campaign link says, else the
// site they came from, else nothing for someone who came directly.
func sourceOf(origin Origin) (source, medium string) {
	if source = cleanText(origin.Source); source != "" {
		return source, cleanText(origin.Medium)
	}
	host := cleanHost(origin.Referrer)
	if host == "" {
		return "", ""
	}
	// A subdomain, such as m.facebook.com, belongs to the site it is part of.
	for rest := host; rest != ""; {
		if known, ok := knownSites[rest]; ok {
			return known.source, known.medium
		}
		_, after, found := strings.Cut(rest, ".")
		if !found {
			break
		}
		rest = after
	}
	if match := searchHost.FindStringSubmatch(host); match != nil {
		return match[1], "organic"
	}
	return host, "referral"
}

func cleanText(value string) string {
	value = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, strings.ToLower(strings.TrimSpace(value)))
	return cut(value)
}

func cleanHost(value string) string {
	host := strings.TrimPrefix(cleanText(value), "www.")
	if strings.ContainsAny(host, "/:@? ") || !strings.Contains(host, ".") {
		return ""
	}
	return host
}

func cleanPath(value string) string {
	path, _, _ := strings.Cut(cleanText(value), "?")
	if !strings.HasPrefix(path, "/") {
		return ""
	}
	return path
}

var countryCode = regexp.MustCompile(`^[A-Z]{2}$`)

func cleanCountry(value string) string {
	// Cloudflare answers XX when it does not know.
	if value = strings.ToUpper(strings.TrimSpace(value)); value == "XX" || !countryCode.MatchString(value) {
		return ""
	}
	return value
}

func cut(value string) string {
	runes := []rune(value)
	if len(runes) > maxTextLength {
		return string(runes[:maxTextLength])
	}
	return value
}
