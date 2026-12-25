// What the charts of the Analytics page draw, worked out from the posts' groups
// the overview comes with: by network and day, by format and by hour.
import type { components } from '#lib/api/types.js';
import { getPlatformKey } from '#lib/utils.ts';
import { engagementRate } from './insights.ts';

type Schemas = components['schemas'];
export type PostDay = Schemas['PostDay'];
export type PostFormat = Schemas['PostFormat'];
export type PostHour = Schemas['PostHour'];
export type EngagementPace = Schemas['EngagementPace'];
type Group = Pick<
	PostDay,
	'published' | 'metrics' | 'engagement' | 'rated_engagement' | 'rated_visibility' | 'visibility'
>;
type Measured = { value: number; measured: number };

/** What people did with a post, then how often it was shown: the two have scales of their own. */
export const reactionKeys = ['likes', 'comments', 'shares', 'saves', 'clicks'] as const;
export const audienceKeys = ['views', 'impressions', 'reach'] as const;
export const metricKeys = [...reactionKeys, ...audienceKeys] as const;
export type MetricKey = (typeof metricKeys)[number];

/** A number over a group; undefined when no network reported it. */
export function metricOf(group: Group, key: MetricKey): number | undefined {
	const metric = group.metrics[key];
	return metric && metric.measured > 0 ? metric.value : undefined;
}

const nothing: Measured = { value: 0, measured: 0 };
const plus = (a: Measured, b: Measured): Measured => ({
	value: a.value + b.value,
	measured: a.measured + b.measured
});

/** Several groups as one. */
export function together(groups: readonly Group[]): Group {
	const total: Group = {
		published: 0,
		metrics: {},
		engagement: nothing,
		rated_engagement: nothing,
		rated_visibility: nothing,
		visibility: nothing
	};
	for (const group of groups) {
		total.published += group.published;
		total.engagement = plus(total.engagement, group.engagement);
		total.rated_engagement = plus(total.rated_engagement, group.rated_engagement);
		total.rated_visibility = plus(total.rated_visibility, group.rated_visibility);
		total.visibility = plus(total.visibility, group.visibility);
		for (const key of metricKeys) {
			const metric = group.metrics[key];
			if (metric) total.metrics[key] = plus(total.metrics[key] ?? nothing, metric);
		}
	}
	return total;
}

export const rateOf = (group: Group) =>
	engagementRate(group.rated_engagement, group.rated_visibility);

function grouped<Key, Item>(items: readonly Item[], keyOf: (item: Item) => Key): Map<Key, Item[]> {
	const groups = new Map<Key, Item[]>();
	for (const item of items) {
		const key = keyOf(item);
		const group = groups.get(key);
		if (group) group.push(item);
		else groups.set(key, [item]);
	}
	return groups;
}

export type PlatformTotal = { platform: string; total: Group };

/** Every network with posts, the one with the most first. */
export function byPlatform(days: readonly PostDay[]): PlatformTotal[] {
	return [...grouped(days, (day) => getPlatformKey(day.platform))]
		.map(([platform, items]) => ({ platform, total: together(items) }))
		.sort((a, b) => b.total.published - a.total.published || a.platform.localeCompare(b.platform));
}

/** The numbers at least one network reported, in their fixed order. */
export function reportedMetrics(days: readonly PostDay[]): MetricKey[] {
	return metricKeys.filter((key) => days.some((day) => metricOf(day, key) !== undefined));
}

const dayMs = 86_400_000;
const dayNumber = (day: string) => Math.round(Date.parse(`${day}T00:00:00Z`) / dayMs);
const dayOf = (number: number) => new Date(number * dayMs).toISOString().slice(0, 10);

export type StepLength = 'day' | 'week' | 'month';
type DaysOf<Day> = { start: string; days: Day[] };
export type Step = DaysOf<PostDay> & { total: Group };

/** How long a step of a range is, so a chart has about four to sixteen of them. */
export function stepLength(range: { start: string; end: string }): StepLength {
	const days = dayNumber(range.end) - dayNumber(range.start) + 1;
	if (days <= 14) return 'day';
	return days <= 112 ? 'week' : 'month';
}

