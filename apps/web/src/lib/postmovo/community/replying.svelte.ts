// Answering comments: the one open reply box, what is written for each comment,
// the replies on their way, and the other things that can be done with a comment.
import { tick } from 'svelte';
import { SvelteMap } from 'svelte/reactivity';
import { toUserMessage } from '#lib/errors.ts';
import { m } from '#lib/paraglide/messages.js';
import { showToast } from '#lib/toast.ts';
import { getPlatformName } from '#lib/utils.ts';
import {
	commentAction,
	discardPreparedReply,
	markAllAnswered,
	markAnswered,
	settled,
	type ActionResult
} from './actions.ts';
import { isUnanswered, preparedReply, type EngagementItem } from './community.ts';

export function createReplying(context: () => { actorId: string; workspaceId: string }) {
	// The comment or post something is written for; without one the box stands
	// under the first comment that waits, unless it was closed.
	let writingFor = $state('');
	let closed = $state(false);
	let field = $state<HTMLTextAreaElement | null>(null);
	let busy = $state(false);
	const drafts = new SvelteMap<string, string>();
	const sent = new SvelteMap<string, string>();

	const failed = (result: ActionResult) => {
		if (!result.ok) showToast(toUserMessage(result.error, m.engagement_action_failed()), 'error');
		return !result.ok;
	};
	async function run(work: () => Promise<ActionResult>): Promise<ActionResult> {
		if (busy) return { ok: false, error: null };
		busy = true;
		const result = await work();
		busy = false;
		failed(result);
		return result;
	}
	function write(key: string, text: string) {
		writingFor = key;
		drafts.set(key, text);
	}
	async function open(key: string) {
		writingFor = key;
		closed = false;
		await tick();
		field?.focus();
	}

	return {
		get writingFor() {
			return writingFor;
		},
		get closed() {
			return closed;
		},
		get field() {
			return field;
		},
		set field(node: HTMLTextAreaElement | null) {
			field = node;
		},
		get busy() {
			return busy;
		},
		/** A reply sent from here, shown until the network has taken it. */
		sentTo: (item: EngagementItem) => (isUnanswered(item) ? undefined : sent.get(item.id)),
		draftOf: (key: string) => drafts.get(key) ?? '',
		write,
		/** A saved reply fills an empty box, or follows what is already written. */
		insert(key: string, text: string) {
			const draft = drafts.get(key)?.trimEnd();
			write(key, draft ? `${draft} ${text}` : text);
		},
		async start(item: EngagementItem) {
			if (!drafts.get(item.id)) drafts.set(item.id, preparedReply(item));
			await open(item.id);
		},
		/** Opens the box for a new comment on a post. */
		startOnPost: open,
		/** Closes the box; what is written stays with its comment. */
		cancel() {
			writingFor = '';
			closed = true;
		},
		/** Another post is open now. */
		clear() {
			writingFor = '';
			closed = false;
		},
		async send(item: EngagementItem, text = drafts.get(item.id)?.trim()) {
			if (!text) return;
			const { actorId, workspaceId } = context();
			const done = await run(() => commentAction(actorId, workspaceId, item, 'reply', text));
			if (!done.ok) return;
			sent.set(item.id, text);
			drafts.delete(item.id);
			if (writingFor === item.id) writingFor = '';
			if (done.jobId && (await settled(workspaceId, done.jobId)) === 'failed') {
				// The refused text is here to start from; a notification tells the rest.
				sent.delete(item.id);
				if (!drafts.get(item.id)) drafts.set(item.id, text);
			}
		},
		/** A new comment on the post `item` is on. */
		async sendOnPost(key: string, item: EngagementItem) {
			const text = drafts.get(key)?.trim();
			if (!text) return;
			const { actorId, workspaceId } = context();
			const done = await run(() => commentAction(actorId, workspaceId, item, 'comment', text));
			if (!done.ok) return;
			drafts.delete(key);
			if (writingFor === key) writingFor = '';
			const platform = getPlatformName(item.platform);
			showToast(m.postmovo_comment_on_its_way({ platform }), 'success');
			if (done.jobId && (await settled(workspaceId, done.jobId)) === 'failed') {
				if (!drafts.get(key)) drafts.set(key, text);
				showToast(m.postmovo_comment_refused({ platform }), 'error');
			}
		},
		discard: (item: EngagementItem) =>
			run(() => discardPreparedReply(context().workspaceId, item.id)),
		toggleAnswered: (item: EngagementItem) =>
			run(() => markAnswered(context().workspaceId, [item.id], isUnanswered(item))),
		/** Everything that waits, also what is not loaded yet; it can be undone. */
		async answerAll(kind: 'comment' | 'mention', accountIds: readonly string[]) {
			const { workspaceId } = context();
			if (busy) return;
			busy = true;
			const result = await markAllAnswered(workspaceId, kind, accountIds);
			busy = false;
			if (!result.ok) {
				failed(result);
				return;
			}
			const { ids } = result;
			showToast(m.postmovo_community_answered_all({ count: ids.length }), 'success', {
				actionLabel: m.common_undo(),
				onAction: () => void markAnswered(workspaceId, ids, false)
			});
		}
	};
}
export type Replying = ReturnType<typeof createReplying>;
