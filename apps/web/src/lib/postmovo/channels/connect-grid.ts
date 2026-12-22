import { m } from '#lib/paraglide/messages.js';

// Which kinds of account each network connects, shown under its name in the
// connect grid so people know before they sign in.
const accountKinds = new Map<string, () => string>([
	['instagram', () => m.postmovo_connect_kind_instagram()],
	['facebook', () => m.postmovo_connect_kind_page()],
	['tiktok', () => m.postmovo_connect_kind_tiktok()],
	['youtube', () => m.accounts_fediverse_channel()],
	['threads', () => m.common_profile()],
	['bluesky', () => m.common_profile()],
	['x', () => m.common_profile()],
	['linkedin', () => m.postmovo_connect_kind_linkedin()],
	['pinterest', () => m.postmovo_connect_kind_pinterest()],
	['mastodon', () => m.postmovo_connect_kind_mastodon()],
	['googlebusiness', () => m.postmovo_connect_kind_google_business()],
	['discord', () => m.postmovo_connect_kind_discord()],
	['telegram', () => m.postmovo_connect_kind_telegram()],
	['pixelfed', () => m.postmovo_connect_kind_pixelfed()],
	['peertube', () => m.postmovo_connect_kind_peertube()],
	['lemmy', () => m.postmovo_connect_kind_communities()],
	['piefed', () => m.postmovo_connect_kind_communities()],
	['wordpress', () => m.postmovo_connect_kind_wordpress()],
	['devto', () => m.postmovo_connect_kind_articles()],
	['hashnode', () => m.postmovo_connect_kind_articles()],
	['nostr', () => m.common_profile()],
	['listmonk', () => m.postmovo_connect_kind_listmonk()],
	['whop', () => m.postmovo_connect_kind_whop()],
	['tumblr', () => m.postmovo_connect_kind_tumblr()],
	['twitch', () => m.postmovo_connect_kind_chat()],
	['kick', () => m.postmovo_connect_kind_chat()],
	['dribbble', () => m.postmovo_connect_kind_dribbble()]
]);

export function networkAccountKinds(platform: string): string {
	return accountKinds.get(platform)?.() ?? '';
}

// Networks that connect only one kind of account, so a connected channel can
// say what it is even when the network reports nothing more.
const onlyKind = new Map<string, () => string>([
	['facebook', () => m.postmovo_connect_kind_page()],
	['youtube', () => m.accounts_fediverse_channel()]
]);

export function connectedAccountKind(platform: string): string {
	return onlyKind.get(platform)?.() ?? '';
}
