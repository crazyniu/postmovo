<script lang="ts">
	// One card. An element inside it with `data-cover` takes clicks anywhere on
	// the card; other controls stay above that with `data-above`.
	import type { ComponentProps } from 'svelte';
	import * as Card from '../card/index.js';

	let { children, ...restProps }: ComponentProps<typeof Card.Root> = $props();
</script>

<Card.Root size="sm" role="listitem" data-slot="card-grid-item" {...restProps}>
	{@render children?.()}
</Card.Root>