/** The range in steps from its first day on, each with its days, the empty ones too. */
export function inSteps<Day extends { date: string }>(
	days: readonly Day[],
	range: { start: string; end: string },
	length: StepLength = stepLength(range)
): DaysOf<Day>[] {
	const first = dayNumber(range.start);
	const last = dayNumber(range.end);
	const starts: string[] = [];
	if (length === 'month') {
		const month = new Date(`${range.start.slice(0, 7)}-01T00:00:00Z`);
		while (month.getTime() <= last * dayMs) {
			starts.push(starts.length ? month.toISOString().slice(0, 10) : range.start);
			month.setUTCMonth(month.getUTCMonth() + 1);
		}
	} else {
		for (let day = first; day <= last; day += length === 'week' ? 7 : 1) starts.push(dayOf(day));
	}
	const steps = starts.map((start): DaysOf<Day> => ({ start, days: [] }));
	for (const day of days) {
		// What came on the first evening can stand before a range that starts at a time of day.
		const step = steps.findLast((candidate) => candidate.start <= day.date) ?? steps[0];
		step?.days.push(day);
	}
	return steps;
}

export function overTime(
	days: readonly PostDay[],
	range: { start: string; end: string },
	length?: StepLength
): Step[] {
	return inSteps(days, range, length).map((step) => ({ ...step, total: together(step.days) }));
}

/** Engagement for each post of an hour of the week. */
export type HourScore = { weekday: number; hour: number; published: number; score: number };
export function hourScores(hours: readonly PostHour[]): HourScore[] {
	return hours.flatMap(({ weekday, hour, published, engagement }) =>
		engagement.measured > 0
			? [{ weekday, hour, published, score: engagement.value / engagement.measured }]
			: []
	);
}
export function bestHours(scores: readonly HourScore[], count = 3): HourScore[] {
	return scores
		.filter((hour) => hour.score > 0)
		.toSorted((a, b) => b.score - a.score || a.weekday - b.weekday || a.hour - b.hour)
		.slice(0, count);
}

export type FormatScore = {
	profile: string;
	published: number;
	rate: number | null;
	/** Above or below the average, as a share of it. */
	against: number | null;
	best: boolean;
};
type FormatComparison = { average: number | null; formats: FormatScore[] };
export function formatScores(formats: readonly PostFormat[]): FormatComparison {
	const average = rateOf(together(formats));
	const rated = formats
		.map((format) => ({
			profile: format.profile,
			published: format.published,
			rate: rateOf(format)
		}))
		.sort((a, b) => (b.rate ?? -1) - (a.rate ?? -1) || b.published - a.published);
	const measured = rated.filter((format) => format.rate !== null).length;
	return {
		average,
		formats: rated.map((format, index) => ({
			...format,
			against: average && format.rate !== null ? format.rate / average - 1 : null,
			best: index === 0 && measured > 1 && Boolean(format.rate)
		}))
	};
}

/** Posts a week, from few to many. */
export const paces = [
	{ id: '1', least: 1, label: '1' },
	{ id: '2', least: 2, label: '2–3' },
	{ id: '4', least: 4, label: '4–6' },
	{ id: '7', least: 7, label: '7–10' },
	{ id: '11', least: 11, label: '11+' }
] as const;
export type PaceID = (typeof paces)[number]['id'];
export type PlatformPace = {
	platform: string;
	rates: Map<PaceID, number>;
	best: { pace: PaceID; rate: number };
};

/** How each network did in weeks with few and with many posts. Networks without a rate are left out. */
export function rateByPace(
	days: readonly PostDay[],
	range: { start: string; end: string },
	atMost = 5
): PlatformPace[] {
	const weeks = overTime(days, range, 'week');
	return byPlatform(days)
		.flatMap(({ platform }): PlatformPace[] => {
			const byPace = new Map<PaceID, Group[]>();
			for (const week of weeks) {
				const total = together(
					week.days.filter((day) => getPlatformKey(day.platform) === platform)
				);
				const pace = paces.findLast((candidate) => total.published >= candidate.least);
				if (pace) byPace.set(pace.id, [...(byPace.get(pace.id) ?? []), total]);
			}
			const rates = new Map<PaceID, number>();
			for (const [pace, groups] of byPace) {
				const rate = rateOf(together(groups));
				if (rate !== null) rates.set(pace, rate);
			}
			const [best] = [...rates].sort((a, b) => b[1] - a[1]);
			return best ? [{ platform, rates, best: { pace: best[0], rate: best[1] } }] : [];
		})
		.slice(0, atMost);
}

/** After how many hours a post has this share of its engagement. */
export function hoursUntil(pace: readonly EngagementPace[], share: number): number | undefined {
	return pace.find((step) => step.share >= share)?.hours;
}

/** A change against the period before, as a share of it; null when that had nothing. */
export function changeSince(now: number | null, before: number | null | undefined): number | null {
	return now === null || !before ? null : now / before - 1;
}
