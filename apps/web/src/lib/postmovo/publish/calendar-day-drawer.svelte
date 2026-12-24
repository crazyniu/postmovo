<script lang="ts">
	// One day of the calendar with all its posts, as the cards of the list.
	import type { Snippet } from 'svelte';
	import { Button } from '@openpost/ui/components/button';
	import * as Drawer from '@openpost/ui/components/drawer';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { m } from '#lib/paraglide/messages.js';
	import type { CalendarGroup } from './calendar.ts';

	let {
		open = $bindable(false),
		title,
		items,
		card,
		newHref = '',
		onnew
	}: {
		open?: boolean;
		title: string;
		items: readonly CalendarGroup[];
		card: Snippet<[CalendarGroup]>;
		/** Where a new post for this day starts; empty for a past day or a viewer. */
		newHref?: string;
		onnew: (event: MouseEvent) => void;
	} = $props();
</script>

<Drawer.Root bind:open>
	<Drawer.Content data-testid="calendar-day-drawer">
		<Drawer.Header
			{title}
			description={items.length === 1
				? m.activity_thread_post_one({ count: 1 })
				: m.calendar_day_posts_summary({ count: items.length })}
		/>
		<Drawer.Body>
			{#each items as item (item.key)}
				{@render card(item)}
			{:else}
				<p class="py-10 text-center text-muted-foreground">{m.postmovo_calendar_day_empty()}</p>
			{/each}
		</Drawer.Body>
		{#if newHref}
			<Drawer.Footer>
				<Button
					variant="focal"
					href={newHref}
					onclick={(event: MouseEvent) => {
						onnew(event);
						if (!event.defaultPrevented) open = false;
					}}
					data-testid="calendar-day-new"
				>
					<ThemeIcon role="add" class="size-4" />{m.common_create_post()}
				</Button>
			</Drawer.Footer>
		{/if}
	</Drawer.Content>
</Drawer.Root>
