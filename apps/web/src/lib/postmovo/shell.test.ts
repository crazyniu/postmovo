import { describe, expect, it } from 'vitest';
import {
	isHiddenAreaRoute,
	moreMenuEntry,
	channelAreaOf,
	channelAreaPath,
	postmovoNavigationPath,
	releasedAreas,
	removedRoutePath,
	replacedRoutePath,
	suggestedChannelPlatforms
} from './shell.ts';

describe('PostMovo sidebar areas', () => {
	it('lists only the released areas', () => {
		expect(releasedAreas(['studio', 'sso']).map((area) => area.href)).toEqual([
			'/analytics/links',
			'/media'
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
		expect(isHiddenAreaRoute('/analytics/links/clicks', ['links'])).toBe(true);
		expect(isHiddenAreaRoute('/analytics', ['links'])).toBe(false);
		expect(isHiddenAreaRoute('/mediakit', ['media_library'])).toBe(false);
		expect(isHiddenAreaRoute('/prompts', [])).toBe(false);
	});

	it('sends the addresses of removed pages to one that exists', () => {
		expect(removedRoutePath('/video-editor/abc')).toBe('/publications');
		expect(removedRoutePath('/studio')).toBe('/publications');
		expect(removedRoutePath('/templates')).toBe('/publications');
		expect(removedRoutePath('/record')).toBe('/publications');
		expect(removedRoutePath('/recordings')).toBeNull();
		expect(removedRoutePath('/prompts')).toBeNull();
		expect(removedRoutePath('/workflows/reposts')).toBe('/publications');
		expect(removedRoutePath('/automations')).toBe('/publications');
		expect(removedRoutePath('/grow')).toBe('/publications');
		expect(removedRoutePath('/inbox/messages')).toBe('/community');
		expect(removedRoutePath('/inbox/engagement')).toBeNull();
		expect(removedRoutePath('/themes')).toBe('/settings?tab=preferences');
		expect(removedRoutePath('/themes/custom')).toBe('/settings?tab=preferences');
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
		expect(moreMenuEntry('links', '/analytics/links', ['links'])).toBeNull();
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
