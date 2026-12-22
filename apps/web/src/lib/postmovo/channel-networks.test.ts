import { describe, expect, test } from 'vitest';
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

describe('offeredNetworks', () => {
	test('limits customers to the networks Buffer offers, Discord and Telegram', () => {
		expect(offeredNetworks(providers, ['extra_networks'], false).map((p) => p.platform)).toEqual([
			'youtube',
			'discord',
			'telegram',
			'mastodon'
		]);
	});

	test('opens the other networks, but Slack and dev/null only to instance admins', () => {
		const customer = offeredNetworks(providers, [], false).map((p) => p.platform);
		expect(customer).toEqual(['youtube', 'pixelfed', 'discord', 'telegram', 'mastodon', 'nostr']);
		expect(offeredNetworks(providers, undefined, true)).toEqual(providers);
	});
});
