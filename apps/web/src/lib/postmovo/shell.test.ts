import { describe, expect, it } from 'vitest';
import {
	isHiddenAreaRoute,
	optionalAreas,
	postmovoNavigationPath,
	suggestedChannelPlatforms
} from './shell.ts';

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
		const connectable = ['x', 'linkedin', 'bluesky', 'facebook', 'instagram', 'tiktok', 'threads'];
		expect(suggestedChannelPlatforms(['x', 'linkedin'], connectable)).toEqual([
			'bluesky',
			'facebook',
			'instagram',
			'tiktok'
		]);
		expect(suggestedChannelPlatforms([], ['youtube', 'bluesky', 'discord'])).toEqual(['bluesky']);
	});

	it('recognises pages of hidden areas only', () => {
		expect(isHiddenAreaRoute('/video-editor/abc', ['studio'])).toBe(true);
		expect(isHiddenAreaRoute('/inbox/messages', ['messages'])).toBe(true);
		expect(isHiddenAreaRoute('/inbox/engagement', ['messages'])).toBe(false);
		expect(isHiddenAreaRoute('/mediakit', ['media_library'])).toBe(false);
		expect(isHiddenAreaRoute('/studio', [])).toBe(false);
	});
});

describe('postmovoNavigationPath', () => {
	it('sends customers to the Buffer pages instead of the upstream ones', () => {
		expect(postmovoNavigationPath('ideate', '/ideate', '/publications')).toBe('/create');
		expect(postmovoNavigationPath('communications', '/inbox', '/publications')).toBe('/community');
		expect(postmovoNavigationPath('analytics', '/analytics', '/publications')).toBe('/insights');
		expect(postmovoNavigationPath('publications', '/publications', '/calendar')).toBe('/calendar');
		expect(postmovoNavigationPath('studio', '/studio', '/publications')).toBe('/studio');
	});
});
