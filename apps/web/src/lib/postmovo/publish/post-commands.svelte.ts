// Everything that can be done with a post from the Posts page: in its "…" menu,
// in its details and with several posts at once. The questions some of it asks
// first are in `post-command-dialogs.svelte`.
import { goto } from '$app/navigation';
import { client } from '#lib/api/client.ts';
import { resolveAppPath } from '#lib/app-path.ts';
import type { PlannableDraft } from '#lib/calendar/draft-plan.ts';
import type { ObjectMenuEntry } from '#lib/components/object-menu-entries.svelte';
import { createComposerPublicationClient } from '#lib/composer/publication-client.ts';
import { unsentPart } from '#lib/delivery-presentation.ts';
import type { DestructiveActionOutcome } from '#lib/destructive-action-outcome.ts';
import { requestDestructiveAction } from '#lib/destructive-action.ts';
import { toUserMessage } from '#lib/errors.ts';
import { m } from '#lib/paraglide/messages.js';
import {
	copyPublicationLink,
	duplicatePublicationAsDraft
} from '#lib/publications/post-actions.ts';
import { publicationDeleteKind, publicationMenuEntries } from '#lib/publications/post-menu.ts';
import { showToast } from '#lib/toast.ts';
import { openComposerDialog } from '../composer/composer-modal.ts';
import { addToQueue, refreshPublishViews } from './api.ts';
import { networkDeleteMenuEntry, withNetworkDeleteEntry } from './network-deletion.ts';
import { postName } from './post-title.ts';
import type { Publication, Rendition } from './queue.ts';

interface Context {
	canEdit: boolean;
	accountName: (rendition: Rendition) => string;
	/** Opens a post's details. */
	open: (post: Publication) => void;
	/** Closes them once the post moved on. */
	close: (postId: string) => void;
}

export function postHref(post: Pick<Publication, 'id'>): string {
	return resolveAppPath(`/publications/${encodeURIComponent(post.id)}`);
}

/** One key for each thing repeated by an impatient click, so it happens once. */
class RetryKeys {
	#keys = new Map<string, string>();
	of(id: string): string {
		const key = this.#keys.get(id) ?? crypto.randomUUID();
		this.#keys.set(id, key);
		return key;
	}
	done(id: string) {
		this.#keys.delete(id);
	}
}

export class PostCommands {
	/** What runs now, such as `share:<post>`; empty when nothing does. */
	busy = $state('');

	deleting = $state.raw<readonly Publication[]>([]);
	deleteOpen = $state(false);
	planning = $state.raw<PlannableDraft | null>(null);
	planOpen = $state(false);
	taggingId = $state('');
	tagsOpen = $state(false);
	offNetwork = $state.raw<{ publication: Publication; rendition: Rendition } | null>(null);
	offNetworkOpen = $state(false);

	#context: () => Context;
	#copies = new RetryKeys();
	#edits = new RetryKeys();

	constructor(context: () => Context) {
		this.#context = context;
	}

	/** Posts the composer opens; any other shows its details. */
	editable(post: Publication): boolean {
		return (
			this.#context().canEdit &&
			(post.status === 'draft' || post.status === 'scheduled') &&
			!post.renditions?.some((rendition) => rendition.delivery !== undefined)
		);
	}
	edit(post: Publication) {
		this.#context().close(post.id);
		void openComposerDialog(postHref(post));
	}

