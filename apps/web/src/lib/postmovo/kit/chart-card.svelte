<script lang="ts">
	// The frame of one chart: its name, what it shows, the total and a choice.
	import type { Component, Snippet } from 'svelte';
	import * as Card from '@openpost/ui/components/card';
	import * as Empty from '@openpost/ui/components/empty';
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

<Card.Root
	role="region"
	class={wide ? 'col-span-full' : undefined}
	aria-labelledby="{uid}-title"
	data-testid={testId}
>
	<Card.Header>
		<Card.Title id="{uid}-title" role="heading" aria-level={2} class="flex items-center gap-1.5">
			{#if Icon}<Icon class="size-4 shrink-0 text-muted-foreground" aria-hidden="true" />{/if}
			<span class="truncate">{title}</span>
		</Card.Title>
		{#if description}<Card.Description>{description}</Card.Description>{/if}
		{#if tools || (total && !empty)}
			<Card.Action class="flex items-start gap-4">
				{#if total && !empty}
					<p class="text-end">
						<span class="block font-semibold tabular-nums">{total}</span>
						{#if totalLabel}<span class="text-muted-foreground">{totalLabel}</span>{/if}
					</p>
				{/if}
				{@render tools?.()}
			</Card.Action>
		{/if}
	</Card.Header>
	<Card.Content class="flex flex-1 flex-col gap-4">
		{#if empty}
			<Empty.Root class="min-h-60">
				<Empty.Header>
					<Empty.Media variant="icon"><ThemeIcon role="analytics" /></Empty.Media>
					<Empty.Description>{emptyText}</Empty.Description>
				</Empty.Header>
			</Empty.Root>
		{:else}
			{@render children()}
		{/if}
	</Card.Content>
</Card.Root>
