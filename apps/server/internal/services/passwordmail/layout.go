package passwordmail

import (
	"html"
	"regexp"
	"strings"

	"github.com/openpost/backend/internal/wording"
)

// The colours of the PostMovo logo and website on a light page.
const (
	mailFont      = `font-family:-apple-system,BlinkMacSystemFont,'Segoe UI',Roboto,Helvetica,Arial,sans-serif`
	mailCanvas    = "#f3f0fc"
	mailInk       = "#15101f"
	mailQuiet     = "#675f7a"
	mailLine      = "#e4dcf8"
	mailAccent    = "#612bd3"
	mailAccentInk = "#ffffff"
)

var webAddressPattern = regexp.MustCompile(`https?://\S+`)

// mailPage puts the parts of a message under PostMovo's logo. It uses tables and
// inline styles because mail clients drop style sheets. The name stays text, so the
// heading is complete while a client still blocks the logo's picture.
func mailPage(words wording.Words, appURL, preview string, parts ...string) string {
	appURL = strings.TrimRight(strings.TrimSpace(appURL), "/")
	logo, footer := "", "PostMovo"
	// Clients drop the page's own direction and language, so the table repeats the first.
	direction, afterLogo := "ltr", "right"
	if words.RightToLeft() {
		direction, afterLogo = "rtl", "left"
	}
	if appURL != "" {
		logo = `<td style="padding-` + afterLogo + `:10px"><img src="` + html.EscapeString(appURL+"/assets/brand/postmovo-mark.png?v=2") +
			`" width="36" height="36" alt="" style="display:block;border:0"></td>`
		footer = `<a href="` + html.EscapeString(appURL) + `" style="color:` + mailQuiet + `;text-decoration:none">` +
			html.EscapeString(strings.TrimPrefix(strings.TrimPrefix(appURL, "https://"), "http://")) + `</a>`
	}
	return `<!doctype html><html lang="` + words.Language() + `" dir="` + direction + `"><head><meta charset="utf-8">` +
		`<meta name="viewport" content="width=device-width,initial-scale=1"><meta name="color-scheme" content="light"></head>` +
		`<body style="margin:0;padding:0;background:` + mailCanvas + `">` +
		`<div style="display:none;max-height:0;overflow:hidden">` + html.EscapeString(preview) + `</div>` +
		`<table role="presentation" dir="` + direction + `" width="100%" cellpadding="0" cellspacing="0" style="background:` + mailCanvas + `"><tr><td align="center" style="padding:36px 16px">` +
		`<table role="presentation" width="100%" cellpadding="0" cellspacing="0" style="max-width:520px;` + mailFont + `;color:` + mailInk + `">` +
		`<tr><td style="padding:0 4px 20px"><table role="presentation" cellpadding="0" cellspacing="0"><tr>` + logo +
		`<td style="font-size:21px;line-height:36px;font-weight:700;letter-spacing:-0.02em">Post<span style="color:` + mailAccent + `">Movo</span></td>` +
		`</tr></table></td></tr>` +
		`<tr><td style="padding:36px 32px 28px;background:#ffffff;border:1px solid ` + mailLine + `;border-top:4px solid ` + mailAccent +
		`;border-radius:14px;font-size:16px;line-height:1.55">` +
		strings.Join(parts, "") +
		`</td></tr>` +
		`<tr><td align="center" style="padding:20px 4px 0;font-size:13px;color:` + mailQuiet + `">` + footer + `</td></tr>` +
		`</table></td></tr></table></body></html>`
}

func mailHeading(text string) string {
	return `<h1 style="margin:0 0 14px;font-size:24px;line-height:1.3;letter-spacing:-0.01em">` + html.EscapeString(text) + `</h1>`
}

// mailText keeps the paragraphs and lines of the text. A link into the app, such as
// those of the daily digest, reads "Open"; every other address stays visible.
func mailText(words wording.Words, text, appOrigin string) string {
	var result strings.Builder
	for _, paragraph := range strings.Split(strings.TrimSpace(text), "\n\n") {
		body := strings.ReplaceAll(html.EscapeString(strings.TrimSpace(paragraph)), "\n", "<br>")
		if appOrigin != "" {
			body = webAddressPattern.ReplaceAllStringFunc(body, func(address string) string {
				address, rest, cut := strings.Cut(address, "<br>")
				if cut {
					rest = "<br>" + rest
				}
				if !strings.HasPrefix(address, html.EscapeString(appOrigin)+"/") {
					return address + rest
				}
				return `<a href="` + address + `" style="color:` + mailAccent + `;font-weight:600">` + html.EscapeString(words.Say("postmovo_mail_open")) + `</a>` + rest
			})
		}
		result.WriteString(`<p style="margin:0 0 16px">` + body + `</p>`)
	}
	return result.String()
}

func mailNote(text string) string {
	return `<p style="margin:0 0 8px;font-size:14px;color:` + mailQuiet + `">` + html.EscapeString(text) + `</p>`
}

func mailButton(label, link string) string {
	return `<table role="presentation" cellpadding="0" cellspacing="0" style="margin:24px 0"><tr><td style="border-radius:10px;background:` + mailAccent + `">` +
		`<a href="` + html.EscapeString(link) + `" style="display:inline-block;padding:13px 24px;color:` + mailAccentInk +
		`;font-weight:600;text-decoration:none">` + html.EscapeString(label) + `</a></td></tr></table>`
}

func mailCode(code string) string {
	return `<p style="margin:22px 0;padding:18px 12px;border-radius:12px;background:` + mailCanvas + `;color:` + mailAccent +
		`;font-size:34px;line-height:1.2;font-weight:700;letter-spacing:0.22em;text-align:center">` + html.EscapeString(code) + `</p>`
}
