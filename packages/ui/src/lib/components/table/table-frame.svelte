<script lang="ts">
	// PostMovo fork: the card a page's table sits in; the global page-parts.css
	// gives the table inside its look.
	import type { HTMLAttributes } from 'svelte/elements';

	let {
		density = 'default',
		children,
		...restProps
	}: HTMLAttributes<HTMLDivElement> & {
		/** `compact` is for rows of one line, such as a log. */
		density?: 'default' | 'compact';
	} = $props();
</script>

<div data-slot="table-frame" data-density={density} {...restProps}>{@render children?.()}</div>
