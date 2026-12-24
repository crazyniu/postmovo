<script lang="ts" generics="Bar extends { total: number; errors: number }">
	// How much happened, step by step; the failed part stands on top in red.
	let {
		bars,
		label,
		barLabel
	}: { bars: readonly Bar[]; label: string; barLabel: (bar: Bar) => string } = $props();

	const highest = $derived(Math.max(1, ...bars.map((bar) => bar.total)));
	const percent = (part: number, whole: number) => (whole ? (part / whole) * 100 : 0);
</script>

<div data-slot="activity-bars" role="img" aria-label={label}>
	{#each bars as bar, index (index)}
		<div
			data-slot="activity-bar"
			style:height="{percent(bar.total, highest)}%"
			title={barLabel(bar)}
		>
			<span style:height="{percent(bar.errors, bar.total)}%"></span>
		</div>
	{/each}
</div>
