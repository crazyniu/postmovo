<script lang="ts">
	// What takes the room the other controls leave: the search, or nothing.
	import type { Snippet } from 'svelte';

	let { children }: { children?: Snippet } = $props();
</script>

<div data-slot="page-toolbar-fill">{@render children?.()}</div>
