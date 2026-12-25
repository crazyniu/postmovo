<script lang="ts" generics="Bar extends { total: number; errors: number }">
	// How much happened, step by step; the failed part stands on top in red. A
	// step can open for a closer look.
	let {
		bars,
		label,
		barLabel,
		onpick
	}: {
		bars: readonly Bar[];
		label: string;
		barLabel: (bar: Bar) => string;
		onpick?: (bar: Bar) => void;
	} = $props();

	const highest = $derived(Math.max(1, ...bars.map((bar) => bar.total)));
	const percent = (part: number, whole: number) => (whole ? (part / whole) * 100 : 0);
</script>

{#snippet column(bar: Bar)}
	<span data-slot="activity-bar" style:height="{percent(bar.total, highest)}%">
		<span style:height="{percent(bar.errors, bar.total)}%"></span>
	</span>
{/snippet}

<div data-slot="activity-bars" role={onpick ? 'group' : 'img'} aria-label={label}>
	{#each bars as bar, index (index)}
		{#if onpick && bar.total}
			<button
				type="button"
				data-slot="activity-step"
				title={barLabel(bar)}
				aria-label={barLabel(bar)}
				onclick={() => onpick(bar)}
			>
				{@render column(bar)}
			</button>
		{:else}
			<span data-slot="activity-step" title={barLabel(bar)}>{@render column(bar)}</span>
		{/if}
	{/each}
</div>
