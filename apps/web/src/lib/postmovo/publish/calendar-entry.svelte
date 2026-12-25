<script lang="ts">
	// One post on the calendar: its time, the networks it goes to and how its
	// text starts. "line" is a month's single line, "card" a week's card. The
	// time tells what needs a person by its colour, and the label in words.
	import type { HTMLButtonAttributes } from 'svelte/elements';
	import { andMore, commaList } from '#lib/i18n.ts';
	import { m } from '#lib/paraglide/messages.js';
	import PlatformTile from '../platform-tile.svelte';
	import { calendarGroupGone, calendarGroupText, type CalendarGroup } from './calendar.ts';
	import type { PostTone } from './post-views.ts';

	let {
		entry,
		look,
		time,
		narrowTime,
		status,
		tone,
		channelNames,
		busy = false,
		...rest
	}: {
		entry: CalendarGroup;
		look: 'line' | 'card';
		time: string;
		/** The time on a card that shares its day's width with another. */
		narrowTime: string;
		/** The entry's state in words, for its label. */
		status: string;
		tone: PostTone;
		/** The accounts' names, in the order of the entry's networks. */
		channelNames: readonly string[];
		busy?: boolean;
	} & HTMLButtonAttributes = $props();

	const shown = 3;
	// Several accounts on one network share its mark, so the words keep their
	// room. The label names every account.
	const networks = $derived([...new Set(entry.renditions.map((rendition) => rendition.platform))]);
	const count = $derived(networks.length);
	const marks = $derived(count > shown ? networks.slice(0, shown - 1) : networks);
	const words = $derived(calendarGroupText(entry) || m.common_untitled_post());
	// Deleted from its network: the entry stays on its day, struck through.
	const state = $derived(calendarGroupGone(entry) ? 'gone' : entry.stage);
</script>

<button
	type="button"
	{...rest}
	data-slot="calendar-entry"
	data-look={look}
	data-state={state}
	data-tone={tone}
	aria-busy={busy}
	aria-label={`${commaList([time, ...channelNames, status])}: ${words}`}
	data-testid="calendar-post"
>
	<span data-slot="calendar-entry-lead">
		<span data-slot="calendar-entry-time" data-wide>{time}</span>
		<span data-slot="calendar-entry-time" data-narrow>{narrowTime}</span>
		<span data-slot="calendar-entry-marks" aria-hidden="true">
			{#each marks as platform, index (platform)}
				<span class="contents" data-wide={(index > 0 && count > 2) || undefined}
					><PlatformTile {platform} glyph={10} class="size-4 rounded-sm" /></span
				>
			{/each}
			{#if count > marks.length}
				<span data-slot="calendar-entry-rest" data-wide>{andMore(count - marks.length)}</span>
			{/if}
			{#if count > 2}
				<span data-slot="calendar-entry-rest" data-narrow>{andMore(count - 1)}</span>
			{/if}
		</span>
	</span>
	<span data-slot="calendar-entry-words" dir="auto">{words}</span>
</button>
