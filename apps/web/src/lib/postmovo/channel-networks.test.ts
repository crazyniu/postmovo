import { describe, expect, test } from 'vitest';
import { offeredNetworks } from './channel-networks.ts';

const providers = [
	{ platform: 'youtube' },
	{ platform: 'pixelfed' },
	{ platform: 'discord' },
	{ platform: 'telegram' },
	{ platform: 'mastodon' }
];

describe('offeredNetworks', () => {
	test('limits customers to the networks Buffer offers, Discord and Telegram', () => {
		expect(offeredNetworks(providers, ['extra_networks']).map((p) => p.platform)).toEqual([
			'youtube',
			'discord',
			'telegram',
			'mastodon'
		]);
	});

	test('keeps every network when the area is shown', () => {
		expect(offeredNetworks(providers, [])).toHaveLength(5);
		expect(offeredNetworks(providers, undefined)).toHaveLength(5);
	});
});
