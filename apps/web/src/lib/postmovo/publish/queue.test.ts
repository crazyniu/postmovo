import { describe, expect, it } from 'vitest';
import { createdWith, newPostHref, postVideo, awaitsApproval, type Publication } from './queue.ts';

describe('Publish queue', () => {
	it('opens the composer at a free slot in the workspace time zone', () => {
		const slot = { accountId: 'yt', at: '2026-12-18T16:30:00Z' };
		const url = new URL(newPostHref(slot, 'Asia/Taipei'), 'https://app.test');

		expect(url.pathname).toBe('/');
		expect(Object.fromEntries(url.searchParams)).toEqual({
			date: '2026-12-19',
			time: '00:30',
			account_ids: 'yt'
		});
	});

	it('leaves the channel out of the composer link when none is chosen', () => {
		const url = new URL(
			newPostHref({ at: '2026-12-18T16:30:00Z', accountId: '' }, 'UTC'),
			'https://app.test'
		);

		expect(Object.fromEntries(url.searchParams)).toEqual({ date: '2026-12-18', time: '16:30' });
	});

	it('names the AI app only for posts created through MCP', () => {
		const metadata = { postmovo_created_with: 'Claude' };

		expect(createdWith({ creation_source: 'mcp', metadata })).toBe('Claude');
		expect(createdWith({ creation_source: 'web', metadata })).toBe('');
		expect(createdWith({ creation_source: 'mcp', metadata: { postmovo_created_with: 7 } })).toBe(
			''
		);
	});

	it('keeps drafts in Approvals until they are approved', () => {
		const waits = (review_state?: string) => awaitsApproval({ review_state });

		expect(waits('pending')).toBe(true);
		expect(waits('needs_review')).toBe(true);
		expect(waits('changes_requested')).toBe(true);
		expect(waits('approved')).toBe(false);
		expect(waits()).toBe(false);
	});

	it('finds a video on any destination, even without its poster frame', () => {
		const video = { id: 'video', mime_type: 'video/mp4', duration_ms: 42_000 };
		const image = { id: 'image', mime_type: 'image/png' };
		type Media = { id: string; mime_type: string };
		type Fixture = {
			media?: Media[];
			segments?: { media: Media[] }[];
			renditions?: { media: Media[] }[];
		};
		// SAFETY: the fixture fills only the media fields postVideo reads.
		const publication = (fields: Fixture) => fields as Publication;

		expect(postVideo(publication({ media: [image] }))).toBeUndefined();
		expect(postVideo(publication({ media: [image], renditions: [{ media: [video] }] }))?.id).toBe(
			'video'
		);
		expect(postVideo(publication({ segments: [{ media: [video] }] }))?.id).toBe('video');
	});
});
