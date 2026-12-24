<script lang="ts">
	// The same files as rows, with what people compare: kind, size, dimensions,
	// tags, uses and day.
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { formatSize, type MediaItem } from '#lib/media-presentation.ts';
	import { m } from '#lib/paraglide/messages.js';
	import type { MoreAction } from '../kit/actions.ts';
	import DataTable from '../kit/data-table.svelte';
	import type { TableColumn } from '../kit/table.ts';
	import type { MediaLibrary } from './media-library.svelte.ts';
	import MediaPicture from './media-picture.svelte';
	import {
		fileKind,
		fileName,
		pixels,
		problemOf,
		progressOf,
		purgeNote,
		uses
	} from './media-words.ts';

	let {
		library,
		canEdit,
		tagNames,
		actions,
		formatDate,
		onopen
	}: {
		library: MediaLibrary;
		canEdit: boolean;
		tagNames: (media: MediaItem) => readonly string[];
		actions: (media: MediaItem) => readonly MoreAction[];
		formatDate: (value: string) => string;
		onopen: (media: MediaItem) => void;
	} = $props();

	const trash = $derived(library.discovery.lifecycleView === 'trash');
	const sort = $derived(library.discovery.sort);
	const columns = $derived<TableColumn<MediaItem>[]>([
		{ id: 'name', label: m.media_filename(), cell: nameCell, fill: true, min: '16rem' },
		{ id: 'type', label: m.media_type(), text: fileKind, width: '9%' },
		{
			id: 'dimensions',
			label: m.common_dimensions(),
			text: (item) => pixels(item) || '–',
			width: '12%'
		},
		{ id: 'tags', label: m.common_tags(), cell: tagsCell, width: '15%' },
		{ id: 'uses', label: m.media_used_by(), text: (item) => uses(item) || '–', width: '10%' },
		trash
			? {
					id: 'purge',
					label: m.common_status(),
					text: (item) => purgeNote(item, formatDate),
					width: '20%'
				}
			: {
					id: 'created',
					label: m.media_created(),
					text: (item) => formatDate(item.created_at),
					width: '11%',
					sort: { on: sort === 'newest', run: () => library.update({ sort: 'newest' }) }
				},
		{
			id: 'size',
			label: m.media_sort_size(),
			text: (item) => formatSize(item.size),
			end: true,
			width: '10%',
			sort: { on: sort === 'size', run: () => library.update({ sort: 'size' }) }
		}
	]);
</script>

{#snippet nameCell(media: MediaItem)}
	{@const progress = trash ? null : progressOf(media)}
	{@const problem = trash ? '' : problemOf(media)}
	<div class="flex min-w-0 items-center gap-2.5" data-quiet>
		<span class="grid size-9 shrink-0 place-items-center overflow-hidden rounded-sm bg-muted"
			><MediaPicture {media} tier="sm" /></span
		>
		<div class="min-w-0 flex-1">
			<button
				type="button"
				class="block max-w-full truncate rounded-sm font-medium focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
				title={fileName(media)}
				onclick={() => onopen(media)}><bdi>{fileName(media)}</bdi></button
			>
			{#if progress !== null}
				<p class="truncate text-muted-foreground">
					{m.media_video_processing({ percent: progress })}
				</p>
			{:else if problem}
				<p class="truncate text-destructive" title={problem}>{problem}</p>
			{/if}
		</div>
		{#if media.is_favorite}
			<ThemeIcon
				role="favorite"
				class="size-4 shrink-0 text-primary [&_*]:fill-current"
				label={m.common_favorites()}
			/>
		{/if}
	</div>
{/snippet}
{#snippet tagsCell(media: MediaItem)}
	{@const names = tagNames(media).join(', ')}
	<span class="block max-w-40 truncate" title={names}><bdi>{names || '–'}</bdi></span>
{/snippet}

<DataTable
	label={m.postmovo_admin_media_library()}
	rows={library.items}
	{columns}
	rowId={(media) => media.id}
	rowName={fileName}
	selectable={canEdit && !trash}
	bind:selected={() => [...library.selection], (ids) => library.select(ids)}
	{onopen}
	{actions}
	testId="media-table"
	rowTestId="media-row"
/>
