import { expect, test } from 'vitest';
import { offeredNetworks, popularFirst } from './channel-networks.ts';

const providers = [
	{ platform: 'youtube' },
	{ platform: 'pixelfed' },
	{ platform: 'discord' },
	{ platform: 'telegram' },
	{ platform: 'mastodon' },
	{ platform: 'nostr' },
	{ platform: 'slack' },
	{ platform: 'devnull' }
];

test('offers every network but dev/null', () => {
	expect(offeredNetworks(providers).map((provider) => provider.platform)).toEqual([
		'youtube',
		'pixelfed',
		'discord',
		'telegram',
		'mastodon',
		'nostr',
		'slack'
	]);
});

test('leads with the best known networks and keeps the order of the others', () => {
	expect(
		popularFirst([
			{ platform: 'nostr' },
			{ platform: 'youtube' },
			{ platform: 'lemmy' },
			{ platform: 'instagram' }
		]).map((provider) => provider.platform)
	).toEqual(['instagram', 'youtube', 'nostr', 'lemmy']);
});
