// PostMovo fork: the networks Buffer offers, plus Discord and Telegram, which
// PostMovo's peers (Postiz, Zernio) offer and need no platform review. Other
// networks belong to the
// `extra_networks` area, which OPENPOST_ADMIN_ONLY_FEATURES can limit to the
// instance admin.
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

/** How many networks PostMovo offers, for copy that names the number. */
export const offeredNetworkCount = bufferNetworks.size;

export function offeredNetworks<P extends { platform: string }>(
	providers: readonly P[],
	hiddenAreas: readonly string[] | null | undefined
): P[] {
	if (!(hiddenAreas ?? []).includes('extra_networks')) return [...providers];
	return providers.filter((provider) => bufferNetworks.has(provider.platform));
}
