// What the approver asked to change, for as long as the post waits for it: the
// composer and the post's details show it above the post.
import { publicationReviewsQueryOptions, type PublicationReview } from '@openpost/query-catalog';
import { createQuery } from '@tanstack/svelte-query';
import { publicationReviewQueryAPI } from '#lib/query/publication-reviews.ts';

interface ReviewedPost {
	workspaceId: string;
	publicationId: string;
	reviewState?: string;
}

export function createRequestedChanges(post: () => ReviewedPost) {
	const waits = $derived(post().reviewState === 'changes_requested');
	const reviews = createQuery(() => {
		const { workspaceId, publicationId } = post();
		return {
			...publicationReviewsQueryOptions(publicationReviewQueryAPI, workspaceId, publicationId),
			enabled: waits && Boolean(workspaceId && publicationId)
		};
	});
	return {
		/** The latest answer with words in it; nothing once the post was sent again or approved. */
		get latest(): PublicationReview | undefined {
			const latest = waits ? reviews.data?.[0] : undefined;
			return latest?.decision === 'changes_requested' && latest.feedback?.trim()
				? latest
				: undefined;
		}
	};
}
