<script lang="ts">
	// A week by the hour, or one day alone. Every post is a card at its time;
	// those that would cover one another stand side by side. A click on a free time to come
	// starts a post there.
	import type { Snippet } from 'svelte';
	import * as Card from '@openpost/ui/components/card';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { andMore } from '#lib/i18n.ts';
	import { m } from '#lib/paraglide/messages.js';
	import type { CalendarDays } from './calendar-days.ts';
	import type { CalendarMoves } from './calendar-moves.svelte.ts';
	import {
		minutesFromOffset,
		minutesInZone,
		placeEntries,
		zonedInstant,
		type CalendarGroup
	} from './calendar.ts';

	let {
		days,
		today,
		nowMinutes,
		timeZone,
		labels,
		posts,
		ready,
		moves,
		entry,
		formatTime,
		newHref,
		onnew,
		onday,
		alone = false
	}: {
		days: readonly string[];
		today: string;
		nowMinutes: number;
		timeZone: string;
		labels: CalendarDays;
		posts: (day: string) => readonly CalendarGroup[];
		/** The week's posts are read. */
		ready: boolean;
		moves: CalendarMoves;
		entry: Snippet<[CalendarGroup]>;
		formatTime: (at: string) => string;
		/** Where a new post at that minute starts; empty where none can. */
		newHref: (day: string, minutes: number) => string;
		onnew: (event: MouseEvent) => void;
		/** Opens a day with all its posts; not needed for one that shows them. */
		onday?: (day: string) => void;
		/** One day in a frame that names it: no head, and room for every post. */
		alone?: boolean;
	} = $props();

	// A card's height in minutes of the day, as `--theme-hour-height` draws it,
	// and the least of it that still shows its time.
	const cardMinutes = 90;
	const leastMinutes = 30;
	const sideBySide = $derived(alone ? Infinity : 2);
	const hours = Array.from({ length: 24 }, (_, hour) => hour);
	const at = (minutes: number) => `calc(${minutes / 60} * var(--theme-hour-height))`;
	const timeOf = (day: string, minutes: number) =>
		formatTime(zonedInstant(day, minutes, timeZone).toISOString());

	// The free half hour under the pointer.
	let pointed = $state.raw<{ day: string; minutes: number }>();
	function point(event: PointerEvent, column: HTMLElement, day: string) {
		const on = event.target instanceof Element && event.target.closest('[data-slot]');
		if (on !== column && !(on instanceof HTMLElement && on.dataset.slot === 'calendar-new')) {
			pointed = undefined;
			return;
		}
		const box = column.getBoundingClientRect();
		const minutes = minutesFromOffset(event.clientY - box.top, box.height, 30);
		if (pointed?.day !== day || pointed.minutes !== minutes) pointed = { day, minutes };
	}

	// It opens on the current hour when posts are near it, else on the first post.
	// A day alone starts with its first post.
	const hoursInView = 8;
	let scroller = $state<HTMLElement>();
	let scrolledFor = '';
	$effect(() => {
		if (!scroller || !ready || scrolledFor === days[0]) return;
		scrolledFor = days[0];
		const starts = days
			.flatMap((day) => posts(day))
			.map((item) => minutesInZone(item.at, timeZone))
			.sort((left, right) => left - right);
		const here = days.includes(today);
		const now = Math.max(0, Math.floor(nowMinutes / 60) - 2) * 60;
		const near =
			here && !alone && starts.some((start) => start >= now && start < now + hoursInView * 60);
		const from = near || !starts.length ? (here ? now : 7 * 60) : starts[0];
		scroller.scrollTop = (scroller.scrollHeight * Math.floor(from / 60)) / 24;
	});
</script>

<Card.Root
	data-slot="calendar"
	data-view="week"
	data-alone={alone || undefined}
	style="--calendar-days: {days.length}"
	data-testid={alone ? 'calendar-day' : 'calendar-week'}
>
	{#if !alone}<div data-slot="calendar-head">
			<div></div>
			{#each days as day (day)}
				<div>
					{labels.weekday(day)}
					<button
						type="button"
						data-slot="calendar-date"
						aria-current={day === today ? 'date' : undefined}
						aria-label={labels.long(day)}
						onclick={() => onday?.(day)}
						data-testid="calendar-day-head">{labels.day(day)}</button
					>
				</div>
			{/each}
		</div>{/if}
	<div data-slot="calendar-scroll" bind:this={scroller}>
		<div data-slot="calendar-hours" aria-hidden="true">
			{#each hours as hour (hour)}
				<span style:top={at(hour * 60)}>{hour ? labels.hour(hour) : ''}</span>
			{/each}
		</div>
		{#each days as day (day)}
			{@const target = moves.target?.day === day ? moves.target.minutes : undefined}
			{@const free = pointed?.day === day && !moves.active ? pointed.minutes : undefined}
			{@const href = free === undefined ? '' : newHref(day, free)}
			<div
				data-slot="calendar-column"
				role="group"
				aria-label={labels.long(day)}
				onpointermove={(event) => point(event, event.currentTarget, day)}
				onpointerleave={() => (pointed = undefined)}
				ondragover={(event) => moves.over(event, day, event.currentTarget)}
				ondragleave={(event) => moves.leave(event, event.currentTarget, day)}
				ondrop={(event) => moves.drop(event, day, event.currentTarget)}
				data-testid="calendar-column"
			>
				{#if href && free !== undefined}
					<a
						{href}
						data-slot="calendar-new"
						style:top={at(free)}
						tabindex="-1"
						aria-label={m.postmovo_calendar_new_at({ time: timeOf(day, free) })}
						onclick={onnew}
						data-testid="calendar-new-at"
						><ThemeIcon role="add" class="size-3.5" />{timeOf(day, free)}</a
					>
				{/if}
				{#each placeEntries( posts(day).map( (item) => ({ item, start: minutesInZone(item.at, timeZone) }) ), cardMinutes, sideBySide, leastMinutes ) as place (place.item.key)}
					<div
						data-slot="calendar-place"
						data-low={place.length < 45 || undefined}
						style:top={at(place.start)}
						style:height={at(place.length)}
						style:inset-inline-start="{(place.column / place.columns) * 100}%"
						style:width="{100 / place.columns}%"
					>
						{@render entry(place.item)}
						{#if place.more}
							{@const label = m.scratchpad_more_day({ count: place.more })}
							<button
								type="button"
								data-slot="calendar-more"
								aria-label={label}
								onclick={() => onday?.(day)}
								data-testid="calendar-more"
								><span data-wide>{label}</span><span data-narrow>{andMore(place.more)}</span
								></button
							>
						{/if}
					</div>
				{/each}
				{#if target !== undefined}
					<div data-slot="calendar-target" style:top={at(target)}>{timeOf(day, target)}</div>
				{/if}
				{#if day === today}
					<div data-slot="calendar-now" style:top={at(nowMinutes)} aria-hidden="true"></div>
				{/if}
			</div>
		{/each}
	</div>
</Card.Root>
