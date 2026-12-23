// PostMovo fork: the networks Buffer offers, plus Discord and Telegram. The
// others belong to the `extra_networks` area, which every customer sees unless
// OPENPOST_ADMIN_ONLY_FEATURES limits it to the instance admin.
const bufferNetworks = new Set([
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
	'telegram'
]);

// Slack takes a bot token only from an instance admin and dev/null publishes
// nowhere, so customers never see either.
const adminNetworks = new Set(['slack', 'devnull']);

// Open to every customer beside Buffer's networks. Twitch joins the count once
// PostMovo's app there is registered.
const furtherNetworks = [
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
	'kick',
	'dribbble'
];

/** How many networks PostMovo offers, for copy that names the number. */
export const offeredNetworkCount = bufferNetworks.size + furtherNetworks.length;

export function offeredNetworks<P extends { platform: string }>(
	providers: readonly P[],
	hiddenAreas: readonly string[] | null | undefined,
	instanceAdmin: boolean
): P[] {
	if ((hiddenAreas ?? []).includes('extra_networks'))
		return providers.filter((provider) => bufferNetworks.has(provider.platform));
	return providers.filter((provider) => instanceAdmin || !adminNetworks.has(provider.platform));
}
