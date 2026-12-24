// PostMovo fork: a sent post's numbers from Insights, as Buffer shows them
// under each sent post (views, likes, comments and engagement rate) and as
// the Posts table and the post details list them.

export type PostNumbers = {
	views?: number;
	likes?: number;
	comments?: number;
	shares?: number;
	saves?: number;
	clicks?: number;
	impressions?: number;
	reach?: number;
	engagement?: number;
};

type ContentNumbers = {
	rendition_id?: string;
	engagement?: number;
	metrics?: Record<string, number> | null;
};

// Each sent destination's numbers by rendition, from analytics overview pages.
export function numbersByRendition(
	pages: readonly { content?: readonly ContentNumbers[] | null }[]
): Map<string, PostNumbers> {
	const byRendition = new Map<string, PostNumbers>();
	for (const part of pages) {
		for (const content of part.content ?? []) {
			if (!content.rendition_id) continue;
			byRendition.set(content.rendition_id, {
				views: content.metrics?.views,
				likes: content.metrics?.likes,
				comments: content.metrics?.comments,
				shares: content.metrics?.shares,
				saves: content.metrics?.saves,
				clicks: content.metrics?.clicks,
				impressions: content.metrics?.impressions,
				reach: content.metrics?.reach,
				engagement: content.engagement
			});
		}
	}
	return byRendition;
}

// Engagements per view, or per impression where the network counts those, as
// Insights does. Undefined while the post has neither.
export function engagementRate(numbers: PostNumbers): number | undefined {
	const seen = numbers.impressions || numbers.views;
	if (!seen || numbers.engagement === undefined) return undefined;
	return numbers.engagement / seen;
}

/** Every number a post can have, in reading order: who saw it, then what they did. */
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
export type NumberKey = (typeof numberKeys)[number];

/** The numbers at least one network reported. */
export function reportedKeys(numbers: PostNumbers): NumberKey[] {
	return numberKeys.filter((key) => numbers[key] !== undefined);
}

/** The few a card shows. A network that counts impressions has no views. */
export function cardKeys(numbers: PostNumbers): NumberKey[] {
	const seen =
		numbers.views === undefined && numbers.impressions !== undefined ? 'impressions' : 'views';
	return [seen, 'likes', 'comments', 'shares'];
}
