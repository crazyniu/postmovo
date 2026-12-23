<script lang="ts">
	import type { Snippet } from 'svelte';
	import { cn } from '#lib/utils.ts';

	type Props = {
		title: string;
		description?: string;
		actions?: Snippet;
		class?: string;
	};

	let { title, description, actions, class: className }: Props = $props();
</script>

<header data-slot="section-header" class={cn('section-header flex flex-col gap-3', className)}>
	<div class="min-w-0">
		<h2 class="text-base leading-6 font-semibold">{title}</h2>
		{#if description}
			<p class="mt-1 max-w-2xl text-sm leading-5 text-muted-foreground">{description}</p>
		{/if}
	</div>
	{#if actions}
		<div class="section-header-actions flex w-full shrink-0 flex-wrap items-center gap-2">
			{@render actions()}
		</div>
	{/if}
</header>

<style>
	@container (min-width: 36rem) {
		.section-header {
			flex-direction: row;
			align-items: flex-start;
			justify-content: space-between;
		}

		.section-header-actions {
			width: auto;
			justify-content: flex-end;
		}
	}
</style>
