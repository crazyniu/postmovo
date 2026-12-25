<script lang="ts">
	import type { ComponentProps, Snippet } from 'svelte';
	import * as Collapsible from '@openpost/ui/components/collapsible';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { cn } from '#lib/utils.ts';

	type Props = Omit<ComponentProps<typeof Collapsible.Root>, 'class' | 'children' | 'child'> & {
		/** Sentence-case label; never rendered uppercase. */
		summary: string;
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

<Collapsible.Root bind:open class={cn(boxed && 'rounded-lg border', className)} {...restProps}>
	<Collapsible.Trigger
		class={cn(
			'group/disclosure flex w-full items-center gap-1.5 rounded-lg py-2 text-start text-sm font-medium outline-none hover:underline focus-visible:ring-3 focus-visible:ring-ring/50',
			boxed && 'px-3',
			summaryClass
		)}
	>
		<ThemeIcon
			role="chevron-right"
			class="size-3.5 shrink-0 text-muted-foreground group-open:hidden"
		/>
		<ThemeIcon
			role="chevron-down"
			class="size-4 shrink-0 text-muted-foreground transition-transform group-data-[state=open]/disclosure:rotate-180 motion-reduce:transition-none"
		/>
		<span class="min-w-0 flex-1 truncate">{summary}</span>
		{#if summaryEnd}
			<span class="ms-auto shrink-0">{@render summaryEnd()}</span>
		{/if}
	</Collapsible.Trigger>
	<Collapsible.Content class="pt-2">
		{@render children()}
	</Collapsible.Content>
</Collapsible.Root>
