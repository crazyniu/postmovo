<script lang="ts">
	// PostMovo fork: one day of the Publish calendar in a side drawer, as
	// Zernio's "+N more": every post of the day under the hour it goes out, as
	// the cards of the Posts grid.
	import type { Snippet } from 'svelte';
	import { Button } from '@openpost/ui/components/button';
	import * as Sheet from '@openpost/ui/components/sheet';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { getLocaleTag } from '#lib/i18n.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { byHour, type CalendarGroup } from './calendar.ts';

	let {
		open = $bindable(false),
		day,
		items,
		timeZone,
		hourLabel,
		card,
		newHref = '',
		onNewPost
	}: {
		open?: boolean;
		/** The day as YYYY-MM-DD. */
		day: string;
		items: readonly CalendarGroup[];
		timeZone: string;
		hourLabel: (hour: number) => string;
		card: Snippet<[CalendarGroup]>;
		/** Where a new post for this day starts; empty for a past day or a viewer. */
		newHref?: string;
		onNewPost?: (event: MouseEvent) => void;
	} = $props();

	const title = $derived(
		day
			? new Date(`${day}T12:00:00Z`).toLocaleDateString(getLocaleTag(), {
					weekday: 'long',
					month: 'long',
					day: 'numeric',
					timeZone: 'UTC'
				})
			: ''
	);
	const hours = $derived(byHour(items, timeZone));
</script>

<Sheet.Root bind:open>
	<Sheet.Content
		side="right"
		class="gap-0 text-sm data-[side=right]:w-full data-[side=right]:sm:max-w-md"
		data-testid="calendar-day-drawer"
	>
		<Sheet.Header class="gap-0.5 border-b px-4 py-3 pe-16 sm:px-5 sm:pe-16">
			<Sheet.Title class="text-base font-semibold">{title}</Sheet.Title>
			<Sheet.Description class="text-sm text-muted-foreground">
				{items.length === 1
					? m.activity_thread_post_one({ count: 1 })
					: m.calendar_day_posts_summary({ count: items.length })}
			</Sheet.Description>
		</Sheet.Header>
		<div class="min-h-0 flex-1 overflow-y-auto px-4 py-4 sm:px-5">
			{#each hours as group (group.hour)}
				<section class="grid grid-cols-[3.5rem_minmax(0,1fr)] gap-x-2 pb-4">
					<h3 class="pt-1 text-xs text-muted-foreground tabular-nums">{hourLabel(group.hour)}</h3>
					<div class="flex min-w-0 flex-col gap-3">
						{#each group.items as item (item.key)}
							{@render card(item)}
						{/each}
					</div>
				</section>
			{:else}
				<p class="py-10 text-center text-muted-foreground">{m.postmovo_calendar_day_empty()}</p>
			{/each}
		</div>
		{#if newHref}
			<div class="border-t px-4 py-3 sm:px-5">
				<Button
					variant="outline"
					class="min-h-11 w-full md:min-h-9"
					href={newHref}
					onclick={(event: MouseEvent) => {
						onNewPost?.(event);
						if (!event.defaultPrevented) open = false;
					}}
					data-testid="calendar-day-new"
				>
					<ThemeIcon role="add" class="size-4" />{m.common_new_post()}
				</Button>
			</div>
		{/if}
	</Sheet.Content>
</Sheet.Root>
