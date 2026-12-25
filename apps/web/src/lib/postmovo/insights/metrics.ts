// The names, icons, colours and written forms of the Analytics page's numbers.
import { getLocaleTag } from '#lib/i18n.ts';
import { m } from '#lib/paraglide/messages.js';
import { timeLocale } from '../preferences/personal.svelte.ts';
import { formatShare, numberLabels } from '../publish/number-labels.ts';
import type { Stat } from '../kit/stats.ts';
import { changeSince, type MetricKey, type StepLength } from './breakdown.ts';
import type { InsightsRange } from './insights.ts';

export const metricLabel = (key: MetricKey) => numberLabels[key].label();
export const metricIcon = (key: MetricKey) => numberLabels[key].icon;

// A number keeps its colour in every chart. The two groups are never drawn over
// each other, so the last ones are darker steps of colours the first ones have.
const darker = (slot: number) => `oklch(from var(--chart-${slot}) calc(l - 0.12) c h)`;
const colors = {
	likes: 'var(--chart-1)',
	comments: 'var(--chart-2)',
	shares: 'var(--chart-5)',
	saves: 'var(--chart-4)',
	clicks: darker(3),
	views: 'var(--chart-3)',
	impressions: darker(5),
	reach: darker(1)
} satisfies Record<MetricKey, string>;
export const metricColor = (key: MetricKey): string => colors[key];

export function compact(value: number): string {
	return new Intl.NumberFormat(getLocaleTag(), {
		notation: 'compact',
		maximumFractionDigits: 1
	}).format(value);
}
/** An engagement rate in percent, or nothing while it is not known. */
export function rateText(rate: number | null | undefined): string {
	return rate === null || rate === undefined
		? ''
		: new Intl.NumberFormat(getLocaleTag(), {
				style: 'percent',
				maximumFractionDigits: rate < 1 ? 2 : 1
			}).format(rate / 100);
}
/** A change with its sign: "+12%". */
export function changeText(change: number): string {
	return `${change > 0 ? '+' : change < 0 ? '−' : ''}${formatShare(Math.abs(change))}`;
}
export function signed(value: number): string {
	return `${value > 0 ? '+' : value < 0 ? '−' : ''}${compact(Math.abs(value))}`;
}

/**
 * How a number moved since the period before, with that period's in the
 * tooltip; nothing when there was no period before.
 */
export function movedSince(
	{ now, before, better = 'more' }: Moved,
	period: string,
	write: (value: number) => string
): Stat['change'] {
	if (!now || before === undefined || !period) return undefined;
	const change = changeSince(now, before);
	const good = better === 'more' ? 1 : -1;
	if (change === null)
		return { text: m.postmovo_analytics_first_number(), tone: good > 0 ? 'success' : 'secondary' };
	return {
		text: changeText(change),
		tone: change === 0 ? 'secondary' : Math.sign(change) === good ? 'success' : 'destructive',
		title: m.postmovo_analytics_before({ range: period, value: write(before ?? 0) })
	};
}
interface Moved {
	now: number | null;
	before: number | null | undefined;
	better?: 'more' | 'less';
}

const day = (options: Intl.DateTimeFormatOptions) => (value: string) =>
	new Date(`${value}T12:00:00Z`).toLocaleDateString(getLocaleTag(), {
		...options,
		timeZone: 'UTC'
	});
/** A day written YYYY-MM-DD as "Dec 9". */
export const shortDay = day({ month: 'short', day: 'numeric' });
export const longDay = day({ month: 'short', day: 'numeric', year: 'numeric' });
/** "Dec 1, 2026 – Dec 9, 2026", or nothing without a range. */
export const dateRange = (range: { start: string; end: string } | null) =>
	range ? m.analytics_range_dates({ from: longDay(range.start), to: longDay(range.end) }) : '';
export const monthName = day({ month: 'short', year: 'numeric' });
export const stepName = (start: string, length: StepLength) =>
	length === 'month' ? monthName(start) : shortDay(start);

const stepWords = {
	day: m.postmovo_analytics_per_day,
	week: m.postmovo_analytics_per_week,
	month: m.postmovo_analytics_per_month
} satisfies Record<StepLength, () => string>;
export const stepWord = (length: StepLength) => stepWords[length]();

const rangeWords = {
	'7': m.postmovo_logs_last_week,
	'30': m.settings_instance_last_30_days,
	'90': m.postmovo_analytics_range_90,
	'180': m.postmovo_analytics_range_180,
	'365': m.postmovo_analytics_range_year,
	mtd: m.analytics_month_to_date,
	all: m.postmovo_analytics_range_all
} satisfies Record<Exclude<InsightsRange, 'custom'>, () => string>;
/** A range's name; one with dates of its own is named by them. */
export const rangeWord = (range: InsightsRange) =>
	range === 'custom' ? m.analytics_range_custom() : rangeWords[range]();

/** "Mon" for 1; 0 is Sunday. */
export function weekdayName(weekday: number): string {
	return new Date(Date.UTC(2026, 0, 4 + weekday, 12)).toLocaleDateString(getLocaleTag(), {
		weekday: 'short',
		timeZone: 'UTC'
	});
}

/** "3 PM" or "15", as the person writes time. */
export function hourName(hour: number): string {
	return new Date(Date.UTC(2026, 0, 1, hour)).toLocaleTimeString(timeLocale(), {
		hour: 'numeric',
		timeZone: 'UTC'
	});
}

const hourText = (hours: number, unitDisplay: 'narrow' | 'long') => {
	const days = hours >= 24;
	return new Intl.NumberFormat(getLocaleTag(), {
		style: 'unit',
		unit: days ? 'day' : 'hour',
		unitDisplay
	}).format(days ? hours / 24 : hours);
};
/** "6h" and "2d" on an axis. */
export const shortHours = (hours: number) => hourText(hours, 'narrow');
/** "6 hours" and "2 days" in a sentence. */
export const longHours = (hours: number) => hourText(hours, 'long');

const formatNames = new Map<string, () => string>([
	['short_text', m.workflows_response_text],
	['thread', m.preview_format_thread],
	['link_share', m.postmovo_analytics_format_link],
	['image_post', m.common_image],
	['carousel', m.compose_ai_media_carousel],
	['story', m.preview_format_story],
	['short_video', m.compose_ai_media_short_video],
	['long_video', m.postmovo_analytics_format_long_video]
]);
export const formatName = (profile: string) => formatNames.get(profile)?.() ?? m.common_post();
