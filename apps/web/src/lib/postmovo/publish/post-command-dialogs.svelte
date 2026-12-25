<script lang="ts">
	// The questions a post's commands ask before they act.
	import PlanDraftDialog from '#lib/calendar/plan-draft-dialog.svelte';
	import DestructiveConfirmDialog from '#lib/components/destructive-confirm-dialog.svelte';
	import { m } from '#lib/paraglide/messages.js';
	import { publicationDeleteKind, publicationPartlyOut } from '#lib/publications/post-menu.ts';
	import PostTagsDialog from '../tags/post-tags-dialog.svelte';
	import type { Tag } from '../tags/tags.ts';
	import { refreshPublishViews } from './api.ts';
	import NetworkDeleteDialog from './network-delete-dialog.svelte';
	import type { PostCommands } from './post-commands.svelte.ts';
	import { renditionSentTime, type Rendition } from './queue.ts';

	let {
		commands,
		workspaceId,
		timeZone,
		tags,
		tagIds,
		accountName,
		formatDateTime,
		onreconnect
	}: {
		commands: PostCommands;
		workspaceId: string;
		timeZone: string;
		tags: readonly Tag[];
		/** The tags of the post being tagged. */
		tagIds: readonly string[];
		accountName: (rendition: Rendition) => string;
		formatDateTime: (at: string | undefined) => string;
		/** Signs an account in again; omit where this person may not. */
		onreconnect?: (accountId: string) => void;
	} = $props();

	const one = $derived(commands.deleting.length === 1 ? commands.deleting[0] : undefined);
	const removes = $derived(Boolean(one && publicationDeleteKind(one, true) === 'remove'));
	const target = $derived(commands.offNetwork);
</script>

<DestructiveConfirmDialog
	bind:open={commands.deleteOpen}
	title={removes
		? m.common_remove_from_openpost()
		: one
			? m.day_posts_delete_confirm()
			: m.postmovo_posts_delete_selected({ count: commands.deleting.length })}
	description={removes
		? m.publication_remove_description()
		: one
			? publicationPartlyOut(one)
				? m.postmovo_posts_delete_partly_out()
				: m.day_posts_delete_body()
			: m.postmovo_posts_delete_selected_body()}
	confirmLabel={removes ? m.common_remove_from_openpost() : undefined}
	onConfirm={() => commands.confirmDelete()}
/>
<PostTagsDialog
	bind:open={commands.tagsOpen}
	{workspaceId}
	publicationId={commands.taggingId}
	{tags}
	{tagIds}
/>
<PlanDraftDialog bind:open={commands.planOpen} draft={commands.planning} {timeZone} />
<NetworkDeleteDialog
	bind:open={commands.offNetworkOpen}
	publication={target?.publication ?? null}
	rendition={target?.rendition ?? null}
	channelName={target ? accountName(target.rendition) : ''}
	when={target ? formatDateTime(renditionSentTime(target.publication, target.rendition)) : ''}
	onDeleted={() => target && refreshPublishViews(target.publication.workspace_id)}
	onReconnect={onreconnect && target
		? () => target && onreconnect(target.rendition.social_account_id)
		: undefined}
/>
