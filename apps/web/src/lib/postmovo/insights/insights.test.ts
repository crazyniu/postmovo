import { describe, expect, it } from 'vitest';
import {
	engagementRate,
	formatWatchTime,
	previousPeriod,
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
		expect(rangeFilters({ range: '7', from: '', to: '' }, now)).toEqual({ days: 7 });
		expect(rangeFilters({ range: 'mtd', from: '', to: '' }, now)).toEqual({
			days: 0,
			from: '2026-12-01',
			to: '2026-12-18'
		});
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
