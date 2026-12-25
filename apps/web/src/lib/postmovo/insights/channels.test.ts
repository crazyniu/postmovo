import { describe, expect, it } from 'vitest';
import { channelTotals, withoutPermission } from './channels.ts';

const none: string[] = [];
const account = (id: string, followers?: number, delta?: number) => {
	const metrics: Record<string, number> = {};
	if (followers !== undefined) metrics.followers = followers;
	const channel = {
		id,
		platform: 'x',
		metrics,
		missing_account_scopes: none,
		missing_content_scopes: none
	};
	return delta === undefined ? channel : { ...channel, follower_delta: delta };
};

describe('channels in Analytics', () => {
	it('measures growth from where the period started, and leaves it out when unknown', () => {
		const rows = channelTotals(
			[account('small', 110, 10), account('new', 5, 5), account('silent'), account('hidden', 900)],
			[{ account_id: 'silent', published: 3 }],
			['small', 'new', 'silent']
		);
		expect(rows.map(({ id, growth, posts }) => [id, growth, posts])).toEqual([
			['small', 10, 0],
			['new', undefined, 0],
			['silent', undefined, 3]
		]);
	});

	it('names channels that lack one of the analytics permissions', () => {
		const refused = { ...account('refused'), missing_content_scopes: ['video.list'] };
		expect(withoutPermission([account('fine'), refused])).toEqual([refused]);
	});
});
