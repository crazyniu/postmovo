<script lang="ts">
	// PostMovo fork: a titled box of rows.
	import type { Snippet } from 'svelte';
	import type { HTMLAttributes } from 'svelte/elements';

	let {
		title = '',
		tools,
		children,
		...restProps
	}: Omit<HTMLAttributes<HTMLElement>, 'title'> & {
		title?: string;
		/** At the end of the title's line. */
		tools?: Snippet;
	} = $props();
	const titleId = $props.id();
</script>

<section data-slot="panel" aria-labelledby={title ? titleId : undefined} {...restProps}>
	{#if title}
		<div data-slot="panel-title">
			<h3 id={titleId}>{title}</h3>
			{@render tools?.()}
		</div>
	{/if}
	<div data-slot="panel-body">{@render children?.()}</div>
</section>
