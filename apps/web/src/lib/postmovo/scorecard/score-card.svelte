<script lang="ts">
	// PostMovo fork: one scorecard number with its name and what it means.
	import type { Snippet } from 'svelte';
	import { Tip } from '@openpost/ui/components/tooltip';
	import { ProtectedIcon, ThemeIcon } from '@openpost/ui/themes/icons/index';
	import type { ThemeIconRole } from '@openpost/ui/themes/index';

	let {
		icon,
		mark,
		tone,
		value,
		label,
		hint,
		badge
	}: {
		icon: ThemeIconRole;
		/** Drawn in place of the icon, for a mark the theme set has no role for. */
		mark?: Snippet;
		/** Classes for the icon tile, such as bg-success/15 text-success-foreground. */
		tone: string;
		value: string;
		label: string;
		/** What the number means, under the name in the tooltip. */
		hint: string;
		/** Beside the number: a status chip, a change or a link. */
		badge?: Snippet;
	} = $props();
</script>

<!-- On a phone the name and its number share one line. -->
<div class="flex items-center gap-3 rounded-xl border bg-card p-5 max-sm:p-3">
	<span class={['grid size-10 shrink-0 place-items-center rounded-md', tone]}>
		{#if mark}{@render mark()}{:else}<ThemeIcon role={icon} class="size-5" />{/if}
	</span>
	<span
		class="min-w-0 max-sm:flex max-sm:flex-1 max-sm:flex-row-reverse max-sm:items-center max-sm:justify-between max-sm:gap-2"
	>
		<span class="flex flex-wrap items-center gap-2 max-sm:justify-end">
			<span class="text-xl font-semibold tabular-nums">{value}</span>
			{@render badge?.()}
		</span>
		<span class="flex items-center gap-1 text-sm text-muted-foreground">
			{label}
			<Tip {label} {hint} side="top">
				{#snippet trigger(tipProps)}
					<button
						{...tipProps}
						type="button"
						class="grid size-5 place-items-center rounded-full hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none [@media(pointer:coarse)]:size-8"
						aria-label={hint}
					>
						<ProtectedIcon icon="info" class="size-3.5" />
					</button>
				{/snippet}
			</Tip>
		</span>
	</span>
</div>
