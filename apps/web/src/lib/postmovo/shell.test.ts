import { describe, expect, it } from 'vitest';
import {
	isHiddenAreaRoute,
	moreMenuEntry,
	optionalAreas,
	channelAreaOf,
	channelAreaPath,
	isRemovedRoute,
	postmovoNavigationPath,
	replacedRoutePath,
	suggestedChannelPlatforms
} from './shell.ts';

describe('PostMovo sidebar areas', () => {
	it('keeps limited areas in the admin box and moves released ones to the main list', () => {
		const { released, adminOnly } = optionalAreas(['studio', 'grow', 'sso']);
		expect(adminOnly.map((area) => area.href)).toEqual(['/prompts', '/grow']);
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
			'instagram',
			'facebook',
			'tiktok',
			'threads'
		]);
		expect(suggestedChannelPlatforms([], ['nostr', 'youtube', 'bluesky', 'discord'])).toEqual([
			'youtube',
			'bluesky',
			'discord'
		]);
	});

	it('recognises pages of hidden areas only', () => {
		expect(isHiddenAreaRoute('/voice-profiles', ['studio'])).toBe(true);
		expect(isHiddenAreaRoute('/inbox/messages', ['messages'])).toBe(true);
		expect(isHiddenAreaRoute('/inbox/engagement', ['messages'])).toBe(false);
		expect(isHiddenAreaRoute('/mediakit', ['media_library'])).toBe(false);
		expect(isHiddenAreaRoute('/prompts', [])).toBe(false);
	});

	it('knows the addresses of the removed Studio editors', () => {
		expect(isRemovedRoute('/video-editor/abc')).toBe(true);
		expect(isRemovedRoute('/studio')).toBe(true);
		expect(isRemovedRoute('/templates')).toBe(true);
		expect(isRemovedRoute('/record')).toBe(true);
		expect(isRemovedRoute('/recordings')).toBe(false);
		expect(isRemovedRoute('/prompts')).toBe(false);
	});
});

describe('postmovoNavigationPath', () => {
	it('sends customers to the Buffer pages instead of the upstream ones', () => {
		expect(postmovoNavigationPath('ideate', '/ideate', '/publications')).toBe('/create');
		expect(postmovoNavigationPath('communications', '/inbox', '/publications')).toBe('/community');
		expect(postmovoNavigationPath('analytics', '/analytics', '/publications')).toBe('/insights');
		expect(postmovoNavigationPath('publications', '/publications', '/calendar')).toBe('/calendar');
		expect(postmovoNavigationPath('studio', '/prompts', '/publications')).toBe('/prompts');
	});

	it("moves a customer off upstream's pages and leaves an admin on them", () => {
		expect(replacedRoutePath('/analytics', ['studio'])).toBe('/insights');
		expect(replacedRoutePath('/inbox/engagement', ['studio'])).toBe('/community');
		expect(replacedRoutePath('/ideate/', ['studio'])).toBe('/create');
		expect(replacedRoutePath('/analytics/links', ['studio'])).toBeNull();
		expect(replacedRoutePath('/inbox/notifications', ['studio'])).toBeNull();
		expect(replacedRoutePath('/analytics', [])).toBeNull();
	});

	it("keeps hidden areas out of the phone's More menu", () => {
		expect(moreMenuEntry('studio', '/prompts', ['studio'])).toBeNull();
		expect(moreMenuEntry('workflows', '/workflows', ['automations'])).toBeNull();
		expect(moreMenuEntry('ideate', '/ideate', ['studio'])?.href).toBe('/create');
		expect(moreMenuEntry('media', '/media', ['studio'])?.label?.()).toBe('Media library');
		expect(moreMenuEntry('studio', '/prompts', [])).toEqual({ href: '/prompts' });
	});
});

describe('channel pages', () => {
	it('knows which channel page is open and links each one to the channel', () => {
		expect(channelAreaOf('/calendar')).toBe('publish');
		expect(channelAreaOf('/publications')).toBe('publish');
		expect(channelAreaOf('/community')).toBe('community');
		expect(channelAreaOf('/insights')).toBe('insights');
		expect(channelAreaOf('/home')).toBeNull();
		expect(channelAreaPath('publish', 'yt 1', '/publications?tab=drafts')).toBe(
			'/publications?tab=drafts&channel=yt+1'
		);
		expect(channelAreaPath('insights', 'yt', '/calendar')).toBe('/insights?channel=yt');
	});
});
