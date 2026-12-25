<script lang="ts">
	// What takes the room the other controls leave: the search, or nothing.
	import type { Snippet } from 'svelte';

	let {
		narrow = false,
		children
	}: {
		/** Gives way sooner, so long words beside it stay on the same line. */
		narrow?: boolean;
		children?: Snippet;
	} = $props();
</script>

<div data-slot="page-toolbar-fill" data-narrow={narrow || undefined}>{@render children?.()}</div>
