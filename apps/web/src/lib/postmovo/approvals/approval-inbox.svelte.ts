// The posts waiting for this person's approval in one workspace, and what
// becomes of them. A decided post leaves the list at once; one that changed
// after it was sent stays and says so.
import { createQuery } from '@tanstack/svelte-query';
import {
	publicationReviewInboxQueryOptions,
	publicationReviewKeys,
	type PublicationReview
} from '@openpost/query-catalog';
import { client } from '#lib/api/client.ts';
import { apiProblem } from '#lib/errors.ts';
import { m } from '#lib/paraglide/messages.js';
import {
	captureQueryMutationSession,
	queryMutationSessionIsCurrent
} from '#lib/query/authorization-boundary.ts';
import { queryClient } from '#lib/query/client.ts';
import { publicationReviewQueryAPI } from '#lib/query/publication-reviews.ts';
import { ui } from '#lib/stores/ui.svelte.ts';
import { showToast } from '#lib/toast.ts';
import { approvedWords } from '../publish/approved-send.ts';
import { approveReviews } from './approve-reviews.ts';

export type ApprovalDecision = 'approved' | 'changes_requested';

export class ApprovalInbox {
	readonly query;
	/** Decided here; hidden until the next read confirms it. */
	#removed = $state.raw<ReadonlySet<string>>(new Set());
	/** The next read leaves these out, so they are kept to show why they were skipped. */
	#changed = $state.raw<readonly PublicationReview[]>([]);
	#left = false;
	busy = $state(false);
	/** Approved posts that could not be scheduled. */
	held = $state.raw<readonly string[]>([]);
	/** What else became of posts that were approved together. */
	notices = $state.raw<readonly string[]>([]);

	readonly items = $derived.by(() => {
		const listed = (this.query.data?.items ?? []).filter((item) => !this.#removed.has(item.id));
		const ids = new Set(listed.map((item) => item.id));
		return [...listed, ...this.#changed.filter((review) => !ids.has(review.id))];
	});
	readonly approvable = $derived(this.items.filter((review) => this.canDecide(review)));

	constructor(readonly workspaceId: string) {
		this.query = createQuery(() =>
			publicationReviewInboxQueryOptions(publicationReviewQueryAPI, workspaceId)
		);
	}

	/** The page was left: what still arrives is not told any more. */
	dispose(): void {
		this.#left = true;
	}

	canDecide(review: PublicationReview): boolean {
		return review.current && !this.#changed.some((changed) => changed.id === review.id);
	}

	/** Throws when the server refuses; the caller says so where the choice was made. */
	async decide(
		review: PublicationReview,
		decision: ApprovalDecision,
		feedback: string
	): Promise<void> {
		const here = this.#scope();
		this.busy = true;
		try {
			const result = await client.PUT('/publications/{id}/reviews/{review_id}', {
				params: { path: { id: review.publication_id, review_id: review.id } },
				body: { expected_epoch: review.epoch, decision, feedback }
			});
			if (result.error) throw apiProblem(result);
			if (!here()) return;
			this.#removed = new Set([...this.#removed, review.id]);
			if (decision === 'changes_requested') showToast(m.review_changes_requested(), 'success');
			else if (result.data.problem) this.held = [...this.held, approvedWords(result.data)];
			else showToast(approvedWords(result.data), 'success');
		} finally {
			this.busy = false;
			void this.#reconcile();
		}
	}

	/** Approves several posts as they were sent and says what became of them. */
	async approve(reviews: readonly PublicationReview[]): Promise<void> {
		if (this.busy || reviews.length === 0) return;
		const here = this.#scope();
		this.busy = true;
		this.notices = [];
		const summary = await approveReviews(reviews, async (items) => {
			const result = await client.POST('/publication-reviews/approvals', {
				body: { workspace_id: this.workspaceId, items }
			});
			if (result.error) throw apiProblem(result);
			return result.data?.results ?? [];
		});
		this.busy = false;
		if (here()) {
			this.#removed = new Set([...this.#removed, ...summary.removed]);
			this.#changed = [
				...this.#changed,
				...reviews.filter((review) => summary.changed.has(review.id) && this.canDecide(review))
			];
			this.held = summary.held ? [m.review_inbox_held({ count: summary.held })] : [];
			this.notices = [
				summary.alreadyDecided
					? m.review_inbox_already_decided({ count: summary.alreadyDecided })
					: '',
				summary.unavailable ? m.review_inbox_unavailable({ count: summary.unavailable }) : '',
				summary.failed ? m.review_inbox_failed_items({ count: summary.failed }) : ''
			].filter(Boolean);
		}
		await this.#reconcile();
	}

	#scope(): () => boolean {
		const session = captureQueryMutationSession();
		return () => !this.#left && queryMutationSessionIsCurrent(session);
	}

	async #reconcile(): Promise<void> {
		ui.invalidatePublications(
			{ workspaceId: this.workspaceId, scopes: ['activity', 'calendar', 'drafts'] },
			{ immediate: true }
		);
		await queryClient.invalidateQueries({ queryKey: publicationReviewKeys.all(this.workspaceId) });
	}
}
