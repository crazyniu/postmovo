<script lang="ts">
	// PostMovo fork: one post on the Publish calendar: the networks it goes to,
	// its time and its cover. The words stay off the card; they are in its
	// label, in the larger look on hover and in the details a click opens.
	// "cover" is the week's card, with the picture across it. "row" puts a
	// small picture beside the time, for a month's day, an hour with several
	// posts and phones. A post that goes to several channels at once is one
	// entry with each network's mark.
	import type { HTMLButtonAttributes } from 'svelte/elements';
	import { ProtectedIcon, ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { m } from '#lib/paraglide/messages.js';
	import PlatformTile from '../platform-tile.svelte';
	import { tagHex, type Tag } from '../tags/tags.ts';
	import { calendarGroupGone, calendarGroupText, type CalendarGroup } from './calendar.ts';
	import PostCover from './post-cover.svelte';
	import { awaitsVideoApproval } from './post-views.ts';

	let {
		item,
		channelNames,
		time,
		status,
		tags = [],
		look = 'cover',
		dragging = false,
		busy = false,
		...rest
	}: {
		item: CalendarGroup;
		/** The channels' names, in the order of the entry's channels. */
		channelNames: readonly string[];
		time: string;
		/** The entry's state in words, for its label. */
		status: string;
		tags?: readonly Pick<Tag, 'id' | 'name' | 'color'>[];
		look?: 'cover' | 'row';
		dragging?: boolean;
		busy?: boolean;
	} & HTMLButtonAttributes = $props();

	const marksShown = 3;
	const over = $derived(
		item.renditions.length > marksShown ? item.renditions.length - marksShown + 1 : 0
	);
	const marks = $derived(item.renditions.slice(0, over ? marksShown - 1 : marksShown));
	// Deleted from its network (#108): the entry stays on its day, greyed.
	const gone = $derived(calendarGroupGone(item));
	const words = $derived(calendarGroupText(item) || m.common_untitled_post());
	// A YouTube video that waits for a person's approval.
	const waits = $derived(item.renditions.some(awaitsVideoApproval));
	const settled = $derived(
		gone || waits || item.status === 'published' || item.status === 'failed'
	);
</script>

{#snippet networks(tile: string, glyph: number)}
	<span class="flex shrink-0 items-center gap-0.5" aria-hidden="true">
		{#each marks as rendition (rendition.id)}
			<PlatformTile
				platform={rendition.platform}
				{glyph}
				class={[tile, gone && 'opacity-50 grayscale'].filter(Boolean).join(' ')}
			/>
		{/each}
		{#if over}
			<span class="ps-0.5 text-[11px] font-semibold text-muted-foreground tabular-nums"
				>+{over}</span
			>
		{/if}
	</span>
{/snippet}

{#snippet clock(size: string)}
	<span
		class={[
			'font-semibold whitespace-nowrap tabular-nums',
			size,
			item.status === 'failed'
				? 'text-destructive'
				: gone || item.status === 'draft'
					? 'text-muted-foreground'
					: 'text-foreground',
			gone && 'line-through'
		]}>{time}</span
	>
{/snippet}

{#snippet state()}
	{#if gone}
		<ThemeIcon role="delete" class="size-3.5 shrink-0 text-muted-foreground" />
	{:else if item.status === 'published'}
		<ProtectedIcon icon="success" class="size-3.5 shrink-0 text-success-foreground" />
	{:else if item.status === 'failed'}
		<ProtectedIcon icon="warning" class="size-3.5 shrink-0 text-destructive" />
	{:else if waits}
		<ProtectedIcon icon="warning" class="size-3.5 shrink-0 text-warning-foreground" />
	{/if}
{/snippet}

{#snippet tagDots(limit: number)}
	{#if tags.length}
		<span class="ms-auto flex shrink-0 items-center -space-x-0.5" aria-hidden="true">
			{#each tags.slice(0, limit) as tag (tag.id)}
				<i class="size-2 rounded-full ring-1 ring-card" style:background={tagHex(tag.color)}></i>
			{/each}
		</span>
	{/if}
{/snippet}

<button
	type="button"
	{...rest}
	aria-busy={busy}
	aria-label={`${time}, ${channelNames.join(', ')}, ${status}: ${words}`}
	class={[
		'flex w-full min-w-0 border bg-card text-start text-card-foreground transition-[border-color,box-shadow] focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none',
		look === 'cover'
			? 'flex-col gap-1.5 rounded-xl p-1.5'
			: 'flex-col gap-1.5 rounded-[10px] p-1 @min-[7.5rem]:flex-row @min-[7.5rem]:items-center @min-[9rem]:gap-2',
		item.status === 'failed'
			? 'border-destructive/70 hover:border-destructive'
			: item.status === 'draft'
				? 'border-dashed border-muted-foreground/40 hover:border-primary/60'
				: 'shadow-[0_5px_14px_-12px_rgb(60_20_140/0.45)] hover:border-primary/60',
		rest.draggable && 'cursor-grab active:cursor-grabbing',
		(dragging || busy) && 'opacity-40'
	]}
	data-testid="calendar-post"
	data-look={look}
	data-status={item.status}
	data-off-network={gone || undefined}
>
	{#if look === 'cover'}
		<span class="flex min-w-0 flex-wrap items-center gap-x-1.5 gap-y-1 px-0.5">
			{@render networks('size-[18px] rounded-[5px]', 11)}
			{@render clock('text-[13px] leading-[18px]')}
			{@render tagDots(3)}
		</span>
		<span class="relative block">
			<PostCover
				publication={item.publication}
				renditions={item.renditions}
				{words}
				faded={gone || item.status === 'draft'}
				badged={settled}
				class={[
					'aspect-[4/3] max-h-32 w-full rounded-lg @min-[7.5rem]:aspect-video',
					gone && 'grayscale'
				]
					.filter(Boolean)
					.join(' ')}
			/>
			{#if settled}
				<span
					class="absolute end-1.5 top-1.5 grid size-5 place-items-center rounded-full bg-card shadow-sm"
					aria-hidden="true">{@render state()}</span
				>
			{/if}
		</span>
	{:else}
		<span class="relative block shrink-0">
			<PostCover
				publication={item.publication}
				renditions={item.renditions}
				{words}
				size="small"
				faded={gone || item.status === 'draft'}
				class={[
					'h-9 w-full rounded-md @min-[7.5rem]:w-11 @min-[9rem]:w-13 @min-[15rem]:h-14 @min-[15rem]:w-24',
					gone && 'grayscale'
				]
					.filter(Boolean)
					.join(' ')}
			/>
			{#if settled}
				<span
					class="absolute end-0.5 top-0.5 grid size-4 place-items-center rounded-full bg-card shadow-sm"
					aria-hidden="true">{@render state()}</span
				>
			{/if}
		</span>
		<span class="flex min-w-0 flex-1 flex-col gap-1">
			{@render clock('text-xs leading-4')}
			<span class="flex min-w-0 items-center gap-1 overflow-hidden">
				{@render networks('size-4 rounded-[4px]', 10)}
				{@render tagDots(2)}
			</span>
		</span>
	{/if}
</button>
