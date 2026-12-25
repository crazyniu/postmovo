<script lang="ts">
	// A part of Settings: its name, a line about it, and one box of rows.
	import type { Snippet } from 'svelte';
	import * as Card from '@openpost/ui/components/card';

	let {
		id,
		title,
		description = '',
		tone,
		badge,
		tools,
		children,
		after,
		testId
	}: {
		/** Lets an address or a button lead to it. */
		id?: string;
		title: string;
		description?: string;
		/** What it holds takes something away for good. */
		tone?: 'danger';
		/** Beside the name. */
		badge?: Snippet;
		/** At the end of the name's line. */
		tools?: Snippet;
		/** The rows. */
		children: Snippet;
		/** Under the box. */
		after?: Snippet;
		testId?: string;
	} = $props();
	const titleId = $props.id();
</script>

<section data-slot="setting-section" {id} aria-labelledby={titleId} data-testid={testId}>
	<div data-slot="setting-head">
		<div class="min-w-0">
			<div class="flex flex-wrap items-center gap-2">
				<h2 id={titleId} class="font-medium">{title}</h2>
				{@render badge?.()}
			</div>
			{#if description}<p class="text-muted-foreground">{description}</p>{/if}
		</div>
		{@render tools?.()}
	</div>
	<Card.Root data-slot="setting-box" data-tone={tone}>{@render children()}</Card.Root>
	{@render after?.()}
</section>
