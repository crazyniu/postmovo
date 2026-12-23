import { describe, expect, it } from 'vitest';
import { postCover } from './post-cover.ts';

const picture = { id: 'picture', mime_type: 'image/png' };
const clip = { id: 'clip', mime_type: 'video/mp4' };
const framed = { ...clip, poster_thumbnail_url: '/media/clip/poster' };

describe('postCover', () => {
	it('shows the first picture, or the frame of a video', () => {
		expect(postCover({ media: [picture] })).toEqual({ mediaId: 'picture' });
		expect(postCover({ media: [framed, picture] })).toEqual({ url: '/media/clip/poster' });
		// Before its frame exists a video leaves the place to the next picture.
		expect(postCover({ media: [clip, picture] })).toEqual({ mediaId: 'picture' });
	});

	it('has none for a post of words alone', () => {
		expect(postCover({ media: [], segments: [{ media: null }], renditions: [] })).toBeUndefined();
		expect(postCover({ media: [clip] })).toBeUndefined();
	});

	it('puts the cover chosen for a channel first', () => {
		const youtube = { media: [framed], settings: { thumbnail_media_id: 'chosen' } };
		expect(postCover({ media: [framed], renditions: [youtube] })).toEqual({ mediaId: 'chosen' });
		const instagram = { settings: { cover_media_id: 'https://example.com/cover.png' } };
		expect(postCover({ media: [framed], renditions: [instagram] })).toEqual({
			url: 'https://example.com/cover.png'
		});
	});

	it('shows what the given channels send before the post itself', () => {
		const card = { segments: [{ output_media: [{ id: 'card', mime_type: 'image/png' }] }] };
		const own = { media: [{ id: 'own', mime_type: 'image/jpeg' }] };
		const both = { media: [picture], renditions: [card, own] };
		expect(postCover(both, [card])).toEqual({ mediaId: 'card' });
		expect(postCover(both, [own])).toEqual({ mediaId: 'own' });
	});
});
