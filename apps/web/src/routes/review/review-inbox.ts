import type { components } from '@openpost/api-contract';

export type ApprovalRequest = components['schemas']['PublicationReviewApprovalItem'];
/** What this reads of the server's result for one item. */
export type ApprovalResult = Pick<
	components['schemas']['PublicationReviewApprovalResult'],
	'review_id' | 'outcome'
> & { review?: { problem?: string } };

/** Each approval also schedules its post, so a request stays a few seconds long. */
const approvalChunkSize = 20;

export type ApprovalSummary = {
	/** Review IDs that leave the inbox: approved, already decided, or no longer available. */
	removed: Set<string>;
	/** Review IDs whose post changed after it was sent; they stay and need sending again. */
	changed: Set<string>;
	approved: number;
	/** Approved posts that could not be scheduled and stay drafts. */
	held: number;
	alreadyDecided: number;
	unavailable: number;
	/** Items with no result because their request failed; they stay for a retry. */
	failed: number;
};

/** Approves each review at the epoch it was shown with and reports every item's outcome. */
export async function approveReviews(
	reviews: readonly { id: string; publication_id: string; epoch: number }[],
	send: (items: ApprovalRequest[]) => Promise<ApprovalResult[]>
): Promise<ApprovalSummary> {
	const summary: ApprovalSummary = {
		removed: new Set(),
		changed: new Set(),
		approved: 0,
		held: 0,
		alreadyDecided: 0,
		unavailable: 0,
		failed: 0
	};
	for (let start = 0; start < reviews.length; start += approvalChunkSize) {
		const chunk = reviews.slice(start, start + approvalChunkSize);
		let results: ApprovalResult[] = [];
		try {
			results = await send(
				chunk.map((review) => ({
					publication_id: review.publication_id,
					review_id: review.id,
					expected_epoch: review.epoch
				}))
			);
		} catch {
			results = [];
		}
		const byReview = new Map(results.map((result) => [result.review_id, result.outcome]));
		summary.held += results.filter((result) => result.review?.problem).length;
		for (const review of chunk) {
			const outcome = byReview.get(review.id);
			if (outcome === 'changed') summary.changed.add(review.id);
			else if (outcome) summary.removed.add(review.id);
			if (outcome === 'approved') summary.approved += 1;
			else if (outcome === 'already_decided') summary.alreadyDecided += 1;
			else if (outcome === 'unavailable') summary.unavailable += 1;
			else if (!outcome) summary.failed += 1;
		}
	}
	return summary;
}
