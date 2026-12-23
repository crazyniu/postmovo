<script lang="ts">
	import type { Snippet } from 'svelte';
	import { cn } from '#lib/utils.ts';

	type Props = {
		/** Heading level. Section groups default to h2; sub-groups use h3 without flattening hierarchy. */
		level?: 2 | 3 | 4;
		/** Forwarded so existing section aria-labelledby wiring keeps working. */
		id?: string;
		class?: string;
		children?: Snippet;
	};

	let { level = 2, id, class: className, children }: Props = $props();

	const headingClass = 'text-base leading-6 font-semibold';
</script>

{#if level === 3}
	<h3 {id} data-slot="section-heading" class={cn(headingClass, className)}>
		{@render children?.()}
	</h3>
{:else if level === 4}
	<h4 {id} data-slot="section-heading" class={cn(headingClass, className)}>
		{@render children?.()}
	</h4>
{:else}
	<h2 {id} data-slot="section-heading" class={cn(headingClass, className)}>
		{@render children?.()}
	</h2>
{/if}
