// PostMovo fork: a sent post's numbers from Insights, as Buffer shows them
// under each sent post: views, likes, comments and engagement rate.

export type PostNumbers = {
	views?: number;
	likes?: number;
	comments?: number;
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
				engagement: content.engagement
			});
		}
	}
	return byRendition;
}

// Engagements per view, or undefined while the post has no views.
export function engagementRate(numbers: PostNumbers): number | undefined {
	if (!numbers.views || numbers.engagement === undefined) return undefined;
	return numbers.engagement / numbers.views;
}
