import { describe, expect, it } from 'vitest';
import { matchingChannels } from './channel-search.ts';

const channels = [
	{ name: '@littlejoy_games', platform: 'tiktok' },
	{ name: 'Littlejoy Games', platform: 'youtube' },
	{ name: '@maker', platform: 'threads' }
];
const fields = (channel: (typeof channels)[number]) => [channel.name, channel.platform];

describe('matchingChannels', () => {
	it('keeps every channel for an empty search', () => {
		expect(matchingChannels(channels, '  ', fields)).toEqual(channels);
	});
	it('matches every word against the name and network, ignoring case', () => {
		expect(matchingChannels(channels, 'LITTLEJOY youtube', fields)).toEqual([channels[1]]);
		expect(matchingChannels(channels, 'threads', fields)).toEqual([channels[2]]);
		expect(matchingChannels(channels, 'nobody', fields)).toEqual([]);
	});
});
