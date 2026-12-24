<script lang="ts">
	// One card. An element inside it with `data-cover` takes clicks anywhere on
	// the card; other controls stay above that with `data-above`.
	import type { HTMLLiAttributes } from 'svelte/elements';

	let { children, ...restProps }: HTMLLiAttributes = $props();
</script>

<li data-slot="card-grid-item" {...restProps}>{@render children?.()}</li>
