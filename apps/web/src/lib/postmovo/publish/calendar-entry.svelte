<script lang="ts">
	// One post on the calendar: its time, the networks it goes to and how its
	// text starts. "line" is a month's single line, "card" a week's card. The
	// time tells its state by its colour, and its label in words.
	import type { HTMLButtonAttributes } from 'svelte/elements';
	import { m } from '#lib/paraglide/messages.js';
	import PlatformTile from '../platform-tile.svelte';
	import { calendarGroupGone, calendarGroupText, type CalendarGroup } from './calendar.ts';
	import { awaitsVideoApproval } from './post-views.ts';

	let {
		entry,
		look,
		time,
		status,
		channelNames,
		busy = false,
		...rest
	}: {
		entry: CalendarGroup;
		look: 'line' | 'card';
		time: string;
		/** The entry's state in words, for its label. */
		status: string;
		/** The accounts' names, in the order of the entry's networks. */
		channelNames: readonly string[];
		busy?: boolean;
	} & HTMLButtonAttributes = $props();

	const shown = 3;
	const marks = $derived(
		entry.renditions.length > shown ? entry.renditions.slice(0, shown - 1) : entry.renditions
	);
	const words = $derived(calendarGroupText(entry) || m.common_untitled_post());
	// Deleted from its network: the entry stays on its day, struck through.
	const state = $derived(
		calendarGroupGone(entry)
			? 'gone'
			: entry.renditions.some(awaitsVideoApproval)
				? 'waiting'
				: entry.status
	);
</script>

<button
	type="button"
	{...rest}
	data-slot="calendar-entry"
	data-look={look}
	data-state={state}
	aria-busy={busy}
	aria-label={`${time}, ${channelNames.join(', ')}, ${status}: ${words}`}
	data-testid="calendar-post"
>
	<span data-slot="calendar-entry-time">{time}</span>
	<span data-slot="calendar-entry-marks" aria-hidden="true">
		{#each marks as rendition (rendition.id)}
			<PlatformTile platform={rendition.platform} glyph={10} class="size-4 rounded-sm" />
		{/each}
		{#if entry.renditions.length > marks.length}
			<span class="px-0.5 text-xs text-muted-foreground tabular-nums"
				>+{entry.renditions.length - marks.length}</span
			>
		{/if}
	</span>
	<span data-slot="calendar-entry-words" dir="auto">{words}</span>
</button>
