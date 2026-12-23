import { expect, test } from 'vitest';
import { offeredNetworks } from './channel-networks.ts';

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

test('offers every network but Slack and dev/null', () => {
	expect(offeredNetworks(providers).map((provider) => provider.platform)).toEqual([
		'youtube',
		'pixelfed',
		'discord',
		'telegram',
		'mastodon',
		'nostr'
	]);
});
