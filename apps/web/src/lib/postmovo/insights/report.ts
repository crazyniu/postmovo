// The numbers of the Analytics page as people take them away: the lines of a
// shared summary, and the PDF and Markdown reports.
import type { components } from '#lib/api/types.js';
import { analyticsMetricLabel } from '#lib/analytics-metric-label.ts';
import { dotted } from '#lib/i18n.ts';
import { m } from '#lib/paraglide/messages.js';
import { getPlatformName } from '#lib/utils.ts';
import { formatWatchTime } from '../watch-time.ts';
import type { Stat } from '../kit/stats.ts';
import { channelNumbers, engagementRate, type ShareLine } from './insights.ts';
import { compact, rateText, shortDay, signed } from './metrics.ts';
import type { ReportContent, ReportKpi } from './report-pdf.ts';

type Schemas = components['schemas'];
type Overview = Schemas['Overview'];
type MetricSummary = Schemas['MetricSummary'];

const measured = (metric: MetricSummary) => (metric.measured > 0 ? compact(metric.value) : '');

/** The period's headline numbers; one no network reported stays empty. */
export function headlines(summary: Overview['summary']): ReportKpi[] {
	const { followers } = summary;
	const all: ReportKpi[] = [
		{ label: m.common_posts(), value: compact(summary.published) },
		{
			label: m.analytics_summary_followers(),
			value: measured(followers),
			delta: followers.measured > 0 && followers.delta ? signed(followers.delta) : undefined
		},
		{ label: m.analytics_summary_engagement(), value: measured(summary.engagement) },
		{ label: m.analytics_views(), value: measured(summary.visibility) },
		{ label: m.common_reach(), value: measured(summary.reach) },
		{
			label: m.analytics_engagement_rate(),
			value: rateText(engagementRate(summary.rated_engagement, summary.rated_visibility))
		}
	];
	// Numbers only some networks report join when one did.
	if (summary.shares.measured > 0) {
		all.push({ label: m.common_shares(), value: compact(summary.shares.value) });
	}
	if (summary.watch_time.measured > 0) {
		all.push({
			label: m.analytics_watch_time(),
			value: formatWatchTime(summary.watch_time.value)
		});
	}
	return all;
}

export function shareLines(kpis: readonly ReportKpi[]): ShareLine[] {
	return kpis.map(({ label, value, delta }) => ({
		label,
		value: delta ? `${value} (${delta})` : value
	}));
}

/** What a network says about one whole account over its own period, or null. */
export function accountStats(
	account: Schemas['AccountOverview'] | undefined
): { stats: Stat[]; start: string; end: string } | null {
	const whole = channelNumbers(account);
	return (
		whole && {
			start: whole.start,
			end: whole.end,
			stats: whole.numbers.map((number) => ({
				id: number.key,
				label: analyticsMetricLabel(number.key),
				value:
					number.unit === 'milliseconds' ? formatWatchTime(number.value) : compact(number.value)
			}))
		}
	);
}

export function reportContent({
	overview,
	kpis,
	posts,
	subtitle,
	compared,
	accountName,
	formatDay
}: {
	overview: Overview | undefined;
	kpis: ReportKpi[];
	posts: readonly Schemas['ContentOverview'][];
	subtitle: string;
	compared: string;
	accountName: (accountId: string) => string;
	formatDay: (at: string) => string;
}): ReportContent {
	const points = (series: Schemas['DailyBreakdownPoint'][] | null | undefined) =>
		(series ?? []).map((point) => ({ date: shortDay(point.date), value: point.value }));
	return {
		subtitle,
		compared,
		labels: {
			summary: m.postmovo_insights_summary(),
			top: m.analytics_top_posts(),
			performance: m.postmovo_report_section_performance(),
			views: m.analytics_views(),
			engagement: m.analytics_summary_engagement(),
			notAvailable: m.common_not_available(),
			noData: m.analytics_waiting_description(),
			page: (current, total) => m.postmovo_report_page({ page: current, total })
		},
		kpis,
		series: [
			{ label: m.analytics_views(), points: points(overview?.trends?.visibility) },
			{ label: m.analytics_summary_followers(), points: points(overview?.trends?.followers) }
		],
		posts: posts.map((post) => ({
			meta: dotted([
				accountName(post.account_id) || getPlatformName(post.platform),
				formatDay(post.published_at)
			]),
			text: post.title || post.excerpt,
			views: post.visibility ? compact(post.visibility.value) : '–',
			engagement: compact(post.engagement)
		})),
		table: {
			head: [
				m.common_channel(),
				m.common_posts(),
				m.analytics_summary_followers(),
				m.analytics_summary_engagement(),
				m.analytics_views(),
				m.analytics_engagement_rate()
			],
			rows: (overview?.performance ?? []).map((row) => ({
				cells: [
					accountName(row.account_id) || row.username,
					compact(row.published),
					row.followers === undefined ? '–' : compact(row.followers),
					measured(row.engagement) || '–',
					measured(row.visibility) || '–',
					rateText(engagementRate(row.rated_engagement, row.rated_visibility)) || '–'
				]
			}))
		}
	};
}
