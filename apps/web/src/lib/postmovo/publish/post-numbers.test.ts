import { describe, expect, it } from 'vitest';
import {
	cardNumbers,
	contentNumbers,
	detailKeys,
	engagementRate,
	numberKeys,
	reportedKeys,
	sumNumbers
} from './post-numbers.ts';

describe('contentNumbers', () => {
	it('reads what each network calls its numbers', () => {
		const x = contentNumbers({
			engagement: 9,
			visibility: { value: 400 },
			metrics: { impressions: 400, likes: 5, reposts: 3, quotes: 1 }
		});
		expect(x).toMatchObject({ seen: 400, impressions: 400, likes: 5, shares: 4, engagement: 9 });
		expect(x.views).toBeUndefined();
		const youtube = contentNumbers({
			metrics: { views: 80, report_shares: 2, estimated_watch_time: 90_000, subscribers_gained: 1 }
		});
		expect(youtube).toMatchObject({ seen: 80, shares: 2, watchTime: 90_000, subscribers: 1 });
		const pinterest = contentNumbers({ metrics: { impressions: 7, outbound_clicks: 2 } });
		expect(pinterest).toMatchObject({ seen: 7, clicks: 2 });
		expect(contentNumbers({ metrics: { reactions: 6 } })).toMatchObject({ likes: 6 });
	});

	it('keeps a measured zero apart from a number nobody reported', () => {
		const numbers = contentNumbers({ metrics: { views: 0, comments: 0 } });
		expect(reportedKeys(numbers, numberKeys)).toEqual(['views', 'comments']);
		expect(reportedKeys(contentNumbers({ metrics: null }), detailKeys)).toEqual([]);
	});
});

describe('cardNumbers', () => {
	it('leaves out zeros and stops at five', () => {
		expect(cardNumbers({ seen: 0, likes: 2, comments: 0 })).toEqual(['likes']);
		const all = { seen: 9, likes: 1, comments: 1, shares: 1, saves: 1, clicks: 1, reach: 1 };
		expect(cardNumbers(all)).toHaveLength(5);
	});
});

describe('sumNumbers', () => {
	const numbers = new Map([
		[
			'youtube',
			contentNumbers({
				engagement: 10,
				metrics: { views: 100, comments: 2, average_view_duration: 9_000 }
			})
		],
		['x', contentNumbers({ engagement: 5, metrics: { impressions: 50, comments: 0 } })],
		['bluesky', contentNumbers({ engagement: 7, metrics: { likes: 7 } })]
	]);

	it('adds the channels up and leaves out what none reported', () => {
		const total = sumNumbers(['youtube', 'x', 'unread'], numbers);
		expect(total).toMatchObject({ seen: 150, views: 100, impressions: 50, comments: 2 });
		expect(total.likes).toBeUndefined();
		expect(sumNumbers(['unread'], numbers)).toEqual({});
	});

	it('rates only the channels that tell how often the post was seen', () => {
		expect(engagementRate(sumNumbers(['youtube', 'x', 'bluesky'], numbers))).toBe(0.1);
		expect(engagementRate(sumNumbers(['bluesky'], numbers))).toBeUndefined();
	});

	it('never adds averages up', () => {
		expect(sumNumbers(['youtube', 'x'], numbers).viewDuration).toBe(9_000);
		const both = new Map([...numbers, ['tiktok', { viewDuration: 4_000 }]]);
		expect(sumNumbers(['youtube', 'tiktok'], both).viewDuration).toBeUndefined();
	});
});
