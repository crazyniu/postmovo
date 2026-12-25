import { describe, expect, it } from 'vitest';
import { createPostDates } from './post-dates.ts';
import { postRow } from './post-row.ts';
import type { Publication, Rendition } from './queue.ts';

const context = { accountByID: new Map(), paused: new Set<string>() };

function post(...statuses: string[]): Publication {
	// SAFETY: the fixture sets every field the row reads; the others stay unset.
	return {
		id: 'post-1',
		status: 'failed',
		renditions: statuses.map(
			(status, index) =>
				({
					id: `rendition-${index}`,
					social_account_id: `account-${index}`,
					platform: 'mastodon',
					status,
					error_message: status === 'failed' ? 'The network said no.' : undefined
				}) as Rendition
		)
	} as Publication;
}

describe('the state of a post in the lists', () => {
	it('tells a post that reached some accounts from one that reached none', () => {
		const some = postRow(post('published', 'failed'), context);
		expect([some.status, some.tone, some.error]).toEqual([
			'Partly published',
			'warning',
			'The network said no.'
		]);
		const none = postRow(post('failed', 'failed'), context);
		expect([none.status, none.tone]).toEqual(['Failed', 'destructive']);
	});

	it('says what a network left out of a published post', () => {
		const sent = post('published', 'published');
		const [first] = sent.renditions ?? [];
		if (first) first.error_message = 'YouTube published the video without your caption file.';
		const row = postRow({ ...sent, status: 'published' }, context);
		expect([row.status, row.error, row.warning]).toEqual([
			'Published',
			'',
			'YouTube published the video without your caption file.'
		]);
	});

	it('speaks only of the accounts a calendar entry stands for', () => {
		const whole = post('published', 'failed');
		const [out] = whole.renditions ?? [];
		expect(postRow(whole, context, out && [out]).status).toBe('Published');
	});
});

describe('the time on a calendar entry', () => {
	it('leaves the minutes of a full hour out', () => {
		const dates = createPostDates('Asia/Taipei');
		expect(dates.short('2026-12-25T01:00:00Z')).toBe('9 AM');
		expect(dates.short('2026-12-25T01:05:00Z')).toBe('9:05 AM');
		expect(dates.bare('2026-12-25T13:00:00Z')).toBe('9:00');
	});
});
