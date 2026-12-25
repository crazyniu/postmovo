<script lang="ts">
	// The questions a post's commands ask before they act.
	import PlanDraftDialog from '#lib/calendar/plan-draft-dialog.svelte';
	import * as RadioGroup from '@openpost/ui/components/radio-group';
	import DestructiveConfirmDialog from '#lib/components/destructive-confirm-dialog.svelte';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import { commaList } from '#lib/i18n.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { publicationDeleteKind, publicationPartlyOut } from '#lib/publications/post-menu.ts';
	import PostTagsDialog from '../tags/post-tags-dialog.svelte';
	import type { Tag } from '../tags/tags.ts';
	import { refreshPublishViews } from './api.ts';
	import { networksWithPosts } from './network-deletion.ts';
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
	// Posts that are out can go from their networks in the same step.
	const networks = $derived(networksWithPosts(commands.deleting));
	const choice = $derived(networks.deleting.length > 0);
	const everywhere = $derived(choice && commands.deleteScope === 'everywhere');
	const target = $derived(commands.offNetwork);
</script>

{#snippet scope(value: PostCommands['deleteScope'], label: string, hint: string)}
	<label data-slot="choice">
		<RadioGroup.Item {value} aria-label={label} />
		<span class="grid min-w-0">
			<span class="font-medium">{label}</span>
			<span class="text-muted-foreground">{hint}</span>
		</span>
	</label>
{/snippet}

<DestructiveConfirmDialog
	bind:open={commands.deleteOpen}
	title={removes && !choice
		? m.common_remove_from_openpost()
		: one
			? m.day_posts_delete_confirm()
			: m.postmovo_posts_delete_selected({ count: commands.deleting.length })}
	description={choice
		? m.postmovo_delete_where()
		: removes
			? m.publication_remove_description()
			: one
				? publicationPartlyOut(one)
					? m.postmovo_posts_delete_partly_out()
					: m.day_posts_delete_body()
				: m.postmovo_posts_delete_selected_body()}
	confirmLabel={everywhere
		? m.postmovo_delete_everywhere_confirm()
		: removes && !choice
			? m.common_remove_from_openpost()
			: undefined}
	onConfirm={() => commands.confirmDelete()}
>
	{#if choice}
		<RadioGroup.Root
			bind:value={commands.deleteScope}
			data-slot="choice-list"
			class="gap-0"
			aria-label={m.postmovo_delete_where()}
		>
			{@render scope('here', m.postmovo_delete_here(), m.postmovo_delete_here_hint())}
			{@render scope(
				'everywhere',
				m.postmovo_delete_everywhere({ networks: commaList(networks.deleting) }),
				m.postmovo_delete_everywhere_hint()
			)}
		</RadioGroup.Root>
		{#if everywhere && networks.keeping.length}
			<InlineNotice
				tone="warning"
				message={m.postmovo_delete_everywhere_not({ networks: commaList(networks.keeping) })}
			/>
		{/if}
	{/if}
</DestructiveConfirmDialog>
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
