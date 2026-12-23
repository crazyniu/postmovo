import { describe, expect, it } from 'vitest';
import {
	isHiddenAreaRoute,
	moreMenuShown,
	channelAreaOf,
	channelAreaPath,
	releasedAreas,
	removedRoutePath,
	suggestedChannelPlatforms
} from './shell.ts';

describe('PostMovo sidebar areas', () => {
	it('lists only the released areas', () => {
		expect(releasedAreas(['organization_settings']).map((area) => area.href)).toEqual([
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
		expect(isHiddenAreaRoute('/analytics/links/clicks', ['links'])).toBe(true);
		expect(isHiddenAreaRoute('/analytics', ['links'])).toBe(false);
		expect(isHiddenAreaRoute('/mediakit', ['media_library'])).toBe(false);
		expect(isHiddenAreaRoute('/media', [])).toBe(false);
	});

	it('sends the addresses of removed pages to one that exists', () => {
		expect(removedRoutePath('/video-editor/abc')).toBe('/publications');
		expect(removedRoutePath('/studio')).toBe('/publications');
		expect(removedRoutePath('/templates')).toBe('/publications');
		expect(removedRoutePath('/record')).toBe('/publications');
		expect(removedRoutePath('/recordings')).toBeNull();
		expect(removedRoutePath('/prompts')).toBe('/publications');
		expect(removedRoutePath('/workflows/reposts')).toBe('/publications');
		expect(removedRoutePath('/automations')).toBe('/publications');
		expect(removedRoutePath('/grow')).toBe('/publications');
		expect(removedRoutePath('/themes')).toBe('/settings?tab=preferences');
		expect(removedRoutePath('/themes/custom')).toBe('/settings?tab=preferences');
	});

	it("sends upstream's pages to the ones that replaced them", () => {
		expect(removedRoutePath('/ideate/')).toBe('/create');
		expect(removedRoutePath('/inbox')).toBe('/community');
		expect(removedRoutePath('/inbox/engagement', '?item=comment-1')).toBe('/community');
		expect(removedRoutePath('/analytics')).toBe('/insights');
	});

	it("keeps a network's sign-in result on the way from the old Accounts page", () => {
		expect(removedRoutePath('/accounts')).toBe('/settings?tab=channels');
		expect(removedRoutePath('/accounts', '?oauth_status=failed&workspace_id=ws-1')).toBe(
			'/settings?tab=channels&oauth_status=failed&workspace_id=ws-1'
		);
	});
});

describe("the phone's More menu", () => {
	it('keeps hidden areas out and shows the rest', () => {
		expect(moreMenuShown('links', ['links'])).toBe(false);
		expect(moreMenuShown('media', ['links'])).toBe(true);
		expect(moreMenuShown('settings', ['links'])).toBe(true);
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
