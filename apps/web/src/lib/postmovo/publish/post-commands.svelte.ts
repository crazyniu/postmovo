// Everything that can be done with a post from the Posts page: in its "…" menu,
// in its details and with several posts at once. The questions some of it asks
// first are in `post-command-dialogs.svelte`.
import { goto } from '$app/navigation';
import { client, type SocialAccount } from '#lib/api/client.ts';
import { resolveAppPath } from '#lib/app-path.ts';
import type { PlannableDraft } from '#lib/calendar/draft-plan.ts';
import type { ObjectMenuEntry } from '#lib/components/object-menu-entries.svelte';
import { createComposerPublicationClient } from '#lib/composer/publication-client.ts';
import type { DestructiveActionOutcome } from '#lib/destructive-action-outcome.ts';
import { requestDestructiveAction } from '#lib/destructive-action.ts';
import { toUserMessage } from '#lib/errors.ts';
import { m } from '#lib/paraglide/messages.js';
import {
	copyPublicationLink,
	draftToMend,
	duplicatePublicationAsDraft
} from '#lib/publications/post-actions.ts';
import { publicationDeleteKind, publicationMenuEntries } from '#lib/publications/post-menu.ts';
import {
	captureQueryMutationSession,
	queryMutationSessionIsCurrent
} from '#lib/query/authorization-boundary.ts';
import { showToast } from '#lib/toast.ts';
import { reconnectAction } from '../channels/reconnect.ts';
import { openComposerDialog } from '../composer/composer-modal.ts';
import { addToQueue, refreshPublishViews } from './api.ts';
import { deleteEach } from './delete-each.ts';
import {
	deleteFromEveryNetwork,
	networkDeleteMenuEntry,
	networksWithPosts,
	withNetworkDeleteEntry
} from './network-deletion.ts';
import { remedyFor, settlesItself } from './post-remedy.ts';
import { postName } from './post-title.ts';
import { awaitsVideoApproval } from './post-views.ts';
import type { Publication, Rendition } from './queue.ts';

interface Context {
	canEdit: boolean;
	account: (rendition: Rendition) => SocialAccount | undefined;
	accountName: (rendition: Rendition) => string;
	/** Opens a post's details. */
	open: (post: Publication) => void;
	/** Closes them once the post moved on. */
	close: (postId: string) => Promise<void>;
	/** Reads a post again that no list holds. */
	refresh: (post: Publication) => void;
	/** Opens the approval of a post, when it waits for this person's. */
	review: (post: Publication) => (() => void) | undefined;
}

/** The one thing that gets a post further, offered on its card and in its menu. */
export interface PostStep {
	id: 'review' | 'approve-video' | 'reconnect' | 'retry' | 'edit-retry';
	label: string;
	icon: Icon;
	run: () => void;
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
	/** Only here, or from the networks too. */
	deleteScope = $state<'here' | 'everywhere'>('here');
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
	async edit(post: Publication) {
		// The composer's address would be lost to the one the details leave behind.
		await this.#context().close(post.id);
		await openComposerDialog(postHref(post));
	}

