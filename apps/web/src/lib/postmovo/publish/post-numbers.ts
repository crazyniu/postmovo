// PostMovo fork: a sent post's numbers from Insights, as Buffer shows them
// under each sent post (views, likes, comments and shares) and as the Posts
// table and the post's details list them.

export type PostNumbers = {
	/** How often the post was seen: views, or impressions where its network counts those. */
	seen?: number;
	views?: number;
	likes?: number;
	comments?: number;
	shares?: number;
	saves?: number;
	clicks?: number;
	impressions?: number;
	reach?: number;
	/** Likes, comments and the like, where the network also tells how often the post was seen. */
	engagement?: number;
	/** Milliseconds all viewers together watched. */
	watchTime?: number;
	/** Milliseconds one view lasted. */
	viewDuration?: number;
	/** How much of the video one view covered, in hundredths of a percent. */
	viewedPart?: number;
	videoViews?: number;
	pinClicks?: number;
	subscribers?: number;
};

type ContentNumbers = {
	rendition_id?: string;
	engagement?: number;
	visibility?: { value: number };
	metrics?: Record<string, number> | null;
};

/** What was measured among these, added up; undefined when nothing was. */
function sum(...values: (number | undefined)[]): number | undefined {
	const measured = values.filter((value) => value !== undefined);
	return measured.length ? measured.reduce((total, value) => total + value, 0) : undefined;
}

/** One destination's numbers. Networks name some of them differently. */
export function contentNumbers(content: ContentNumbers): PostNumbers {
	const metrics: Partial<Record<string, number>> = content.metrics ?? {};
	const seen = content.visibility?.value ?? metrics.views ?? metrics.impressions;
	return {
		seen,
		views: metrics.views,
		likes: metrics.likes ?? metrics.reactions,
		comments: metrics.comments,
		// A repost or a quote passes the post on as a share does.
		shares: sum(metrics.shares ?? metrics.report_shares, metrics.reposts, metrics.quotes),
		saves: metrics.saves,
		clicks: metrics.clicks ?? metrics.outbound_clicks,
		impressions: metrics.impressions,
		reach: metrics.reach,
		engagement: seen === undefined ? undefined : content.engagement,
		watchTime: metrics.estimated_watch_time,
		viewDuration: metrics.average_view_duration,
		viewedPart: metrics.average_view_percentage,
		videoViews: metrics.video_views,
		pinClicks: metrics.pin_clicks,
		subscribers: metrics.subscribers_gained
	};
}

// Each sent destination's numbers by rendition, from analytics overview pages.
export function numbersByRendition(
	pages: readonly { content?: readonly ContentNumbers[] | null }[]
): Map<string, PostNumbers> {
	const byRendition = new Map<string, PostNumbers>();
	for (const part of pages) {
		for (const content of part.content ?? []) {
			if (content.rendition_id) byRendition.set(content.rendition_id, contentNumbers(content));
		}
	}
	return byRendition;
}

// Engagements per view, or per impression where the network counts those, as
// Insights does. Undefined while the post has neither.
export function engagementRate(numbers: PostNumbers): number | undefined {
	if (!numbers.seen || numbers.engagement === undefined) return undefined;
	return numbers.engagement / numbers.seen;
}

/** The Posts table's columns in reading order: who saw a post, then what they did. */
export const numberKeys = [
	'views',
	'impressions',
	'reach',
	'likes',
	'comments',
	'shares',
	'saves',
	'clicks'
] as const;

/** What a post's details list after how often it was seen. */
export const detailKeys = [
	'reach',
	'videoViews',
	'watchTime',
	'viewDuration',
	'viewedPart',
	'likes',
	'comments',
	'shares',
	'saves',
	'clicks',
	'pinClicks',
	'subscribers'
] as const;
export type NumberKey = 'seen' | (typeof numberKeys)[number] | (typeof detailKeys)[number];

/** The given numbers that at least one network reported. */
export function reportedKeys<Key extends NumberKey>(
	numbers: PostNumbers,
	keys: readonly Key[]
): Key[] {
	return keys.filter((key) => numbers[key] !== undefined);
}

/** The numbers of the Posts table, in its order. */
export const tableKeys = [
	'likes',
	'comments',
	'shares',
	'saves',
	'clicks',
	'views',
	'impressions'
] as const;

/** What a card has room for: the first numbers that say something. */
const cardKeys = ['seen', 'likes', 'comments', 'shares', 'saves', 'clicks', 'reach'] as const;
export const cardNumbers = (numbers: PostNumbers) =>
	cardKeys.filter((key) => (numbers[key] ?? 0) > 0).slice(0, 5);

// An average over several channels would need each channel's own count of views.
const averages: readonly NumberKey[] = ['viewDuration', 'viewedPart'];
const summed = ['seen', 'engagement', ...numberKeys, ...detailKeys] as const;

// A post's numbers across its destinations. A number stays undefined until one
// destination reports it, so a dash can stand for it instead of zero.
export function sumNumbers(
	renditionIds: readonly string[],
	byRendition: ReadonlyMap<string, PostNumbers>
): PostNumbers {
	const parts = renditionIds.flatMap((id) => byRendition.get(id) ?? []);
	const total: PostNumbers = {};
	for (const key of new Set(summed)) {
		const values = parts.flatMap((numbers) => numbers[key] ?? []);
		if (values.length === 0) continue;
		if (key !== 'engagement' && averages.includes(key) && values.length > 1) continue;
		total[key] = sum(...values);
	}
	return total;
}
