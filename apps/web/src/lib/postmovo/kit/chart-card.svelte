<script lang="ts">
	// The frame of one chart: its name, what it shows, the total and a choice.
	import type { Component, Snippet } from 'svelte';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { m } from '#lib/paraglide/messages.js';

	let {
		title,
		description = '',
		icon: Icon,
		total = '',
		totalLabel = '',
		tools,
		empty = false,
		emptyText = m.postmovo_analytics_nothing(),
		wide = false,
		children,
		testId
	}: {
		title: string;
		description?: string;
		icon?: Component;
		/** The number the chart adds up to. */
		total?: string;
		totalLabel?: string;
		/** A choice at the end of the head. */
		tools?: Snippet;
		/** Nothing to draw: the frame stays, so the page does not jump. */
		empty?: boolean;
		emptyText?: string;
		/** Over the full width of a chart grid. */
		wide?: boolean;
		children: Snippet;
		testId?: string;
	} = $props();
	const uid = $props.id();
</script>

<section
	data-slot="chart-card"
	data-wide={wide || undefined}
	aria-labelledby="{uid}-title"
	data-testid={testId}
>
	<header data-slot="chart-card-head">
		<div class="min-w-0 flex-1">
			<h2 id="{uid}-title" class="flex items-center gap-1.5 font-medium">
				{#if Icon}<Icon class="size-3.5 shrink-0 text-muted-foreground" aria-hidden="true" />{/if}
				<span class="truncate">{title}</span>
			</h2>
			{#if description}<p class="text-muted-foreground">{description}</p>{/if}
		</div>
		{#if total && !empty}
			<p class="text-end">
				<span class="block font-semibold tabular-nums">{total}</span>
				{#if totalLabel}<span class="text-muted-foreground">{totalLabel}</span>{/if}
			</p>
		{/if}
		{@render tools?.()}
	</header>
	{#if empty}
		<div data-slot="chart-card-empty">
			<ThemeIcon role="analytics" class="size-5 text-muted-foreground" />
			<p>{emptyText}</p>
		</div>
	{:else}
		{@render children()}
	{/if}
</section>
