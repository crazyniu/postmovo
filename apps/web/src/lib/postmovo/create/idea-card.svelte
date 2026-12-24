<script lang="ts">
	// One idea on the board or in the gallery. A click anywhere opens it.
	import { createQuery } from '@tanstack/svelte-query';
	import { mediaMetadataQueryOptions, type ScratchpadItem } from '@openpost/query-catalog';
	import * as CardGrid from '@openpost/ui/components/card-grid';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import MediaThumbnail from '#lib/components/media-thumbnail.svelte';
	import { m } from '#lib/paraglide/messages.js';
	import { mediaQueryAPI } from '#lib/query/media.ts';
	import TagChip from '../tags/tag-chip.svelte';
	import type { Tag } from '../tags/tags.ts';
	import { ideaSummary } from './board.ts';

	let {
		item,
		group = '',
		tags = [],
		draggable = false,
		dragging = false,
		dropBefore = false,
		onopen,
		ondragstart,
		ondragend
	}: {
		item: ScratchpadItem;
		group?: string;
		tags?: readonly Tag[];
		draggable?: boolean;
		dragging?: boolean;
		/** A dragged idea would land above this one. */
		dropBefore?: boolean;
		onopen: () => void;
		ondragstart?: (event: DragEvent) => void;
		ondragend?: () => void;
	} = $props();

	const summary = $derived(ideaSummary(item));
	const media = createQuery(() =>
		mediaMetadataQueryOptions(mediaQueryAPI, item.workspace_id, (item.media_ids ?? []).slice(0, 1))
	);
	const cover = $derived(media.data?.media?.[0]);
</script>

<CardGrid.Item
	data-idea={item.id}
	data-dragging={dragging || undefined}
	data-drop-before={dropBefore || undefined}
	{draggable}
	{ondragstart}
	{ondragend}
>
	{#if cover}
		<div data-slot="card-picture">
			<MediaThumbnail
				item={{ ...cover, url: cover.url ?? '', mime_type: cover.mime_type ?? '' }}
				class="size-full object-cover"
			/>
		</div>
	{/if}
	<button
		type="button"
		data-cover
		dir="auto"
		class="line-clamp-2 text-start font-medium break-words"
		onclick={onopen}>{summary.title || m.scratchpad_untitled()}</button
	>
	{#if summary.body}
		<p dir="auto" class="line-clamp-3 break-words text-muted-foreground">{summary.body}</p>
	{/if}
	{#if tags.length}
		<div class="flex flex-wrap gap-1">
			{#each tags as tag (tag.id)}<TagChip name={tag.name} color={tag.color} />{/each}
		</div>
	{/if}
	{#if item.publication_id || group}
		<p class="mt-auto flex flex-wrap items-center gap-x-3 gap-y-1 text-muted-foreground">
			{#if group}
				<span class="inline-flex min-w-0 items-center gap-1"
					><ThemeIcon role="folder" class="size-3.5" /><span class="truncate">{group}</span></span
				>
			{/if}
			{#if item.publication_id}
				<span class="inline-flex items-center gap-1"
					><ThemeIcon role="publications" class="size-3.5" />{m.postmovo_ideas_made_post()}</span
				>
			{/if}
		</p>
	{/if}
</CardGrid.Item>
