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

// Settles once the comments on screen are up to date.
async function refresh(workspaceId: string) {
	void queryClient.invalidateQueries({ queryKey: inboxQueryKeys.summary(workspaceId) });
	void queryClient.invalidateQueries({ queryKey: scorecardQueryKey(workspaceId) });
	await queryClient.invalidateQueries({ queryKey: inboxQueryKeys.engagementRoot(workspaceId) });
}

// The network answers a few seconds after a reply is queued. One it refuses
// comes back as unanswered.
const replySettledMs = 8_000;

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
	// Queueing a reply marked the comment answered.
	await refresh(workspaceId);
	if (action === 'reply') setTimeout(() => void refresh(workspaceId), replySettledMs);
	return { ok: true };
}

// Marks comments answered (read) or brings them back as unanswered.
export async function markAnswered(
	workspaceId: string,
	ids: readonly string[],
	answered: boolean
): Promise<ActionResult> {
	return setState(workspaceId, { ids: [...ids], read: answered });
}

async function setState(
	workspaceId: string,
	change: { ids: string[]; read?: boolean; discard_reply?: boolean }
): Promise<ActionResult> {
	try {
		const { error, response } = await client.POST('/engagement/state', {
			body: { workspace_id: workspaceId, ...change }
		});
		if (error) return { ok: false, error: { ...error, status: response.status } };
		return { ok: true };
	} catch (error) {
		return { ok: false, error };
	} finally {
		void refresh(workspaceId);
	}
}

// Throws away the answer an app wrote for a comment.
export async function discardPreparedReply(workspaceId: string, id: string): Promise<ActionResult> {
	return setState(workspaceId, { ids: [id], discard_reply: true });
}

// Marks every waiting comment or mention answered, also those not loaded yet.
// Returns the ones it changed, so they can be brought back.
export async function markAllAnswered(
	workspaceId: string,
	kind: 'comment' | 'mention',
	accountId: string
): Promise<{ ok: true; ids: string[] } | { ok: false; error: unknown }> {
	try {
		const { data, error, response } = await client.POST('/engagement/read', {
			body: { workspace_id: workspaceId, kind, account_id: accountId || undefined }
		});
		if (error) return { ok: false, error: { ...error, status: response.status } };
		return { ok: true, ids: data.ids ?? [] };
	} catch (error) {
		return { ok: false, error };
	} finally {
		void refresh(workspaceId);
	}
}
