import { describe, expect, it } from 'vitest';
import { cardKeys, reportedKeys } from './post-numbers.ts';
import {
	inDateRange,
	platformChannels,
	platformsOf,
	awaitsUser,
	postedByPerson,
	postDate,
	postDateRange,
	postLayout,
	postSort,
	shortId,
	sortPosts,
	sumNumbers,
	tabDate,
	tabDestinations
} from './post-views.ts';

const url = (query: string) => new URL(`https://app.test/publications${query}`);

describe('post views', () => {
	it('takes the view from the URL, then the remembered one, then the grid', () => {
		expect(postLayout(url('?view=table'), 'grid')).toBe('table');
		expect(postLayout(url('?view=grid'), 'table')).toBe('grid');
		expect(postLayout(url(''), 'table')).toBe('table');
		expect(postLayout(url('?view=calendar'), null)).toBe('grid');
	});

	it('reads the queue soonest first and other tabs newest first', () => {
		expect(postSort(url(''), 'queue')).toBe('oldest');
		expect(postSort(url(''), 'sent')).toBe('newest');
		expect(postSort(url('?sort=newest'), 'queue')).toBe('newest');
		expect(postSort(url('?sort=sideways'), 'drafts')).toBe('newest');
	});

	it('ignores an unknown date range', () => {
		expect(postDateRange(url('?when=week'))).toBe('week');
		expect(postDateRange(url('?when=year'))).toBe('');
	});

	it('dates a post by when it went out, goes out or was last changed', () => {
		expect(
			postDate({
				status: 'published',
				actual_run_at: '2026-12-20T10:00:00Z',
				scheduled_at: '2026-12-20T09:00:00Z'
			})
		).toBe('2026-12-20T10:00:00Z');
		expect(
			postDate({
				status: 'scheduled',
				scheduled_at: '2026-12-22T09:00:00Z',
				renditions: [{ schedule_override: '2026-12-21T08:00:00Z' }, {}]
			})
		).toBe('2026-12-21T08:00:00Z');
		expect(postDate({ status: 'draft', updated_at: '2026-12-19T07:00:00Z' })).toBe(
			'2026-12-19T07:00:00Z'
		);
	});

	it('lists each channel of a post under the tab it belongs to', () => {
		const sent = { id: 'x', status: 'published', published_at: '2026-12-20T09:01:00Z' };
		const waits = { id: 'ig', status: 'scheduled', schedule_override: '2026-12-22T15:00:00Z' };
		const broke = { id: 'in', status: 'failed' };
		const post = {
			status: 'scheduled',
			scheduled_at: '2026-12-20T09:00:00Z',
			renditions: [sent, waits]
		};
		const mixed = { renditions: [sent, waits, broke] };
		expect(tabDestinations(mixed, 'queue')).toEqual([waits]);
		expect(tabDestinations(mixed, 'sent')).toEqual([sent, broke]);
		expect(tabDestinations(mixed, 'drafts')).toHaveLength(3);
		const dismissed = { ...mixed, failure_dismissed_at: '2026-12-20T10:00:00Z' };
		expect(tabDestinations(dismissed, 'sent')).toEqual([sent]);
		expect(tabDate(post, 'queue')).toBe('2026-12-22T15:00:00Z');
		expect(tabDate(post, 'sent')).toBe('2026-12-20T09:01:00Z');
		expect(tabDate({ ...post, status: 'failed', renditions: [broke, waits] }, 'queue')).toBe(
			'2026-12-22T15:00:00Z'
		);
		const later = {
			status: 'scheduled',
			scheduled_at: '2026-12-21T09:00:00Z',
			renditions: [{ status: 'scheduled' }]
		};
		expect(sortPosts([post, later], 'oldest', (item) => tabDate(item, 'queue'))).toEqual([
			later,
			post
		]);
	});

	it("dates a post on a channel's own page by that channel", () => {
		const post = {
			status: 'scheduled',
			scheduled_at: '2026-12-20T09:00:00Z',
			renditions: [
				{ id: 'x', status: 'scheduled' },
				{ id: 'ig', status: 'scheduled', schedule_override: '2026-12-22T15:00:00Z' }
			]
		};
		expect(tabDate(post, 'queue')).toBe('2026-12-20T09:00:00Z');
		expect(tabDate(post, 'queue', (channel) => channel.id === 'ig')).toBe('2026-12-22T15:00:00Z');
	});

	it('marks a channel the person posts themselves only while it waits for them', () => {
		expect(postedByPerson({ status: 'scheduled', delivery_mode: 'reminder' })).toBe(true);
		expect(postedByPerson({ status: 'scheduled', delivery_mode: 'automatic' })).toBe(false);
		expect(postedByPerson({ status: 'published', delivery_mode: 'reminder' })).toBe(false);
	});

	it('keeps the sending time of a post that waits in the TikTok inbox', () => {
		const post = {
			status: 'publishing',
			actual_run_at: '2026-12-19T15:29:32Z',
			updated_at: '2026-12-22T18:34:55Z',
			renditions: [{ status: 'publishing', delivery: { state: 'awaiting_user' } }]
		};
		expect(awaitsUser(post)).toBe(true);
		expect(postDate(post)).toBe('2026-12-19T15:29:32Z');
		const sending = { ...post, renditions: [{ status: 'publishing' }] };
		expect(awaitsUser(sending)).toBe(false);
		expect(postDate(sending)).toBe('2026-12-22T18:34:55Z');
	});

	it('sorts posts both ways and keeps undated order steady', () => {
		const posts = [
			{ id: 'b', status: 'draft', updated_at: '2026-12-02T00:00:00Z' },
			{ id: 'c', status: 'draft', updated_at: '2026-12-03T00:00:00Z' },
			{ id: 'a', status: 'draft', updated_at: '2026-12-01T00:00:00Z' }
		];
		expect(sortPosts(posts, 'newest').map((post) => post.id)).toEqual(['c', 'b', 'a']);
		expect(sortPosts(posts, 'oldest').map((post) => post.id)).toEqual(['a', 'b', 'c']);
	});

	it('keeps posts of today, this week or this month in the viewer zone', () => {
		// Monday 21 December 2026, 01:00 in Taipei.
		const now = new Date('2026-12-20T17:00:00Z');
		const zone = 'Asia/Taipei';
		expect(inDateRange('2026-12-20T16:30:00Z', 'today', now, zone, 1)).toBe(true);
		expect(inDateRange('2026-12-20T15:30:00Z', 'today', now, zone, 1)).toBe(false);
		expect(inDateRange('2026-12-27T15:00:00Z', 'week', now, zone, 1)).toBe(true);
		expect(inDateRange('2026-12-27T16:30:00Z', 'week', now, zone, 1)).toBe(false);
		// With weeks starting on Sunday the 20th opens the week.
		expect(inDateRange('2026-12-19T17:00:00Z', 'week', now, zone, 0)).toBe(true);
		expect(inDateRange('2026-12-01T02:00:00Z', 'month', now, zone, 1)).toBe(true);
		expect(inDateRange('2026-11-30T12:00:00Z', 'month', now, zone, 1)).toBe(false);
		expect(inDateRange('', 'month', now, zone, 1)).toBe(false);
		expect(inDateRange('', '', now, zone, 1)).toBe(true);
	});

	it('narrows channels to a platform', () => {
		const accounts = [
			{ id: 'yt', platform: 'youtube' },
			{ id: 'ig1', platform: 'instagram' },
			{ id: 'ig2', platform: 'instagram' }
		];
		expect(platformsOf(accounts)).toEqual(['youtube', 'instagram']);
		expect(platformChannels(accounts, '', null)).toBeNull();
		expect(platformChannels(accounts, 'instagram', null)).toEqual(['ig1', 'ig2']);
		expect(platformChannels(accounts, 'instagram', ['yt', 'ig2'])).toEqual(['ig2']);
		expect(platformChannels(accounts, 'tiktok', null)).toEqual([]);
	});

	it('adds numbers across destinations and leaves unreported ones undefined', () => {
		const numbers = new Map([
			['r1', { views: 284, reach: 176 }],
			['r2', { views: 106, reach: 104, likes: 0 }]
		]);
		expect(sumNumbers(['r1', 'r2', 'r3'], numbers)).toEqual({ views: 390, reach: 280, likes: 0 });
		expect(sumNumbers(['r3'], numbers)).toEqual({});
	});

	it('lists reported numbers only, and a card falls back to impressions', () => {
		expect(reportedKeys({ comments: 0, views: 12, engagement: 3 })).toEqual(['views', 'comments']);
		expect(reportedKeys({})).toEqual([]);
		expect(cardKeys({ views: 1, impressions: 2 })[0]).toBe('views');
		expect(cardKeys({ impressions: 2 })[0]).toBe('impressions');
		expect(cardKeys({})).toEqual(['views', 'likes', 'comments', 'shares']);
	});

	it('shortens an id for its chip', () => {
		expect(shortId('15a5b192-0133-4ee7-8f29-558c782b41b7')).toBe('15a5b19…');
		expect(shortId('abc')).toBe('abc');
	});
});
