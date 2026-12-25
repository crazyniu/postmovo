<script lang="ts">
	// A month: whole weeks that share the height the window leaves, three lines
	// to a day and the rest behind "+N more". A click on the free space of a day
	// starts a post there, and on a day that is over opens it.
	import type { Snippet } from 'svelte';
	import * as Card from '@openpost/ui/components/card';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { m } from '#lib/paraglide/messages.js';
	import type { CalendarDays } from './calendar-days.ts';
	import type { CalendarMoves } from './calendar-moves.svelte.ts';
	import type { CalendarGroup } from './calendar.ts';

	let {
		days,
		month,
		today,
		labels,
		posts,
		moves,
		entry,
		newHref,
		onnew,
		onday
	}: {
		days: readonly string[];
		/** The month shown, as YYYY-MM; the days around it are quiet. */
		month: string;
		today: string;
		labels: CalendarDays;
		posts: (day: string) => readonly CalendarGroup[];
		moves: CalendarMoves;
		entry: Snippet<[CalendarGroup]>;
		/** Where a new post for a day starts; empty where none can. */
		newHref: (day: string) => string;
		onnew: (event: MouseEvent) => void;
		/** Opens a day with all its posts. */
		onday: (day: string) => void;
	} = $props();

	const shown = 3;
</script>

<Card.Root data-slot="calendar" data-view="month" data-testid="calendar-month">
	<div data-slot="calendar-head" aria-hidden="true">
		{#each days.slice(0, 7) as day (day)}<div>{labels.weekday(day)}</div>{/each}
	</div>
	<ol data-slot="calendar-weeks" style:--calendar-weeks={days.length / 7}>
		{#each days as day (day)}
			{@const items = posts(day)}
			{@const href = moves.active ? '' : newHref(day)}
			<li
				data-slot="calendar-day"
				data-outside={!day.startsWith(month) || undefined}
				data-target={moves.target?.day === day || undefined}
				ondragover={(event) => moves.over(event, day)}
				ondragleave={(event) => moves.leave(event, event.currentTarget, day)}
				ondrop={(event) => moves.drop(event, day)}
				data-testid="calendar-day"
			>
				<div class="flex items-center justify-between">
					<button
						type="button"
						data-slot="calendar-date"
						data-cover={href || moves.active ? undefined : ''}
						aria-current={day === today ? 'date' : undefined}
						aria-label={labels.long(day)}
						onclick={() => onday(day)}
						data-testid="calendar-day-open">{labels.number(day)}</button
					>
					{#if href}
						<a
							{href}
							data-slot="calendar-new"
							data-cover
							draggable="false"
							aria-label={m.postmovo_calendar_new_on({ day: labels.long(day) })}
							onclick={onnew}
							data-testid="calendar-new-on"><ThemeIcon role="add" class="size-3.5" /></a
						>
					{/if}
				</div>
				{#each items.slice(0, shown) as item (item.key)}{@render entry(item)}{/each}
				{#if items.length > shown}
					<button
						type="button"
						data-slot="calendar-more"
						onclick={() => onday(day)}
						data-testid="calendar-more"
						>{m.scratchpad_more_day({ count: items.length - shown })}</button
					>
				{/if}
			</li>
		{/each}
	</ol>
</Card.Root>
