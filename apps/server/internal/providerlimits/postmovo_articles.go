package providerlimits

// PostMovo fork: limits of the article networks and Nostr, checked 2026-12-22.
const (
	// ArticleTextLimit is PostMovo's own bound. WordPress, DEV and listmonk
	// document none.
	ArticleTextLimit = 100000
	// DevToMaxTags: developers.forem.com/api/v1, "Publish article".
	DevToMaxTags = 4
	// NostrTextLimit keeps a note under the 64 KB message size the public
	// relays announce, also in scripts with three bytes per character.
	NostrTextLimit = 15000
)
