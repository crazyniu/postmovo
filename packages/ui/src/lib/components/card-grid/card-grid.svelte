<script lang="ts">
	// PostMovo fork: a list shown as cards, as many side by side as fit.
	import type { HTMLAttributes } from 'svelte/elements';

	let { children, ...restProps }: HTMLAttributes<HTMLDivElement> = $props();
</script>

<div role="list" data-slot="card-grid" {...restProps}>{@render children?.()}</div>
