// PostMovo fork: Buffer's Insights ranges and the numbers it derives from
// upstream's analytics overview.
import { analyticsCalendarPresetRange, type AnalyticsRangeDays } from '@openpost/query-catalog';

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

export function rangeFilters(selection: RangeSelection, now = new Date()): RangeFilters {
	if (selection.range === 'custom') return { days: 0, from: selection.from, to: selection.to };
	if (selection.range === 'mtd') return analyticsCalendarPresetRange('month_to_date', now);
	return { days: selection.range === '7' ? 7 : 30 };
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

// Engagement per view, as a percentage; null until both are measured.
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
