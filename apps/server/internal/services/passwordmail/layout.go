package passwordmail

import (
	"html"
	"strings"
)

const (
	mailFont      = `font-family:-apple-system,BlinkMacSystemFont,'Segoe UI',Roboto,Helvetica,Arial,sans-serif`
	mailInk       = "#1c1917"
	mailQuiet     = "#6b6560"
	mailAccent    = "#c2410c"
	mailAccentInk = "#ffffff"
)

// mailPage puts the parts of a message under PostMovo's name. It uses tables and
// inline styles because mail clients drop style sheets, and no images because
// many clients block them until the reader allows them.
func mailPage(parts ...string) string {
	return `<!doctype html><html lang="en"><head><meta charset="utf-8">` +
		`<meta name="viewport" content="width=device-width,initial-scale=1"></head>` +
		`<body style="margin:0;padding:0;background:#f5f4f2">` +
		`<table role="presentation" width="100%" cellpadding="0" cellspacing="0" style="background:#f5f4f2"><tr><td align="center" style="padding:32px 16px">` +
		`<table role="presentation" width="100%" cellpadding="0" cellspacing="0" style="max-width:480px;background:#ffffff;border-radius:12px"><tr>` +
		`<td style="padding:32px 28px;` + mailFont + `;font-size:15px;line-height:1.55;color:` + mailInk + `">` +
		`<p style="margin:0 0 24px;font-size:18px;font-weight:700">Post<span style="color:` + mailAccent + `">Movo</span></p>` +
		strings.Join(parts, "") +
		`</td></tr></table></td></tr></table></body></html>`
}

func mailHeading(text string) string {
	return `<h1 style="margin:0 0 12px;font-size:20px;line-height:1.35">` + html.EscapeString(text) + `</h1>`
}

func mailText(text string) string {
	return `<p style="margin:0 0 16px">` + html.EscapeString(text) + `</p>`
}

func mailNote(text string) string {
	return `<p style="margin:0 0 8px;font-size:13px;color:` + mailQuiet + `">` + html.EscapeString(text) + `</p>`
}

func mailButton(label, link string) string {
	return `<p style="margin:24px 0"><a href="` + html.EscapeString(link) + `" style="display:inline-block;padding:12px 20px;` +
		`border-radius:8px;background:` + mailAccent + `;color:` + mailAccentInk + `;font-weight:600;text-decoration:none">` +
		html.EscapeString(label) + `</a></p>`
}

func mailCode(code string) string {
	return `<p style="margin:20px 0;font-size:32px;font-weight:700;letter-spacing:0.2em">` + html.EscapeString(code) + `</p>`
}
