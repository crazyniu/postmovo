// PostMovo fork: Community's comment actions over upstream's engagement
// endpoints. Replies carry a client operation id so a retry never posts twice.
import { inboxQueryKeys } from '@openpost/query-catalog';
import { client } from '#lib/api/client.ts';
import { inboxSendOperation } from '#lib/inbox-send-operation.ts';
import { scorecardQueryKey } from '#lib/postmovo/scorecard/scorecard.ts';
import { queryClient } from '#lib/query/client.ts';
import type { EngagementItem } from './community.ts';

export type CommentAction = 'reply' | 'hide';
export type ActionResult = { ok: true } | { ok: false; error: unknown };

function refresh(workspaceId: string) {
	void queryClient.invalidateQueries({ queryKey: inboxQueryKeys.engagementRoot(workspaceId) });
	void queryClient.invalidateQueries({ queryKey: inboxQueryKeys.summary(workspaceId) });
	void queryClient.invalidateQueries({ queryKey: scorecardQueryKey(workspaceId) });
}

export async function commentAction(
	actorId: string,
	workspaceId: string,
	item: Pick<EngagementItem, 'id'>,
	action: CommentAction,
	message = ''
): Promise<ActionResult> {
	const text = message.trim();
	const operation = await inboxSendOperation(
		actorId,
		workspaceId,
		`engagement:${item.id}:${action}`,
		text
	);
	try {
		const { error, response } = await client.POST('/engagement/{item_id}/actions', {
			params: { path: { item_id: item.id } },
			body: {
				workspace_id: workspaceId,
				action,
				client_operation_id: operation.id,
				message: action === 'reply' ? text : undefined
			}
		});
		if (error) return { ok: false, error: { ...error, status: response.status } };
	} catch (error) {
		return { ok: false, error };
	}
	operation.complete();
	// A reply answers the comment. It is out by now, so it counts as sent even
	// if the comment could not be marked.
	if (action === 'reply') await markAnswered(workspaceId, [item.id], true);
	else refresh(workspaceId);
	return { ok: true };
}

// Marks comments answered (read) or brings them back as unanswered.
export async function markAnswered(
	workspaceId: string,
	ids: readonly string[],
	answered: boolean
): Promise<ActionResult> {
	try {
		const { error, response } = await client.POST('/engagement/state', {
			body: { workspace_id: workspaceId, ids: [...ids], read: answered }
		});
		if (error) return { ok: false, error: { ...error, status: response.status } };
		return { ok: true };
	} catch (error) {
		return { ok: false, error };
	} finally {
		refresh(workspaceId);
	}
}
