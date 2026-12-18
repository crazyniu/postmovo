// PostMovo fork: the networks Buffer offers. Other networks belong to the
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
	'googlebusiness'
]);

export function offeredNetworks<P extends { platform: string }>(
	providers: readonly P[],
	hiddenAreas: readonly string[] | null | undefined
): P[] {
	if (!(hiddenAreas ?? []).includes('extra_networks')) return [...providers];
	return providers.filter((provider) => bufferNetworks.has(provider.platform));
}
