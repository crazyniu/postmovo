<script lang="ts">
	// One day of the calendar by its hours, with every post of it. It starts at
	// the first one; a click on a free hour to come starts a post there.
	import type { ComponentProps } from 'svelte';
	import { Button } from '@openpost/ui/components/button';
	import * as Drawer from '@openpost/ui/components/drawer';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { m } from '#lib/paraglide/messages.js';
	import CalendarWeek from './calendar-week.svelte';

	let {
		open = $bindable(false),
		day,
		title,
		startHref = '',
		onnew,
		posts,
		...hours
	}: {
		open?: boolean;
		day: string;
		title: string;
		/** Where a new post for this day starts; empty for a past day or a viewer. */
		startHref?: string;
	} & Omit<ComponentProps<typeof CalendarWeek>, 'days' | 'alone' | 'onday'> = $props();

	const count = $derived(posts(day).length);
	function startNew(event: MouseEvent) {
		onnew(event);
		if (!event.defaultPrevented) open = false;
	}
</script>

<Drawer.Root bind:open>
	<Drawer.Content size="wide" data-testid="calendar-day-drawer">
		<Drawer.Header
			{title}
			description={count === 1
				? m.activity_thread_post_one({ count: 1 })
				: m.calendar_day_posts_summary({ count })}
		/>
		<Drawer.Body class="grid-rows-[minmax(0,1fr)]">
			{#if day}<CalendarWeek days={[day]} alone {posts} {...hours} onnew={startNew} />{/if}
		</Drawer.Body>
		{#if startHref}
			<Drawer.Footer>
				<Button href={startHref} onclick={startNew} data-testid="calendar-day-new">
					<ThemeIcon role="add" class="size-4" />{m.common_create_post()}
				</Button>
			</Drawer.Footer>
		{/if}
	</Drawer.Content>
</Drawer.Root>
