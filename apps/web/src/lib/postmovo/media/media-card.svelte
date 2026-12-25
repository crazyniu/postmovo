<script lang="ts">
	// One file as a card: its picture, its name, its size and day, and its tags.
	// A click anywhere opens the details; while files are chosen, or with a key
	// held, it chooses.
	import { Button } from '@openpost/ui/components/button';
	import * as CardGrid from '@openpost/ui/components/card-grid';
	import { Checkbox } from '@openpost/ui/components/checkbox';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { formatSize, isVideo, type MediaItem } from '#lib/media-presentation.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { commaList, dotted } from '#lib/i18n.ts';
	import ActionButtons from '../kit/action-buttons.svelte';
	import type { MoreAction } from '../kit/actions.ts';
	import Meter from '../kit/meter.svelte';
	import MoreMenu from '../kit/more-menu.svelte';
	import MediaPicture from './media-picture.svelte';
	import { fileName, isGone, length, problemOf, progressOf, purgeNote } from './media-words.ts';

	let {
		media,
		tagNames,
		selecting,
		selected,
		canEdit,
		actions,
		formatDate,
		onopen,
		onselect,
		onfavorite,
		onretry
	}: {
		media: MediaItem;
		tagNames: readonly string[];
		/** Some file on the page is chosen. */
		selecting: boolean;
		selected: boolean;
		canEdit: boolean;
		actions: readonly MoreAction[];
		formatDate: (value: string) => string;
		onopen: () => void;
		/** `range` chooses everything since the last one. */
		onselect: (range: boolean) => void;
		onfavorite: () => void;
		onretry: () => void;
	} = $props();

	const name = $derived(fileName(media));
	const trashed = $derived(Boolean(media.trashed_at));
	// What went wrong with a file no longer matters in the trash.
	const progress = $derived(trashed ? null : progressOf(media));
	const problem = $derived(trashed ? '' : problemOf(media));
	const changeable = $derived(canEdit && !trashed);

	function click(event: MouseEvent) {
		const choose = selecting || event.shiftKey || event.metaKey || event.ctrlKey;
		if (choose && changeable) onselect(event.shiftKey);
		else onopen();
	}
</script>

<CardGrid.Item data-selected={selected || undefined} data-testid="media-card">
	<div data-slot="card-picture" data-quiet={trashed || undefined}>
		<MediaPicture {media} />
		{#if isVideo(media.mime_type) && length(media)}
			<span data-slot="media-tile-mark">{length(media)}</span>
		{/if}
	</div>
	{#if changeable}
		<span data-slot="card-corner" data-above data-shown={selecting || undefined}>
			<!-- The box shows the choice; the click carries the key that chooses a range. -->
			<Checkbox
				checked={selected}
				aria-label={m.media_select_item({ name })}
				onclick={(event) => {
					event.preventDefault();
					onselect(event.shiftKey);
				}}
			/>
		</span>
		<span data-slot="card-corner" data-end data-above data-shown={media.is_favorite || undefined}>
			<Button
				variant="secondary"
				size="icon-sm"
				aria-label={media.is_favorite
					? m.media_unfavorite_named({ name })
					: m.common_favorite({ name })}
				aria-pressed={media.is_favorite}
				onclick={onfavorite}
			>
				<ThemeIcon
					role="favorite"
					class={['size-3.5', media.is_favorite && 'text-primary [&_*]:fill-current']}
				/>
			</Button>
		</span>
	{/if}
	<div class="flex min-w-0 items-center gap-1">
		<button
			type="button"
			data-cover
			class="min-w-0 flex-1 truncate text-start font-medium"
			title={name}
			aria-label={m.media_open_details({ name })}
			onclick={click}
			data-testid="media-open"><bdi>{name}</bdi></button
		>
		{#if actions.length && !trashed}
			<!-- Hidden, not gone, while files are chosen: the cards keep their height. -->
			<span data-above class={['-my-1 -me-1 flex shrink-0', selecting && 'invisible']}
				><MoreMenu {actions} label={m.common_actions_for({ name })} /></span
			>
		{/if}
	</div>
	<p class={['text-muted-foreground', !trashed && 'truncate']}>
		{trashed
			? purgeNote(media, formatDate)
			: dotted([formatSize(media.size), formatDate(media.created_at)])}
	</p>
	{#if progress !== null}
		<div class="grid gap-1.5" aria-live="polite">
			<span class="text-muted-foreground">{m.media_video_processing({ percent: progress })}</span>
			<Meter label={name} used={progress} limit={100} plain />
		</div>
	{:else if problem}
		<p class="line-clamp-2 text-destructive">{problem}</p>
		{#if changeable && isVideo(media.mime_type) && !isGone(media)}
			<span data-above class="flex"
				><Button variant="outline" onclick={onretry}>{m.common_retry()}</Button></span
			>
		{/if}
	{/if}
	{#if tagNames.length && !trashed}
		<p class="flex min-w-0 items-center gap-1.5 text-muted-foreground">
			<ThemeIcon role="tag" class="size-3.5 shrink-0" />
			<span class="truncate" title={commaList(tagNames)}><bdi>{commaList(tagNames)}</bdi></span>
		</p>
	{/if}
	{#if trashed && actions.length}
		<!-- In the trash there is one thing to do. -->
		<span data-above class="mt-auto flex"><ActionButtons {actions} /></span>
	{/if}
</CardGrid.Item>
