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
	'slack',
	'pixelfed',
	'peertube',
	'lemmy',
	'piefed',
	'wordpress',
	'devto',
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

// dev/null publishes nowhere, so the app doesn't offer it.
export function offeredNetworks<P extends { platform: string }>(providers: readonly P[]): P[] {
	return providers.filter((provider) => provider.platform !== 'devnull');
}

/** The networks most people post to, best known first. */
const popularNetworks: readonly string[] = [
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
	'slack',
	'wordpress',
	'tumblr',
	'twitch'
];

/** Where a network stands among the offered ones; an unknown one comes last. */
export function networkPlace(platform: string): number {
	const index = networks.indexOf(platform);
	return index < 0 ? networks.length : index;
}

/** The well-known networks lead; the rest keep their order. */
export function popularFirst<P extends { platform: string }>(providers: readonly P[]): P[] {
	const place = ({ platform }: P) => {
		const index = popularNetworks.indexOf(platform);
		return index < 0 ? popularNetworks.length : index;
	};
	return [...providers].sort((left, right) => place(left) - place(right));
}
