// Likes, hiding and deleting, shown at once. The network answers a moment
// later; when it refuses, the comment goes back to what it was.
import { SvelteMap } from 'svelte/reactivity';
import { toUserMessage } from '#lib/errors.ts';
import { m } from '#lib/paraglide/messages.js';
import { showToast } from '#lib/toast.ts';
import { getPlatformName } from '#lib/utils.ts';
import { commentAction, settled } from './actions.ts';
import type { EngagementItem } from './community.ts';

export type CommentChange = 'hide' | 'unhide' | 'delete' | 'like' | 'unlike';

function changed(item: EngagementItem, change: CommentChange): Partial<EngagementItem> {
	switch (change) {
		case 'hide':
		case 'unhide':
			return { hidden: change === 'hide', can_unhide: false };
		case 'delete':
			return { deleted_at: new Date().toISOString() };
		case 'like':
		case 'unlike': {
			const liked = change === 'like';
			return {
				liked,
				can_like: !liked,
				can_unlike: liked,
				like_count: item.like_count === undefined ? undefined : item.like_count + (liked ? 1 : -1)
			};
		}
	}
}

export function createCommentChanges(context: () => { actorId: string; workspaceId: string }) {
	const changes = new SvelteMap<string, Partial<EngagementItem>>();
	return {
		/** Whether the network has not answered about this comment yet. */
		pending: (item: EngagementItem) => changes.has(item.id),
		/** The comment with what was just done to it. */
		shown(item: EngagementItem): EngagementItem {
			const change = changes.get(item.id);
			return change ? { ...item, ...change } : item;
		},
		async make(item: EngagementItem, change: CommentChange) {
			if (changes.has(item.id)) return;
			const { actorId, workspaceId } = context();
			changes.set(item.id, changed(item, change));
			const result = await commentAction(actorId, workspaceId, item, change);
			if (!result.ok) {
				showToast(toUserMessage(result.error, m.engagement_action_failed()), 'error');
			} else if (result.jobId && (await settled(workspaceId, result.jobId)) === 'failed') {
				showToast(
					m.postmovo_comment_refused({ platform: getPlatformName(item.platform) }),
					'error'
				);
			}
			changes.delete(item.id);
		}
	};
}
export type CommentChanges = ReturnType<typeof createCommentChanges>;
