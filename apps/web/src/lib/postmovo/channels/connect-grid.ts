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
	['googlebusiness', () => m.postmovo_connect_kind_google_business()]
]);

export function networkAccountKinds(platform: string): string {
	return accountKinds.get(platform)?.() ?? '';
}
