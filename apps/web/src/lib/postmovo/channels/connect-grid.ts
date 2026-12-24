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
	['slack', () => m.accounts_fediverse_channel()],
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

const reportedKinds = new Map<string, () => string>([
	['person', () => m.common_profile()],
	['organization', () => m.postmovo_connect_kind_page()],
	['page', () => m.postmovo_connect_kind_page()],
	['business', () => m.postmovo_channel_kind_professional()],
	['creator', () => m.postmovo_channel_kind_professional()],
	['professional', () => m.postmovo_channel_kind_professional()],
	['bot', () => m.postmovo_channel_kind_bot()]
]);

// Networks that connect only one kind of account, so a connected channel can
// say what it is even when the network reports nothing more.
const onlyKind = new Map<string, () => string>([
	['facebook', () => m.postmovo_connect_kind_page()],
	['youtube', () => m.accounts_fediverse_channel()]
]);

/** What a connected channel is, in the reader's language; empty when unknown. */
export function connectedAccountKind(channel: { platform: string; account_kind?: string }): string {
	return (
		reportedKinds.get(channel.account_kind ?? '')?.() ?? onlyKind.get(channel.platform)?.() ?? ''
	);
}
