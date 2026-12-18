import { describe, expect, it } from 'vitest';
import { optionalAreas, suggestedChannelPlatforms } from './shell.ts';

describe('PostMovo sidebar areas', () => {
	it('keeps limited areas in the admin box and moves released ones to the main list', () => {
		const { released, adminOnly } = optionalAreas(['studio', 'grow', 'sso']);
		expect(adminOnly.map((area) => area.href)).toEqual(['/studio', '/grow']);
		expect(released.map((area) => area.href)).toEqual([
			'/workflows',
			'/inbox/messages',
			'/analytics/links',
			'/media',
			'/themes'
		]);
	});

	it('suggests networks the workspace has not connected', () => {
		expect(suggestedChannelPlatforms(['x', 'linkedin'])).toEqual([
			'bluesky',
			'facebook',
			'instagram',
			'tiktok'
		]);
	});
});
