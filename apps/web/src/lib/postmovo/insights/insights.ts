// PostMovo fork: Buffer's Insights ranges and the numbers it derives from
// upstream's analytics overview.
import type { AnalyticsRangeDays } from '@openpost/query-catalog';
import { dayInZone } from '../publish/queue.ts';

export type InsightsRange = '7' | '30' | 'mtd' | 'custom';
export type RangeFilters = { days: AnalyticsRangeDays; from?: string; to?: string };
export type RangeSelection = { range: InsightsRange; from: string; to: string };
type Measured = { value: number; measured: number };

const isoDate = /^\d{4}-\d{2}-\d{2}$/;
const dayMs = 86_400_000;

export function rangeFromURL(url: { searchParams: Pick<URLSearchParams, 'get'> }): RangeSelection {
	const from = url.searchParams.get('from') ?? '';
	const to = url.searchParams.get('to') ?? '';
	const range = url.searchParams.get('range');
	if (range === 'custom' && isoDate.test(from) && isoDate.test(to) && from <= to) {
		return { range, from, to };
	}
	if (range === '7' || range === 'mtd') return { range, from: '', to: '' };
	return { range: '30', from: '', to: '' };
}

// Dates are days in the workspace's time zone: the server cuts ranges there.
export function rangeFilters(
	selection: RangeSelection,
	timeZone: string,
	now = new Date()
): RangeFilters {
	if (selection.range === 'custom') return { days: 0, from: selection.from, to: selection.to };
	if (selection.range === 'mtd') {
		const today = dayInZone(now, timeZone);
		return { days: 0, from: `${today.slice(0, 8)}01`, to: today };
	}
	return { days: selection.range === '7' ? 7 : 30 };
}

// The first and last day of a reported range, in the workspace's time zone. The
// range ends just before `end`, so a midnight there belongs to the day before.
export function rangeDays(
	start: string | undefined,
	end: string | undefined,
	timeZone: string
): { start: string; end: string } | null {
	if (!start || !end) return null;
	return {
		start: dayInZone(start, timeZone),
		end: dayInZone(new Date(Date.parse(end) - 1), timeZone)
	};
}

// The period before a range, the same number of days long.
export function previousPeriod(start: string, end: string): { start: string; end: string } | null {
	const from = Date.parse(start);
	const to = Date.parse(end);
	if (!Number.isFinite(from) || !Number.isFinite(to) || to < from) return null;
	const days = Math.round((to - from) / dayMs) + 1;
	return {
		start: new Date(from - days * dayMs).toISOString().slice(0, 10),
		end: new Date(from - dayMs).toISOString().slice(0, 10)
	};
}

// Engagement per view, as a percentage; null until both are measured. Both have
// to cover the same posts, so callers pass rated_engagement, not all engagement.
export function engagementRate(engagement: Measured, views: Measured): number | null {
	if (engagement.measured === 0 || views.measured === 0 || views.value <= 0) return null;
	return (engagement.value / views.value) * 100;
}

export type ShareLine = { label: string; value: string };

// The post text for a shared summary: a heading, then one number per line.
// Numbers the networks did not report are left out.
export function shareSummaryText(heading: string, lines: readonly ShareLine[]): string {
	const known = lines.filter((line) => line.value !== '');
	return [heading, '', ...known.map((line) => `${line.label}: ${line.value}`)].join('\n');
}

// Time watched as its two largest units: 41h 20m, 12m 5s.
export function formatWatchTime(milliseconds: number): string {
	const seconds = Math.round(milliseconds / 1000);
	const hours = Math.floor(seconds / 3600);
	const minutes = Math.floor((seconds % 3600) / 60);
	if (hours > 0) return minutes > 0 ? `${hours}h ${minutes}m` : `${hours}h`;
	const rest = seconds % 60;
	if (minutes > 0) return rest > 0 ? `${minutes}m ${rest}s` : `${minutes}m`;
	return `${rest}s`;
}

type PeriodAccount = {
	metrics: Record<string, number>;
	metric_metadata?: Record<
		string,
		{ unit?: string; aggregation?: string; period_start?: string; period_end?: string }
	>;
};
export type ChannelNumber = { key: string; value: number; unit: string };

const channelNumberOrder = [
	'report_views',
	'estimated_watch_time',
	'average_view_duration',
	'report_likes',
	'report_comments',
	'report_shares',
	'subscribers_gained',
	'subscribers_lost'
];

// What a network reports for the whole channel over its own period. Posts made
// outside PostMovo count too, so these never mix with the summary's numbers.
export function channelNumbers(
	account: PeriodAccount | undefined
): { numbers: ChannelNumber[]; start: string; end: string } | null {
	const metadata = account?.metric_metadata ?? {};
	const numbers = channelNumberOrder.flatMap((key) => {
		const value = account?.metrics[key];
		return value === undefined || !metadata[key]?.aggregation?.startsWith('reporting_period')
			? []
			: [{ key, value, unit: metadata[key].unit ?? 'count' }];
	});
	if (numbers.length === 0) return null;
	const period = metadata[numbers[0].key];
	return { numbers, start: period.period_start ?? '', end: period.period_end ?? '' };
}
