import { describe, expect, it } from 'vitest';
import {
	bestHours,
	byPlatform,
	changeSince,
	formatScores,
	hourScores,
	hoursUntil,
	metricOf,
	overTime,
	rateByPace,
	rateOf,
	stepLength,
	together,
	type PostDay
} from './breakdown.ts';
import { followerLines } from './followers.ts';

const measured = (value: number) => ({ value, measured: 1 });
const none = { value: 0, measured: 0 };
const day = (platform: string, date: string, published: number, rate = 5): PostDay => ({
	platform,
	date,
	published,
	metrics: { likes: measured(published * rate), saves: none },
	engagement: measured(published * rate),
	rated_engagement: measured(published * rate),
	rated_visibility: measured(published * 100),
	visibility: measured(published * 100)
});

describe('posts by network and day', () => {
	it('adds up a network and keeps a number nobody reported apart from zero', () => {
		const [first, second] = byPlatform([
			day('youtube', '2026-12-01', 1),
			day('instagram', '2026-12-01', 2),
			day('instagram', '2026-12-03', 1)
		]);
		expect([first.platform, first.total.published]).toEqual(['instagram', 3]);
		expect(second.platform).toBe('youtube');
		expect(metricOf(first.total, 'likes')).toBe(15);
		expect(metricOf(first.total, 'saves')).toBeUndefined();
	});

	it('rates only posts that report both engagement and views', () => {
		const watched = {
			...day('youtube', '2026-12-01', 9),
			engagement: none,
			rated_engagement: none,
			rated_visibility: none
		};
		const all = together([day('instagram', '2026-12-01', 1), watched]);
		expect(all.visibility.value).toBe(1000);
		expect(rateOf(all)).toBe(5);
	});

	it('cuts a range into days, weeks or months and keeps the empty steps', () => {
		expect(stepLength({ start: '2026-12-01', end: '2026-12-07' })).toBe('day');
		expect(stepLength({ start: '2026-11-25', end: '2026-12-24' })).toBe('week');
		expect(stepLength({ start: '2025-12-25', end: '2026-12-24' })).toBe('month');

		const weeks = overTime([day('x', '2026-12-24', 1), day('x', '2026-11-25', 2)], {
			start: '2026-11-25',
			end: '2026-12-24'
		});
		expect(weeks.map((week) => [week.start, week.total.published])).toEqual([
			['2026-11-25', 2],
			['2026-12-02', 0],
			['2026-12-09', 0],
			['2026-12-16', 0],
			['2026-12-23', 1]
		]);
		const months = overTime([day('x', '2026-02-01', 1)], {
			start: '2025-12-25',
			end: '2026-06-24'
		});
		expect(months.map((month) => month.start)).toEqual([
			'2025-12-25',
			'2026-01-01',
			'2026-02-01',
			'2026-03-01',
			'2026-04-01',
			'2026-05-01',
			'2026-06-01'
		]);
		expect(months[2].total.published).toBe(1);
	});

	it('rates the weeks of a network by how many posts they had', () => {
		const [pace] = rateByPace(
			[day('x', '2026-12-01', 1, 2), day('x', '2026-12-08', 5, 8), day('x', '2026-12-15', 1, 4)],
			{ start: '2026-12-01', end: '2026-12-21' }
		);
		expect([...pace.rates]).toEqual([
			['1', 3],
			['4', 8]
		]);
		expect(pace.best).toEqual({ pace: '4', rate: 8 });
	});
});

describe('hours, formats and changes', () => {
	const hour = (weekday: number, at: number, engagement: number, posts: number) => ({
		weekday,
		hour: at,
		published: posts,
		metrics: {},
		engagement: { value: engagement, measured: posts },
		rated_engagement: none,
		rated_visibility: none,
		visibility: none
	});

	it('scores an hour by the engagement of one post, not of all', () => {
		const scores = hourScores([hour(1, 9, 100, 10), hour(2, 18, 60, 2), hour(3, 7, 0, 0)]);
		expect(scores).toHaveLength(2);
		expect(bestHours(scores, 1)).toEqual([{ weekday: 2, hour: 18, published: 2, score: 30 }]);
	});

	it('compares each format with the average of all', () => {
		const format = (profile: string, rate: number) => ({ profile, ...day('x', '', 1, rate) });
		const { average, formats } = formatScores([format('image', 2), format('video', 6)]);
		expect(average).toBe(4);
		expect(formats.map(({ profile, against, best }) => [profile, against, best])).toEqual([
			['video', 0.5, true],
			['image', -0.5, false]
		]);
	});

	it('finds when half of the engagement is in and what has changed', () => {
		const pace = [
			{ hours: 6, share: 0.4 },
			{ hours: 24, share: 0.7 }
		];
		expect(hoursUntil(pace, 0.5)).toBe(24);
		expect(hoursUntil(pace, 0.9)).toBeUndefined();
		expect(changeSince(150, 100)).toBe(0.5);
		expect(changeSince(150, 0)).toBeNull();
	});
});

describe('followers over time', () => {
	const account = (id: string, points: [string, number][]) =>
		// SAFETY: followerLines reads only the id and the follower series.
		({
			id,
			follower_series: points.map(([date, value]) => ({ date, value }))
		}) as Parameters<typeof followerLines>[0][number];
	const accounts = [
		account('small', [['2026-12-02', 5]]),
		account('big', [
			['2026-12-01', 10],
			['2026-12-03', 12]
		]),
		account('unread', [])
	];

	it('keeps the last count of an account until it is read again', () => {
		const { lines, days, total } = followerLines(accounts, []);
		expect(lines.map((line) => line.account.id)).toEqual(['big', 'small']);
		expect(days.map(({ date, values }) => [date, values.get('big'), values.get('small')])).toEqual([
			['2026-12-01', 10, undefined],
			['2026-12-02', 10, 5],
			['2026-12-03', 12, 5]
		]);
		expect(total).toBe(17);
	});

	it('leaves an account its colour when the others are filtered out', () => {
		const color = followerLines(accounts, []).lines[1].color;
		expect(followerLines(accounts, ['small']).lines).toMatchObject([{ color }]);
	});
});
