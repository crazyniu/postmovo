<script lang="ts">
	// What a table row is about: opens it, and gives way to a long name.
	import type { HTMLButtonAttributes } from 'svelte/elements';

	let { class: extra, children, ...rest }: HTMLButtonAttributes = $props();
</script>

<button
	type="button"
	{...rest}
	class={[
		'max-w-full min-w-0 truncate rounded-md text-start font-medium outline-none focus-visible:ring-3 focus-visible:ring-ring/50',
		extra
	]}
>
	{@render children?.()}
</button>
