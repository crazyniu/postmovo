// PostMovo fork: Community's comment actions over upstream's engagement
// endpoints. Replies carry a client operation id so a retry never posts twice.
import { inboxQueryKeys } from '@openpost/query-catalog';
import { client } from '#lib/api/client.ts';
import { inboxSendOperation } from '#lib/inbox-send-operation.ts';
import { scorecardQueryKey } from '#lib/postmovo/scorecard/scorecard.ts';
import { queryClient } from '#lib/query/client.ts';
import type { EngagementItem } from './community.ts';

export type CommentAction = 'reply' | 'comment' | 'hide' | 'unhide' | 'delete' | 'like' | 'unlike';
export type ActionResult = { ok: true; jobId?: string } | { ok: false; error: unknown };

// Settles once the comments on screen are up to date.
async function refresh(workspaceId: string) {
	void queryClient.invalidateQueries({ queryKey: inboxQueryKeys.summary(workspaceId) });
	void queryClient.invalidateQueries({ queryKey: scorecardQueryKey(workspaceId) });
	await queryClient.invalidateQueries({ queryKey: inboxQueryKeys.engagementRoot(workspaceId) });
}

// When to look whether the network has answered; mostly it takes a second or two.
const checksAfterMs = [1_000, 2_000, 4_000, 8_000, 15_000];

// Waits for the network's answer to an action and brings the comments up to
// date with it. Without an answer in that time it is left to the server, which
// tells the person about a failure.
export async function settled(workspaceId: string, jobId: string): Promise<'done' | 'failed' | ''> {
	let outcome: 'done' | 'failed' | '' = '';
	for (const wait of checksAfterMs) {
		await new Promise((resolve) => setTimeout(resolve, wait));
		try {
			const { data } = await client.GET('/jobs/{id}', { params: { path: { id: jobId } } });
			if (data?.status === 'completed') outcome = 'done';
			if (data?.status === 'failed') outcome = 'failed';
		} catch {
			// The next look may get through.
		}
		if (outcome) break;
	}
	await refresh(workspaceId);
	return outcome;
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
	let jobId: string | undefined;
	try {
		const { data, error, response } = await client.POST('/engagement/{item_id}/actions', {
			params: { path: { item_id: item.id } },
			body: {
				workspace_id: workspaceId,
				action,
				client_operation_id: operation.id,
				message: text || undefined
			}
		});
		if (error) return { ok: false, error: { ...error, status: response.status } };
		jobId = data.job_id;
	} catch (error) {
		return { ok: false, error };
	}
	operation.complete();
	// Queueing a reply marked the comment answered; anything else shows once the
	// network took it.
	if (action === 'reply') await refresh(workspaceId);
	return { ok: true, jobId };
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
	accountIds: readonly string[]
): Promise<{ ok: true; ids: string[] } | { ok: false; error: unknown }> {
	try {
		const { data, error, response } = await client.POST('/engagement/read', {
			body: { workspace_id: workspaceId, kind, account_ids: [...accountIds] }
		});
		if (error) return { ok: false, error: { ...error, status: response.status } };
		return { ok: true, ids: data.ids ?? [] };
	} catch (error) {
		return { ok: false, error };
	} finally {
		void refresh(workspaceId);
	}
}
