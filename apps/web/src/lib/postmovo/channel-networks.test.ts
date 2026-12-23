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
		expect(offeredNetworks(providers, ['extra_networks']).map((p) => p.platform)).toEqual([
			'youtube',
			'discord',
			'telegram',
			'mastodon'
		]);
	});

	test('opens the other networks, but never Slack and dev/null', () => {
		const offered = ['youtube', 'pixelfed', 'discord', 'telegram', 'mastodon', 'nostr'];
		for (const hidden of [[], undefined])
			expect(offeredNetworks(providers, hidden).map((p) => p.platform)).toEqual(offered);
	});
});
