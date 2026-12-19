import { describe, expect, it } from 'vitest';
import { hasFirstComment, videoFormat, videoPrivacy } from './post-details.ts';

describe('Publish card details', () => {
	it('names a YouTube video Short or Video, and nothing elsewhere', () => {
		const youtube = {
			platform: 'youtube',
			profile: 'long_video',
			output_profile: '',
			settings: {}
		};
		expect(videoFormat({ ...youtube, profile: 'short_video' }, true)).toBe('short');
		expect(videoFormat({ ...youtube, output_profile: 'youtube.short' }, true)).toBe('short');
		expect(videoFormat(youtube, true)).toBe('video');
		expect(videoFormat(youtube, false)).toBeNull();
		expect(videoFormat({ ...youtube, platform: 'bluesky' }, true)).toBeNull();
	});

	it('reads privacy and the first comment from the destination settings', () => {
		const rendition = (settings: Record<string, string>) => ({
			platform: 'youtube',
			profile: 'short_video',
			output_profile: '',
			settings
		});
		expect(videoPrivacy(rendition({ privacy: 'unlisted' }))).toBe('unlisted');
		expect(videoPrivacy(rendition({ privacy: 'friends' }))).toBeNull();
		expect(hasFirstComment(rendition({ first_comment: '  ' }))).toBe(false);
		expect(hasFirstComment(rendition({ first_comment: 'Play free' }))).toBe(true);
	});
});
