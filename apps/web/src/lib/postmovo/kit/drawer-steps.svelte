<script lang="ts">
	// Beside the close button of a drawer: where its entry stands in the list,
	// and the ways to the one before and after it.
	import { Button } from '@openpost/ui/components/button';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';

	let {
		place = '',
		previousLabel,
		nextLabel,
		previous,
		next
	}: {
		/** Such as "3 of 40". */
		place?: string;
		previousLabel: string;
		nextLabel: string;
		/** Left out at either end of the list. */
		previous?: (() => void) | undefined;
		next?: (() => void) | undefined;
	} = $props();
</script>

{#snippet step(label: string, icon: 'chevron-left' | 'chevron-right', go?: () => void)}
	<!-- At either end the button keeps the focus, so the keyboard can turn back. -->
	<Button
		variant="ghost"
		size="icon-xs"
		class={go ? undefined : 'opacity-40'}
		aria-label={label}
		title={label}
		aria-disabled={!go}
		onclick={() => go?.()}><ThemeIcon role={icon} class="size-4" /></Button
	>
{/snippet}

{#if place}<span class="text-muted-foreground tabular-nums">{place}</span>{/if}
{#if previous || next}
	{@render step(previousLabel, 'chevron-left', previous)}
	{@render step(nextLabel, 'chevron-right', next)}
{/if}
