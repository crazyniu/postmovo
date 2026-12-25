<script lang="ts">
	// PostMovo fork: a larger look at the calendar post under the pointer: its
	// cover, how its text starts and its channels by name. It repeats what the
	// card's label tells a screen reader and what a click opens, so touch and
	// keyboard miss nothing.
	import { Portal } from 'bits-ui';
	import { andMore } from '#lib/i18n.ts';
	import { m } from '#lib/paraglide/messages.js';
	import PlatformTile from '../platform-tile.svelte';
	import { calendarGroupText, type CalendarGroup } from './calendar.ts';
	import PostCover from './post-cover.svelte';
	import { postCover } from './post-cover.ts';

	let {
		item,
		anchor,
		when,
		status,
		channelNames
	}: {
		item: CalendarGroup;
		/** Where the card stands in the window. */
		anchor: DOMRect;
		when: string;
		status: string;
		channelNames: readonly string[];
	} = $props();

	const gap = 8;
	const width = 272;
	const channelsShown = 4;
	let height = $state(0);
	let windowWidth = $state(0);
	let windowHeight = $state(0);
	// Beside the card, on the side with room.
	const left = $derived(
		anchor.right + gap + width + gap <= windowWidth
			? anchor.right + gap
			: Math.max(gap, anchor.left - gap - width)
	);
	const top = $derived(Math.max(gap, Math.min(anchor.top, windowHeight - height - gap)));
	const words = $derived(calendarGroupText(item) || m.common_untitled_post());
	const pictured = $derived(Boolean(postCover(item.publication, item.renditions)));
</script>

<svelte:window bind:innerWidth={windowWidth} bind:innerHeight={windowHeight} />

<Portal>
	<div
		bind:offsetHeight={height}
		class="pointer-events-none fixed z-50 flex animate-in flex-col gap-2.5 rounded-lg bg-popover p-2.5 text-sm text-popover-foreground shadow-md ring-1 ring-foreground/10 fade-in-0 motion-reduce:animate-none"
		style:left={`${left}px`}
		style:top={`${top}px`}
		style:width={`${width}px`}
		aria-hidden="true"
		data-testid="calendar-peek"
	>
		{#if pictured}
			<PostCover
				publication={item.publication}
				renditions={item.renditions}
				{words}
				class="aspect-video w-full rounded-xl"
			/>
		{/if}
		<div class="flex items-baseline justify-between gap-2 px-1">
			<span class="font-semibold tabular-nums">{when}</span>
			<span class="text-xs text-muted-foreground">{status}</span>
		</div>
		<p
			dir="auto"
			class="line-clamp-5 px-1 text-[13px] leading-snug break-words whitespace-pre-line"
		>
			{words}
		</p>
		<ul class="flex flex-col gap-1.5 border-t px-1 pt-2.5">
			{#each item.renditions.slice(0, channelsShown) as rendition, index (rendition.id)}
				<li class="flex min-w-0 items-center gap-2 text-xs">
					<PlatformTile platform={rendition.platform} glyph={10} class="size-4 rounded-[4px]" />
					<span class="truncate">{channelNames[index]}</span>
				</li>
			{/each}
			{#if item.renditions.length > channelsShown}
				<li class="ps-6 text-xs text-muted-foreground">
					{andMore(item.renditions.length - channelsShown)}
				</li>
			{/if}
		</ul>
	</div>
</Portal>