	async #run(name: string, post: Publication, work: () => Promise<object | void>, failure: string) {
		if (this.busy) return false;
		this.busy = `${name}:${post.id}`;
		try {
			await work();
			refreshPublishViews(post.workspace_id);
			return true;
		} catch (cause) {
			showToast(toUserMessage(cause, failure), 'error');
			return false;
		} finally {
			this.busy = '';
		}
	}

	#moved(post: Publication, message: string) {
		this.#context().close(post.id);
		showToast(message, 'success');
	}

	async shareNow(post: Publication) {
		const composer = createComposerPublicationClient(post.workspace_id);
		const done = await this.#run(
			'share',
			post,
			() => composer.publishNow(post.id, post.revision),
			m.postmovo_publish_share_failed()
		);
		if (done) this.#moved(post, m.postmovo_publish_shared());
	}
	async queue(post: Publication) {
		const done = await this.#run(
			'queue',
			post,
			() => addToQueue(post),
			m.postmovo_publish_queue_failed()
		);
		if (done) this.#moved(post, m.postmovo_publish_queued());
	}
	/** The details stay open: another account may need the same, and they show how it went. */
	async retry(post: Publication, rendition: Rendition) {
		const composer = createComposerPublicationClient(post.workspace_id);
		const done = await this.#run(
			'retry',
			post,
			() => composer.retry(post.id, rendition.social_account_id, rendition.target_key),
			m.activity_delivery_failed()
		);
		if (done) showToast(m.publication_delivery_retry_queued(), 'success');
	}
	/** A refused post can't pass again: this edits a copy for the accounts that did not get it. */
	async editAndRetry(post: Publication, rendition: Rendition) {
		const outcome = await duplicatePublicationAsDraft(unsentPart(post, rendition.id), {
			idempotencyKey: this.#edits.of(rendition.id),
			failureMessage: m.publication_edit_retry_failed()
		});
		if (outcome.status === 'failed') showToast(outcome.message, 'error');
		if (outcome.status === 'created') await openComposerDialog(postHref(outcome.draft));
	}
	async dismissFailure(post: Publication) {
		const path = { params: { path: { id: post.id } } };
		const response = await client.POST('/publications/{id}/failure-dismissal', path);
		if (response.error) {
			showToast(toUserMessage(response.error, m.activity_dismiss_failed_error()), 'error');
			return;
		}
		refreshPublishViews(post.workspace_id);
		this.#context().close(post.id);
		showToast(m.activity_dismissed_failed(), 'success', {
			actionLabel: m.common_undo(),
			onAction: () =>
				void client
					.DELETE('/publications/{id}/failure-dismissal', path)
					.then(() => refreshPublishViews(post.workspace_id))
		});
	}
	async duplicate(post: Publication) {
		if (this.busy) return;
		this.busy = `duplicate:${post.id}`;
		try {
			const outcome = await duplicatePublicationAsDraft(post, {
				idempotencyKey: this.#copies.of(post.id)
			});
			if (outcome.status === 'failed') showToast(outcome.message, 'error');
			if (outcome.status === 'created') {
				this.#copies.done(post.id);
				refreshPublishViews(post.workspace_id);
				showToast(m.publication_draft_created(), 'success', {
					actionLabel: m.common_open_draft(),
					onAction: () => void openComposerDialog(postHref(outcome.draft))
				});
			}
		} finally {
			this.busy = '';
		}
	}

	plan(post: Publication) {
		this.planning = {
			id: post.id,
			workspaceId: post.workspace_id,
			revision: post.revision,
			title: postName(post) || m.common_untitled_post(),
			scheduledAt: post.scheduled_at ?? ''
		};
		this.#context().close(post.id);
		this.planOpen = true;
	}
	tag(post: Publication) {
		this.taggingId = post.id;
		this.tagsOpen = true;
	}
	deleteFromNetwork(post: Publication, rendition: Rendition) {
		this.offNetwork = { publication: post, rendition };
		this.offNetworkOpen = true;
	}

	deletable(post: Publication): boolean {
		return publicationDeleteKind(post, this.#context().canEdit) !== null;
	}
	/** Asks first; a draft goes at once with the Shift key held. */
	delete(event: MouseEvent, post: Publication) {
		this.deleting = [post];
		void requestDestructiveAction(
			{ shiftKey: event.shiftKey && post.status === 'draft' },
			() => (this.deleteOpen = true),
			() => this.confirmDelete()
		);
	}
	deleteMany(posts: readonly Publication[]) {
		this.deleting = posts.filter((post) => this.deletable(post));
		if (this.deleting.length) this.deleteOpen = true;
	}
	async confirmDelete(): Promise<DestructiveActionOutcome> {
		const posts = this.deleting;
		const [first] = posts;
		if (!first) return { ok: false };
		let deleted = 0;
		let refused = '';
		for (const post of posts) {
			try {
				await createComposerPublicationClient(post.workspace_id).delete(post.id, post.revision);
				this.#context().close(post.id);
				deleted += 1;
			} catch (cause) {
				refused = toUserMessage(cause, m.day_posts_delete_failed());
			}
		}
		refreshPublishViews(first.workspace_id);
		if (deleted < posts.length)
			return {
				ok: false,
				message:
					posts.length === 1
						? refused
						: posts.length - deleted === 1
							? m.postmovo_posts_delete_failed_one()
							: m.postmovo_posts_delete_some_failed({ count: posts.length - deleted })
			};
		this.deleting = [];
		if (deleted > 1)
			return { ok: true, successMessage: m.postmovo_posts_deleted({ count: deleted }) };
		const removed = publicationDeleteKind(first, true) === 'remove';
		return {
			ok: true,
			successMessage: removed ? m.publication_remove_success() : m.common_post_deleted()
		};
	}

	/** The "…" of a post, in every view. */
	menu(post: Publication): ObjectMenuEntry[] {
		const { canEdit, accountName, open } = this.#context();
		const editable = this.editable(post);
		const extra: ObjectMenuEntry[] = [];
		const add = (id: string, label: string, icon: Icon, run: () => void) =>
			extra.push({ kind: 'item', id, label, icon, run });
		if (editable) add('details', m.activity_view_details(), 'eye', () => open(post));
		if (canEdit && post.status === 'scheduled')
			add('share-now', m.postmovo_publish_share_now(), 'send', () => void this.shareNow(post));
		if (canEdit && post.status === 'draft') {
			if (post.renditions?.length)
				add('queue', m.postmovo_publish_add_to_queue(), 'time', () => void this.queue(post));
			add('plan', m.calendar_plan_draft_action(), 'calendar', () => this.plan(post));
		}
		if (canEdit) add('tags', m.common_tags(), 'tag', () => this.tag(post));
		if (!editable)
			add(
				'activity',
				m.postmovo_post_record_activity(),
				'history',
				() => void goto(postHref(post))
			);

		let entries = publicationMenuEntries(post, {
			canEdit,
			onOpen: () => (editable ? this.edit(post) : open(post)),
			onDuplicate: () => void this.duplicate(post),
			duplicating: this.busy === `duplicate:${post.id}`,
			onCopyLink: () => void copyPublicationLink(post),
			onDelete: (event) => this.delete(event, post),
			extra
		});
		if (!canEdit) return entries;
		// A post that is out can also be deleted from each network it is on.
		const out = (post.renditions ?? []).filter((rendition) => rendition.status === 'published');
		for (const rendition of out) {
			const entry = networkDeleteMenuEntry(rendition, () =>
				this.deleteFromNetwork(post, rendition)
			);
			if (entry?.kind !== 'item') continue;
			entries = withNetworkDeleteEntry(entries, {
				...entry,
				id: `delete-from-network:${rendition.id}`,
				label: out.length > 1 ? `${accountName(rendition)} · ${entry.label}` : entry.label
			});
		}
		return entries;
	}
}
type Icon = Extract<ObjectMenuEntry, { kind: 'item' }>['icon'];
