<script lang="ts">
	// The name of a further list on a page, what it is for, and its action.
	import type { Snippet } from 'svelte';

	let {
		id,
		title,
		description = '',
		children
	}: { id: string; title: string; description?: string; children?: Snippet } = $props();
</script>

<div data-slot="list-heading">
	<div class="min-w-0">
		<h2 {id} class="font-medium">{title}</h2>
		{#if description}<p class="text-muted-foreground">{description}</p>{/if}
	</div>
	{@render children?.()}
</div>
