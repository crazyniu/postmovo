<script lang="ts">
	// Two panes over the whole page: a list, and beside it what is open from it.
	// Each has its own head and scrolls by itself.
	import type { Snippet } from 'svelte';

	let {
		title,
		toolbar,
		tools,
		list,
		heading,
		actions,
		children,
		testId
	}: {
		/** What the list holds. */
		title: string;
		/** Above the list: what narrows it. */
		toolbar?: Snippet;
		/** Beside the list's title, such as its order. */
		tools?: Snippet;
		list: Snippet;
		/** The name of the open thing's pane. */
		heading: string;
		/** What can be done with the open thing. */
		actions?: Snippet;
		children: Snippet;
		testId?: string;
	} = $props();
	const uid = $props.id();
</script>

<div data-slot="panes" data-testid={testId}>
	<section aria-labelledby="{uid}-list">
		{#if toolbar}<div data-slot="pane-bar">{@render toolbar()}</div>{/if}
		<div data-slot="pane-title">
			<h2 id="{uid}-list">{title}</h2>
			{@render tools?.()}
		</div>
		<div data-slot="pane-scroll">{@render list()}</div>
	</section>
	<section aria-labelledby="{uid}-open">
		<div data-slot="pane-bar">
			<h2 id="{uid}-open" class="min-w-0 flex-1 truncate font-medium">{heading}</h2>
			{@render actions?.()}
		</div>
		<div data-slot="pane-scroll">{@render children()}</div>
	</section>
</div>
