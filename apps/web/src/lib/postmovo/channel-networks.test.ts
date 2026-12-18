import { describe, expect, test } from 'vitest';
import { offeredNetworks } from './channel-networks.ts';

const providers = [{ platform: 'youtube' }, { platform: 'discord' }, { platform: 'mastodon' }];

describe('offeredNetworks', () => {
	test('limits customers to the networks Buffer offers', () => {
		expect(offeredNetworks(providers, ['extra_networks']).map((p) => p.platform)).toEqual([
			'youtube',
			'mastodon'
		]);
	});

	test('keeps every network when the area is shown', () => {
		expect(offeredNetworks(providers, [])).toHaveLength(3);
		expect(offeredNetworks(providers, undefined)).toHaveLength(3);
	});
});
