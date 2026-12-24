<script lang="ts">
	// PostMovo fork: the row of controls above a list.
	import type { HTMLAttributes } from 'svelte/elements';

	let { children, ...restProps }: HTMLAttributes<HTMLDivElement> = $props();
</script>

<div data-slot="page-toolbar" {...restProps}>{@render children?.()}</div>
