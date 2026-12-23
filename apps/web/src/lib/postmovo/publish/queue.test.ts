import { describe, expect, it } from 'vitest';
import {
	createdWith,
	freeTimesOf,
	newPostHref,
	postVideo,
	awaitsApproval,
	publishTabFromURL,
	queueDays,
	type Publication,
	type QueueSlot
} from './queue.ts';

type FixtureRendition = {
	id: string;
	status: string;
	social_account_id: string;
	schedule_override?: string;
};

function post(
	id: string,
	scheduledAt: string,
	renditions: (Partial<FixtureRendition> & { social_account_id: string })[]
) {
	return {
		id,
		scheduled_at: scheduledAt,
		renditions: renditions.map(
			(rendition, index): FixtureRendition => ({
				id: `${id}-r${index}`,
				status: 'scheduled',
				...rendition
			})
		)
	};
}

describe('Publish queue', () => {
	it('groups queued posts and free slots by day in the workspace time zone', () => {
		const days = queueDays({
			timeZone: 'Asia/Taipei',
			publications: [
				post('p1', '2026-12-18T09:00:00Z', [
					{ social_account_id: 'yt' },
					// Instagram goes out the next morning on its own schedule.
					{ social_account_id: 'ig', schedule_override: '2026-12-19T01:00:00Z' },
					{ social_account_id: 'x', status: 'published' }
				])
			],
			slots: [
				{ social_account_id: 'yt', at: '2026-12-18T10:07:00Z' },
				// 16:00 UTC is already the next day in Taipei.
				{ social_account_id: 'ig', at: '2026-12-18T16:00:00Z' }
			]
		});

		expect(days.map((day) => day.day)).toEqual(['2026-12-18', '2026-12-19']);
		expect(days[0].entries.map((entry) => entry.kind)).toEqual(['post', 'slot']);
		expect(days[1].entries.map((entry) => [entry.kind, entry.at])).toEqual([
			['slot', '2026-12-18T16:00:00Z'],
			['post', '2026-12-19T01:00:00Z']
		]);
	});

	it('offers each open time once, with every channel free then', () => {
		const days = queueDays({
			publications: [post('p', '2026-12-20T02:00:00Z', [{ social_account_id: 'a' }])],
			slots: [
				{ social_account_id: 'a', at: '2026-12-19T01:00:00Z' },
				{ social_account_id: 'b', at: '2026-12-19T01:00:00Z' },
				{ social_account_id: 'a', at: '2026-12-20T03:00:00Z' }
			],
			timeZone: 'UTC'
		});
		expect(freeTimesOf(days)).toEqual([
			{ at: '2026-12-19T01:00:00Z', accountIds: ['a', 'b'] },
			{ at: '2026-12-20T03:00:00Z', accountIds: ['a'] }
		]);
	});

	it('shows only the chosen channels', () => {
		const days = queueDays({
			timeZone: 'UTC',
			channels: ['ig'],
			publications: [
				post('p1', '2026-12-18T09:00:00Z', [
					{ social_account_id: 'yt' },
					{ social_account_id: 'ig' }
				])
			],
			slots: [{ social_account_id: 'yt', at: '2026-12-18T10:00:00Z' }]
		});

		expect(days).toHaveLength(1);
		expect(days[0].entries).toHaveLength(1);
		expect(days[0].entries[0]).toMatchObject({
			kind: 'post',
			rendition: { social_account_id: 'ig' }
		});
	});

	it('opens the composer at a free slot in the workspace time zone', () => {
		const slot: QueueSlot = {
			kind: 'slot',
			key: 'k',
			accountId: 'yt',
			at: '2026-12-18T16:30:00Z'
		};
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

	it('maps old List links to the Buffer tabs', () => {
		const tab = (search: string) =>
			publishTabFromURL(new URL(`https://app.test/publications${search}`));

		expect(tab('')).toBe('queue');
		expect(tab('?tab=scheduled')).toBe('queue');
		expect(tab('?tab=drafts')).toBe('drafts');
		expect(tab('?tab=approvals')).toBe('approvals');
		expect(tab('?tab=failed')).toBe('sent');
		expect(tab('?status=published')).toBe('sent');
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
