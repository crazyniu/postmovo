// Answering comments: the one open reply box with what is written in it, the
// replies on their way, and the other things that can be done with a comment.
import { tick } from 'svelte';
import { SvelteMap } from 'svelte/reactivity';
import { toUserMessage } from '#lib/errors.ts';
import { m } from '#lib/paraglide/messages.js';
import { showToast } from '#lib/toast.ts';
import {
	commentAction,
	discardPreparedReply,
	markAllAnswered,
	markAnswered,
	type ActionResult
} from './actions.ts';
import { isUnanswered, preparedReply, type EngagementItem } from './community.ts';

type Task = 'reply' | 'answered' | 'discard';

export function createReplying(context: () => { actorId: string; workspaceId: string }) {
	// The comment something is written for; without one the box stands under the
	// first that waits.
	let writingFor = $state('');
	let draft = $state('');
	let field = $state<HTMLTextAreaElement | null>(null);
	let task = $state<{ id: string; kind: Task } | null>(null);
	const sent = new SvelteMap<string, string>();

	const failed = (result: ActionResult) => {
		if (!result.ok) showToast(toUserMessage(result.error, m.engagement_action_failed()), 'error');
		return !result.ok;
	};
	async function run<Result extends ActionResult>(
		id: string,
		kind: Task,
		work: () => Promise<Result>
	): Promise<Result | null> {
		if (task) return null;
		task = { id, kind };
		const result = await work();
		task = null;
		return failed(result) ? null : result;
	}
	// A reply the network refused is here to start from.
	const refused = (item: EngagementItem) =>
		isUnanswered(item) && !item.replied_at ? (sent.get(item.id) ?? '') : '';

	return {
		get writingFor() {
			return writingFor;
		},
		get draft() {
			return draft;
		},
		set draft(text: string) {
			draft = text;
		},
		get field() {
			return field;
		},
		set field(node: HTMLTextAreaElement | null) {
			field = node;
		},
		get busy() {
			return task !== null;
		},
		isRunning: (id: string, kind: Task) => task?.id === id && task.kind === kind,
		/** A reply sent from here, shown until the network has taken it. */
		sentTo: (item: EngagementItem) => (isUnanswered(item) ? undefined : sent.get(item.id)),
		/** What is written belongs to this comment, also when another becomes the first. */
		keep(item: EngagementItem) {
			writingFor = item.id;
		},
		/** A saved reply fills an empty box, or follows what is already written. */
		insert(item: EngagementItem, text: string) {
			writingFor = item.id;
			draft = draft.trim() ? `${draft.trimEnd()} ${text}` : text;
		},
		async start(item: EngagementItem) {
			if (writingFor !== item.id) draft = refused(item) || preparedReply(item);
			writingFor = item.id;
			await tick();
			field?.focus();
		},
		clear() {
			writingFor = '';
			draft = '';
		},
		async send(item: EngagementItem, text = draft.trim()) {
			if (!text) return;
			const { actorId, workspaceId } = context();
			const done = await run(item.id, 'reply', () =>
				commentAction(actorId, workspaceId, item, 'reply', text)
			);
			if (!done) return;
			sent.set(item.id, text);
			// What is being written under another comment stays.
			if (writingFor && writingFor !== item.id) return;
			draft = '';
			writingFor = '';
		},
		discard: (item: EngagementItem) =>
			run(item.id, 'discard', () => discardPreparedReply(context().workspaceId, item.id)),
		toggleAnswered: (item: EngagementItem) =>
			run(item.id, 'answered', () =>
				markAnswered(context().workspaceId, [item.id], isUnanswered(item))
			),
		/** Everything that waits, also what is not loaded yet; it can be undone. */
		async answerAll(kind: 'comment' | 'mention', accountId: string) {
			const { workspaceId } = context();
			if (task) return;
			task = { id: '', kind: 'answered' };
			const result = await markAllAnswered(workspaceId, kind, accountId);
			task = null;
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
