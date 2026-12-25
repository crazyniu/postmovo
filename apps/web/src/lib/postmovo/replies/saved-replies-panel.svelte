<script lang="ts">
	// Settings › Saved replies: answers a workspace sends often. Community
	// offers them while a reply is written.
	import { createQuery } from '@tanstack/svelte-query';
	import { m } from '#lib/paraglide/messages.js';
	import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
	import ListPanel from '../kit/list-panel.svelte';
	import type { TableColumn } from '../kit/table.ts';
	import TextDrawer from '../kit/text-drawer.svelte';
	import { deleteReply, saveReply, savedRepliesQueryOptions, type SavedReply } from './api.ts';

	const workspaceId = $derived(workspaceCtx.currentWorkspace?.id ?? '');
	const canEdit = $derived(workspaceCtx.currentWorkspace?.can_edit === true);
	const replies = createQuery(() => savedRepliesQueryOptions(workspaceId));

	let drawerOpen = $state(false);
	let editing = $state.raw<SavedReply>();
	function edit(reply?: SavedReply) {
		editing = reply;
		drawerOpen = true;
	}

	const columns: TableColumn<SavedReply>[] = [
		{ id: 'title', label: m.workflows_sample_title(), cell: titleCell },
		{ id: 'reply', label: m.engagement_reply(), cell: replyCell, fill: true }
	];
</script>

{#snippet titleCell(reply: SavedReply)}
	<span class="block max-w-60 truncate font-medium">{reply.title}</span>
{/snippet}
{#snippet replyCell(reply: SavedReply)}
	<span class="block truncate text-muted-foreground"><bdi>{reply.body}</bdi></span>
{/snippet}

<ListPanel
	label={m.postmovo_replies_title()}
	note={m.postmovo_replies_intro()}
	icon="reply"
	rows={replies.data}
	failed={replies.error}
	loadFailed={m.postmovo_replies_load_failed()}
	onretry={() => void replies.refetch()}
	{columns}
	rowId={(reply) => reply.id}
	rowName={(reply) => reply.title}
	matches={(reply, search) => `${reply.title}\n${reply.body}`.toLowerCase().includes(search)}
	newLabel={m.postmovo_replies_new()}
	onnew={canEdit ? () => edit() : undefined}
	onedit={canEdit ? edit : undefined}
	onremove={(reply) => deleteReply(workspaceId, reply.id)}
	removeHint={m.postmovo_replies_delete_description()}
	removeFailed={m.postmovo_replies_save_failed()}
	emptyTitle={m.postmovo_replies_empty()}
	emptyHint={m.postmovo_replies_empty_hint()}
	testId="saved-replies"
/>

<TextDrawer
	bind:open={drawerOpen}
	heading={editing ? m.postmovo_replies_edit() : m.postmovo_replies_new()}
	text={editing}
	textLabel={m.engagement_reply()}
	titlePlaceholder={m.postmovo_replies_title_placeholder()}
	textPlaceholder={m.postmovo_replies_body_placeholder()}
	maxlength={2000}
	saveFailed={m.postmovo_replies_save_failed()}
	onsave={(title, body) => saveReply(workspaceId, editing?.id ?? '', title, body.trim())}
	testId="reply-drawer"
/>
