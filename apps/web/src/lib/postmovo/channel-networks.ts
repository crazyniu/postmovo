// PostMovo fork: the networks Buffer offers first, then the further ones.
const networks = [
	'youtube',
	'x',
	'bluesky',
	'linkedin',
	'facebook',
	'instagram',
	'tiktok',
	'threads',
	'pinterest',
	'mastodon',
	'googlebusiness',
	'discord',
	'telegram',
	'pixelfed',
	'peertube',
	'lemmy',
	'piefed',
	'wordpress',
	'devto',
	'hashnode',
	'nostr',
	'listmonk',
	'whop',
	'tumblr',
	'twitch',
	'kick',
	'dribbble'
];

/** How many networks PostMovo offers, for copy that names the number. */
export const offeredNetworkCount = networks.length;

// Slack takes a bot token only from an instance admin, through the API, and
// dev/null publishes nowhere, so the app offers neither.
const unofferedNetworks = new Set(['slack', 'devnull']);

export function offeredNetworks<P extends { platform: string }>(providers: readonly P[]): P[] {
	return providers.filter((provider) => !unofferedNetworks.has(provider.platform));
}

/** The networks most people post to, best known first. */
export const popularNetworks: readonly string[] = [
	'instagram',
	'facebook',
	'tiktok',
	'youtube',
	'x',
	'linkedin',
	'threads',
	'pinterest',
	'bluesky',
	'mastodon',
	'discord',
	'telegram',
	'wordpress',
	'tumblr',
	'twitch'
];

/** The well-known networks lead; the rest keep their order. */
export function popularFirst<P extends { platform: string }>(providers: readonly P[]): P[] {
	const place = ({ platform }: P) => {
		const index = popularNetworks.indexOf(platform);
		return index < 0 ? popularNetworks.length : index;
	};
	return [...providers].sort((left, right) => place(left) - place(right));
}
