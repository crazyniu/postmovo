import { describe, expect, it } from 'vitest';
import {
	channelNumbers,
	engagementRate,
	formatWatchTime,
	previousPeriod,
	rangeDays,
	rangeFilters,
	rangeFromURL,
	shareSummaryText
} from './insights.ts';

const url = (query: string) => ({ searchParams: new URLSearchParams(query) });

describe('Insights ranges', () => {
	it('reads the range from the URL and falls back to 30 days', () => {
		expect(rangeFromURL(url(''))).toEqual({ range: '30', from: '', to: '' });
		expect(rangeFromURL(url('range=7'))).toEqual({ range: '7', from: '', to: '' });
		expect(rangeFromURL(url('range=custom&from=2026-12-01&to=2026-12-10'))).toEqual({
			range: 'custom',
			from: '2026-12-01',
			to: '2026-12-10'
		});
		expect(rangeFromURL(url('range=custom&from=2026-12-10&to=2026-12-01')).range).toBe('30');
	});

	it('turns a range into overview filters', () => {
		const now = new Date('2026-12-18T10:00:00Z');
		expect(rangeFilters({ range: '7', from: '', to: '' }, 'UTC', now)).toEqual({ days: 7 });
		expect(rangeFilters({ range: 'mtd', from: '', to: '' }, 'UTC', now)).toEqual({
			days: 0,
			from: '2026-12-01',
			to: '2026-12-18'
		});
	});

	it("starts the month and the day at the workspace's midnight", () => {
		const month = { range: 'mtd', from: '', to: '' } as const;
		const now = new Date('2026-12-31T17:00:00Z');
		expect(rangeFilters(month, 'Asia/Taipei', now)).toMatchObject({
			from: '2027-01-01',
			to: '2027-01-01'
		});
		expect(rangeFilters(month, 'America/New_York', now)).toMatchObject({
			from: '2026-12-01',
			to: '2026-12-31'
		});
	});

	it("names the days a range covers in the workspace's time zone", () => {
		// December 1 to 10 in Taipei, as the server reports it.
		expect(rangeDays('2026-11-30T16:00:00Z', '2026-12-10T16:00:00Z', 'Asia/Taipei')).toEqual({
			start: '2026-12-01',
			end: '2026-12-10'
		});
		expect(rangeDays('2026-12-01T05:00:00Z', '2026-12-11T05:00:00Z', 'America/New_York')).toEqual({
			start: '2026-12-01',
			end: '2026-12-10'
		});
		expect(rangeDays(undefined, undefined, 'UTC')).toBeNull();
	});

	it('compares with the period just before, of the same length', () => {
		expect(previousPeriod('2026-11-19', '2026-12-18')).toEqual({
			start: '2026-10-20',
			end: '2026-11-18'
		});
		expect(previousPeriod('2026-12-18', '2026-12-01')).toBeNull();
	});
});

describe('engagementRate', () => {
	it('needs both numbers measured', () => {
		expect(engagementRate({ value: 141, measured: 3 }, { value: 33_000, measured: 3 })).toBeCloseTo(
			0.427,
			3
		);
		expect(engagementRate({ value: 5, measured: 0 }, { value: 100, measured: 2 })).toBeNull();
		expect(engagementRate({ value: 5, measured: 1 }, { value: 0, measured: 1 })).toBeNull();
	});

	it('writes a shared summary without the numbers nobody reported', () => {
		expect(
			shareSummaryText('Nov 20 – Dec 19', [
				{ label: 'Views', value: '34.2K' },
				{ label: 'Reach', value: '' },
				{ label: 'Followers', value: '+25' }
			])
		).toBe('Nov 20 – Dec 19\n\nViews: 34.2K\nFollowers: +25');
	});
});

describe('watch time', () => {
	it('shows time watched in its two largest units', () => {
		expect([0, 5_000, 725_000, 3_600_000, 148_800_000].map(formatWatchTime)).toEqual([
			'0s',
			'5s',
			'12m 5s',
			'1h',
			'41h 20m'
		]);
	});
});

describe('Whole channel numbers', () => {
	const period = { period_start: '2026-11-22T08:00:00Z', period_end: '2026-12-22T08:00:00Z' };
	it('keeps the period numbers of the network and leaves lifetime ones out', () => {
		expect(
			channelNumbers({
				metrics: { views: 37994, estimated_watch_time: 189960000, report_views: 34808 },
				metric_metadata: {
					views: { unit: 'count', aggregation: 'lifetime_total' },
					estimated_watch_time: {
						unit: 'milliseconds',
						aggregation: 'reporting_period_total',
						...period
					},
					report_views: { unit: 'count', aggregation: 'reporting_period_total', ...period }
				}
			})
		).toEqual({
			numbers: [
				{ key: 'report_views', value: 34808, unit: 'count' },
				{ key: 'estimated_watch_time', value: 189960000, unit: 'milliseconds' }
			],
			start: period.period_start,
			end: period.period_end
		});
	});
	it('is empty for a channel without period numbers', () => {
		expect(channelNumbers(undefined)).toBeNull();
		expect(
			channelNumbers({
				metrics: { views: 5 },
				metric_metadata: { views: { unit: 'count', aggregation: 'lifetime_total' } }
			})
		).toBeNull();
	});
});
