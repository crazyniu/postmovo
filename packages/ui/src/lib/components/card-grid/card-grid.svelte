<script lang="ts">
	// PostMovo fork: a list shown as cards, as many side by side as fit.
	import type { HTMLAttributes } from 'svelte/elements';

	let { children, ...restProps }: HTMLAttributes<HTMLUListElement> = $props();
</script>

<ul data-slot="card-grid" {...restProps}>{@render children?.()}</ul>
