<script lang="ts">
	// One number of the scorecard with its name and what it means.
	import type { Snippet } from 'svelte';
	import { Tip } from '@openpost/ui/components/tooltip';
	import { ProtectedIcon, ThemeIcon } from '@openpost/ui/themes/icons/index';
	import type { ThemeIconRole } from '@openpost/ui/themes/index';

	let {
		icon,
		value,
		label,
		hint,
		children
	}: {
		icon: ThemeIconRole;
		value: string;
		label: string;
		/** What the number means. */
		hint: string;
		/** Beside the number: a state, a change or a link. */
		children?: Snippet;
	} = $props();
</script>

<div data-slot="score">
	<span data-slot="icon-tile"><ThemeIcon role={icon} class="size-5" /></span>
	<div class="min-w-0">
		<p class="flex items-center gap-2">
			{#if value}<span class="text-lg font-medium tabular-nums">{value}</span>{/if}
			{@render children?.()}
		</p>
		<p class="flex items-center gap-1 text-muted-foreground">
			{label}
			<Tip {label} {hint} side="top">
				{#snippet trigger(tipProps)}
					<button
						{...tipProps}
						type="button"
						class="grid size-5 place-items-center hover:text-foreground"
						aria-label={hint}
					>
						<ProtectedIcon icon="info" class="size-3.5" />
					</button>
				{/snippet}
			</Tip>
		</p>
	</div>
</div>