	/** Every list reads the post's new state. */
	#refresh(post: Publication) {
		refreshPublishViews(post.workspace_id);
		this.#context().refresh(post);
	}

	next(post: Publication): PostStep | undefined {
		const { canEdit, account, open, review } = this.#context();
		const approval = review(post);
		if (approval) return { id: 'review', label: m.nav_review(), icon: 'check', run: approval };
		if (!canEdit || post.failure_dismissed_at) return undefined;
		const renditions = post.renditions ?? [];
		// Nothing goes out on a channel that is signed out; a planned post waits for it.
		const stopped = renditions.filter(
			(item) =>
				(item.status === 'failed' && !settlesItself(item)) ||
				(item.status === 'scheduled' && post.status === 'scheduled')
		);
		const signIn = stopped.map((item) => reconnectAction(account(item))).find(Boolean);
		if (signIn)
			return {
				id: 'reconnect',
				label: m.video_editor_gate_reconnect_cta(),
				icon: 'link',
				run: signIn
			};
		const again = renditions.filter((item) => remedyFor(item) === 'retry');
		if (again.length)
			return {
				id: 'retry',
				label: m.publication_delivery_retry(),
				icon: 'refresh',
				run: () => void this.retry(post, ...again)
			};
		const refused = renditions.find((item) => remedyFor(item) === 'edit');
		if (refused)
			return {
				id: 'edit-retry',
				label: m.publication_delivery_edit_retry(),
				icon: 'edit',
				run: () => void this.editAndRetry(post, refused)
			};
		if (renditions.some(awaitsVideoApproval))
			return { id: 'approve-video', label: m.nav_review(), icon: 'check', run: () => open(post) };
		return undefined;
	}

	async #run(name: string, post: Publication, work: () => Promise<object | void>, failure: string) {
		if (this.busy) return false;
		this.busy = `${name}:${post.id}`;
		try {
			await work();
			return true;
		} catch (cause) {
			showToast(toUserMessage(cause, failure), 'error');
			return false;
		} finally {
			// Also after a refusal: the post may stand differently than it was shown.
			this.#refresh(post);
			this.busy = '';
		}
	}

	#moved(post: Publication, message: string) {
		void this.#context().close(post.id);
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
	async retry(post: Publication, ...renditions: readonly Rendition[]) {
		const composer = createComposerPublicationClient(post.workspace_id);
		const done = await this.#run(
			'retry',
			post,
			async () => {
				for (const { social_account_id, target_key } of renditions)
					await composer.retry(post.id, social_account_id, target_key);
			},
			m.activity_delivery_failed()
		);
		if (done) showToast(m.publication_delivery_retry_queued(), 'success');
	}
	/** A refused post can't pass again: this edits a copy for the accounts that did not get it. */
	async editAndRetry(post: Publication, rendition: Rendition) {
		const outcome = await draftToMend(post, rendition.id, {
			idempotencyKey: this.#edits.of(rendition.id)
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
		this.#refresh(post);
		void this.#context().close(post.id);
		showToast(m.activity_dismissed_failed(), 'success', {
			actionLabel: m.common_undo(),
			onAction: () =>
				void client
					.DELETE('/publications/{id}/failure-dismissal', path)
					.then(() => this.#refresh(post))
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
		void this.#context().close(post.id);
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
		this.deleteScope = 'here';
		void requestDestructiveAction(
			{ shiftKey: event.shiftKey && post.status === 'draft' },
			() => (this.deleteOpen = true),
			() => this.confirmDelete()
		);
	}
	deleteMany(posts: readonly Publication[]) {
		this.deleting = posts.filter((post) => this.deletable(post));
		this.deleteScope = 'here';
		if (this.deleting.length) this.deleteOpen = true;
	}
	async confirmDelete(): Promise<DestructiveActionOutcome> {
		const posts = this.deleting;
		const [first] = posts;
		if (!first) return { ok: false };
		const everywhere = this.deleteScope === 'everywhere';
		const session = captureQueryMutationSession();
		const { accountName } = this.#context();
		const { kept, causes } = await deleteEach(posts, async (post) => {
			if (everywhere) await deleteFromEveryNetwork(post, accountName);
			await createComposerPublicationClient(post.workspace_id).delete(post.id, post.revision);
			await this.#context().close(post.id);
		});
		if (!queryMutationSessionIsCurrent(session)) return { ok: true };
		refreshPublishViews(first.workspace_id);
		if (kept.length) {
			const reasons = causes.map((cause) => toUserMessage(cause, m.day_posts_delete_failed()));
			const refused = [...new Set(reasons)].slice(0, 3).join(' ');
			// Another try is only about the posts that are still there.
			this.deleting = kept;
			const count =
				kept.length === 1
					? m.postmovo_posts_delete_failed_one()
					: m.postmovo_posts_delete_some_failed({ count: kept.length });
			return { ok: false, message: posts.length === 1 ? refused : `${count}: ${refused}` };
		}
		this.deleting = [];
		if (posts.length > 1)
			return { ok: true, successMessage: m.postmovo_posts_deleted({ count: posts.length }) };
		const removed = !everywhere && publicationDeleteKind(first, true) === 'remove';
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
			onOpen: () => void (editable ? this.edit(post) : open(post)),
			onDuplicate: () => void this.duplicate(post),
			duplicating: this.busy === `duplicate:${post.id}`,
			onCopyLink: () => void copyPublicationLink(post),
			onDelete: (event) => this.delete(event, post),
			extra
		});
		// The question it asks offers the networks too, so it is not only about PostMovo.
		if (networksWithPosts([post]).deleting.length)
			entries = entries.map((entry) =>
				entry.id === 'delete' && entry.kind === 'item'
					? { ...entry, label: m.common_delete() }
					: entry
			);
		const step = this.next(post);
		if (step) entries = [{ kind: 'item', ...step }, ...entries];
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
