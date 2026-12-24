import { describe, expect, it } from 'vitest';
import { connectionArrivalHref, readConnectionArrival } from './connection-arrival.ts';

const at = (href: string) => new URL(href, 'https://app.example.com');

describe('connection arrival', () => {
	it('brings a first channel to Home and later ones to the channel list', () => {
		expect(connectionArrivalHref('ws 1', ['a'], true)).toBe(
			'/home?workspace_id=ws+1&new_channels=a'
		);
		expect(connectionArrivalHref('ws', ['a', 'b'], false)).toBe(
			'/settings?tab=channels&workspace_id=ws&new_channels=a%2Cb'
		);
	});

	it('reads its own addresses back and leaves the rest of them', () => {
		expect(readConnectionArrival(at(connectionArrivalHref('ws', ['a', 'b'], false)))).toEqual({
			workspaceId: 'ws',
			channelIds: ['a', 'b'],
			cleanHref: '/settings?tab=channels'
		});
		expect(readConnectionArrival(at(connectionArrivalHref('ws', ['a'], true)))?.cleanHref).toBe(
			'/home'
		);
	});

	it('ignores addresses without a new channel', () => {
		expect(readConnectionArrival(at('/home?workspace_id=ws'))).toBeNull();
		expect(readConnectionArrival(at('/settings?tab=channels&new_channels='))).toBeNull();
	});
});
