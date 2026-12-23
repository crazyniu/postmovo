package providerlimits

// PostMovo fork: limits of Tumblr, Twitch, Kick, Dribbble and Whop, checked
// 2026-12-22 against each network's API reference.
const (
	// TumblrBlockTextLimit is counted in code points, and a post holds up to
	// 1,000 blocks: github.com/tumblr/docs/blob/master/npf-spec.md.
	// TumblrTextLimit is PostMovo's own bound well below that.
	TumblrBlockTextLimit = 4096
	TumblrTextLimit      = 50000
	TumblrMaxImages      = 30
	// TwitchTextLimit: dev.twitch.tv/docs/api/reference/#send-chat-message.
	TwitchTextLimit = 500
	// KickTextLimit and KickTextBytes: api.kick.com/swagger/doc.json, POST
	// /public/v1/chat.
	KickTextLimit = 500
	KickTextBytes = 2048
	// Dribbble: developer.dribbble.com/v2/shots/. The description has no
	// documented limit; this is PostMovo's own bound.
	// DribbbleMaxTitle isn't documented; the API answers "is too long (maximum
	// is 64 characters)". Checked 2026-12-23.
	DribbbleMaxTitle      = 64
	DribbbleMaxTags       = 12
	DribbbleMaxImageBytes = 8 * 1024 * 1024
	DribbbleTextLimit     = 10000
	// WhopTextLimit is PostMovo's own bound; docs.whop.com names none for
	// forum posts.
	WhopTextLimit = 20000
	WhopMaxImages = 10
)
