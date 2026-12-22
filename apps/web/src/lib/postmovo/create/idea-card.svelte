<script lang="ts">
	// PostMovo fork: one idea on the board or in the gallery.
	import { createQuery } from '@tanstack/svelte-query';
	import { mediaMetadataQueryOptions, type ScratchpadItem } from '@openpost/query-catalog';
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
		onopen,
		ondragstart,
		ondragend
	}: {
		item: ScratchpadItem;
		group?: string;
		tags?: readonly Tag[];
		draggable?: boolean;
		dragging?: boolean;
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

<button
	type="button"
	data-idea={item.id}
	{draggable}
	{ondragstart}
	{ondragend}
	onclick={onopen}
	class={[
		'grid w-full gap-1.5 rounded-lg border bg-card p-3 text-start text-sm transition-colors hover:border-foreground/25 focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none',
		draggable && 'cursor-grab active:cursor-grabbing',
		dragging && 'opacity-40'
	]}
>
	{#if cover}
		<MediaThumbnail
			item={{ ...cover, url: cover.url ?? '', mime_type: cover.mime_type ?? '' }}
			class="mb-1 aspect-video w-full rounded-md object-cover"
		/>
	{/if}
	<strong class="line-clamp-2 font-medium break-words">
		{summary.title || m.scratchpad_untitled()}
	</strong>
	{#if summary.body}
		<span class="line-clamp-3 break-words text-muted-foreground">{summary.body}</span>
	{/if}
	{#if tags.length}
		<span class="mt-1 flex flex-wrap gap-1">
			{#each tags as tag (tag.id)}<TagChip name={tag.name} color={tag.color} />{/each}
		</span>
	{/if}
	{#if item.publication_id || group}
		<span class="mt-1 flex flex-wrap items-center gap-x-3 gap-y-1 text-xs text-muted-foreground">
			{#if group}<span class="inline-flex items-center gap-1"
					><ThemeIcon role="folder" class="size-3.5" />{group}</span
				>{/if}
			{#if item.publication_id}<span class="inline-flex items-center gap-1"
					><ThemeIcon role="publications" class="size-3.5" />{m.postmovo_ideas_made_post()}</span
				>{/if}
		</span>
	{/if}
</button>
