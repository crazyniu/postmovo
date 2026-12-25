<script lang="ts">
	// PostMovo fork: a titled card of rows.
	import type { Snippet } from 'svelte';
	import type { HTMLAttributes } from 'svelte/elements';
	import * as Card from '../card/index.js';

	let {
		title = '',
		tools,
		children,
		...restProps
	}: Omit<HTMLAttributes<HTMLDivElement>, 'title'> & {
		title?: string;
		/** At the end of the title's line. */
		tools?: Snippet;
	} = $props();
	const titleId = $props.id();
</script>

<Card.Root
	size="sm"
	role={title ? 'region' : undefined}
	aria-labelledby={title ? titleId : undefined}
	{...restProps}
>
	{#if title}
		<Card.Header>
			<Card.Title id={titleId} role="heading" aria-level={3}>{title}</Card.Title>
			{#if tools}<Card.Action>{@render tools()}</Card.Action>{/if}
		</Card.Header>
	{/if}
	<Card.Content>{@render children?.()}</Card.Content>
</Card.Root>
