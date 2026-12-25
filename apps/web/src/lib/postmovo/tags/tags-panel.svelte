<script lang="ts">
	// Settings › Tags: the workspace's tags, and how many posts and ideas carry
	// each of them.
	import { createQuery } from '@tanstack/svelte-query';
	import { m } from '#lib/paraglide/messages.js';
	import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
	import ListPanel from '../kit/list-panel.svelte';
	import type { TableColumn } from '../kit/table.ts';
	import { deleteTag, tagsQueryOptions } from './api.ts';
	import TagChip from './tag-chip.svelte';
	import TagDrawer from './tag-drawer.svelte';
	import type { Tag } from './tags.ts';

	const workspaceId = $derived(workspaceCtx.currentWorkspace?.id ?? '');
	const canEdit = $derived(workspaceCtx.currentWorkspace?.can_edit === true);
	const tags = createQuery(() => tagsQueryOptions(workspaceId));

	let drawerOpen = $state(false);
	let editing = $state.raw<Tag>();
	function edit(tag?: Tag) {
		editing = tag;
		drawerOpen = true;
	}

	const columns: TableColumn<Tag>[] = [
		{ id: 'name', label: m.media_sort_name(), cell: nameCell, fill: true, by: (tag) => tag.name },
		{
			id: 'posts',
			label: m.common_posts(),
			text: (tag) => String(tag.post_count),
			by: (tag) => tag.post_count,
			end: true
		},
		{
			id: 'ideas',
			label: m.common_ideas(),
			text: (tag) => String(tag.idea_count),
			by: (tag) => tag.idea_count,
			end: true
		}
	];
</script>

{#snippet nameCell(tag: Tag)}<TagChip name={tag.name} color={tag.color} />{/snippet}

<ListPanel
	label={m.common_tags()}
	note={m.postmovo_tags_intro()}
	icon="tag"
	rows={tags.data}
	failed={tags.error}
	loadFailed={m.postmovo_tags_load_failed()}
	onretry={() => void tags.refetch()}
	{columns}
	rowId={(tag) => tag.id}
	rowName={(tag) => tag.name}
	matches={(tag, search) => tag.name.toLowerCase().includes(search)}
	newLabel={m.media_new_tag()}
	onnew={canEdit ? () => edit() : undefined}
	onedit={canEdit ? edit : undefined}
	onremove={(tag) => deleteTag(workspaceId, tag.id)}
	removeHint={m.postmovo_tags_delete_description()}
	removeFailed={m.postmovo_tags_save_failed()}
	emptyTitle={m.media_no_tags()}
	emptyHint={m.postmovo_tags_empty()}
	testId="tags-list"
/>

<TagDrawer bind:open={drawerOpen} {workspaceId} tags={tags.data ?? []} tag={editing} />
