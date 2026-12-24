<script lang="ts">
	import type { Snippet } from 'svelte';
	import type { HTMLDetailsAttributes } from 'svelte/elements';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { cn } from '#lib/utils.ts';

	type Props = Omit<HTMLDetailsAttributes, 'open' | 'class'> & {
		/** Sentence-case label; never rendered uppercase. */
		summary: string;
		open?: boolean;
		class?: string;
		summaryClass?: string;
		/** Bordered row treatment for grouped settings. */
		boxed?: boolean;
		/** End-of-row content, such as a status hint or quiet badge. */
		summaryEnd?: Snippet;
		children: Snippet;
	};

	let {
		summary,
		open = $bindable(false),
		class: className = '',
		summaryClass = '',
		boxed = false,
		summaryEnd,
		children,
		...restProps
	}: Props = $props();
</script>

<details bind:open class={cn('group', boxed && 'rounded-lg border', className)} {...restProps}>
	<summary
		class={cn(
			'flex min-h-11 cursor-pointer list-none items-center gap-1.5 rounded-md py-2 text-sm font-medium text-foreground select-none focus-visible:outline-2 focus-visible:outline-ring [&::-webkit-details-marker]:hidden',
			boxed && 'px-4 py-3',
			summaryClass
		)}
	>
		<ThemeIcon
			role="chevron-right"
			class="size-3.5 shrink-0 text-muted-foreground group-open:hidden"
		/>
		<ThemeIcon
			role="chevron-down"
			class="hidden size-3.5 shrink-0 text-muted-foreground group-open:block"
		/>
		<span class="min-w-0 flex-1 truncate">{summary}</span>
		{#if summaryEnd}
			<span class="ms-auto shrink-0">{@render summaryEnd()}</span>
		{/if}
	</summary>
	<div class="pt-2">
		{@render children()}
	</div>
</details>
