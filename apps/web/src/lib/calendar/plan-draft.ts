import { apiProblem } from '#lib/errors.ts';
import { client } from '#lib/api/client.ts';
import type { components } from '#lib/api/types.js';
import { openPostQueryKeys, seedPublicationDetail } from '@openpost/query-catalog';
import { queryClient } from '#lib/query/client.ts';
import {
	captureQueryMutationSession,
	settleQueryMutationSession
} from '#lib/query/authorization-boundary.ts';
import { reconcileQueryMutation } from '#lib/query/mutation-reconciliation.ts';
import { ui } from '#lib/stores/ui.svelte.ts';
import { workspaceDateKeyFromISO } from '#lib/components/compose/schedule-timezone.ts';
import { m } from '#lib/paraglide/messages.js';
import type { PlannableDraft } from './draft-plan.ts';

type Publication = components['schemas']['PublicationResponse'];

/**
 * Sets a draft's tentative date. Sends only the schedule so the draft keeps
 * its status, content and destinations. Returns null when the session or
 * workspace changed before the response arrived.
 */
export async function planDraft(
	draft: Omit<PlannableDraft, 'title'>,
	scheduledAt: string,
	timeZone: string
): Promise<Publication | null> {
	const session = captureQueryMutationSession();
	const { data, error, response } = await client.PUT('/publications/{id}', {
		params: { path: { id: draft.id } },
		body: { expected_revision: draft.revision, scheduled_at: scheduledAt }
	});
	if (!settleQueryMutationSession(session, response)) return null;
	if (error || !data) throw apiProblem({ error });
	const reconciled = await reconcileQueryMutation(queryClient, session, {
		reconcile: () => seedPublicationDetail(queryClient, data, draft.workspaceId),
		invalidate: [
			{
				queryKey: openPostQueryKeys.publications.list(draft.workspaceId)
			}
		]
	});
	if (!reconciled) return null;
	ui.triggerRefresh({
		workspaceId: draft.workspaceId,
		scopes: ['calendar', 'drafts'],
		dateKeys: [draft.scheduledAt, scheduledAt]
			.map((value) => (value ? workspaceDateKeyFromISO(value, timeZone) : ''))
			.filter((value): value is string => Boolean(value))
	});
	return data;
}
