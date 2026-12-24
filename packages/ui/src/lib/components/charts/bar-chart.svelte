<script lang="ts" generics="T">
	import type { Snippet } from 'svelte';
	import CartesianChart from './cartesian-chart.svelte';
	import {
		niceScale,
		readValue,
		toFormatter,
		type Accessor,
		type ChartContext,
		type ChartSeries,
		type NonEmpty,
		type ValueFormat
	} from './cartesian.js';

	/** A bar chart. Several series stack, each leaving a thin gap above the one below. */
	let {
		data,
		x,
		series,
		labels = 'none',
		legend,
		xMark,
		height = 240,
		format,
		locale,
		ariaLabel
	}: {
		data: readonly T[];
		x: Accessor<T, string | number>;
		series: NonEmpty<ChartSeries<T>>;
		/** Writes the total above every bar, or above the last one while nothing is read out. */
		labels?: 'none' | 'last' | 'all';
		/** Leave the legend out where the page names the series itself. */
		legend?: boolean;
		/** Stands under a bar instead of its written x label, such as a logo. */
		xMark?: Snippet<[T]>;
		height?: number;
		format?: ValueFormat;
		locale?: string;
		ariaLabel: string;
	} = $props();

	/** Widest a bar gets, so wide charts keep air between bars. */
	const MAX_WIDTH = 36;
	const GAP = 2;

	const formatValue = $derived(toFormatter(format, locale));
	const values = $derived(
		data.map((datum) => series.map((entry) => Math.max(0, readValue(datum, entry.value))))
	);
	const totals = $derived(values.map((row) => row.reduce((sum, value) => sum + value, 0)));
	/** Totals stand above their bars only where the bars leave room for them. */
	const LABEL_ROOM = 34;

	type Bar = { seriesIndex: number; x: number; y: number; width: number; height: number };

	const barsAt = (index: number, { band, xAt, yAt }: ChartContext): Bar[] => {
		const width = Math.max(2, Math.round(Math.min(MAX_WIDTH, band * 0.65)));
		const left = Math.round(xAt(index) - width / 2);
		const zero = Math.round(yAt(0));
		let top = zero;
		let running = 0;
		return (values[index] ?? []).flatMap((value, seriesIndex) => {
			if (value === 0) return [];
			running += value;
			const y = Math.round(yAt(running));
			const height = (top === zero ? zero : top - GAP) - y;
			top = y;
			return height > 0 ? [{ height, seriesIndex, width, x: left, y }] : [];
		});
	};
</script>

{#snippet marks(context: ChartContext)}
	{@const last = data.length - 1}
	{@const every = labels === 'all' && context.band >= LABEL_ROOM}
	{#each data as _, index (index)}
		{#each barsAt(index, context) as bar (bar.seriesIndex)}
			<rect
				x={bar.x}
				y={bar.y}
				width={bar.width}
				height={bar.height}
				fill={series[bar.seriesIndex]?.color}
				opacity={context.opacityOf(bar.seriesIndex)}
				shape-rendering="crispEdges"
				class="bar"
			/>
		{/each}
	{/each}
	{#each totals as total, index (index)}
		{#if total > 0 && (every || (labels !== 'none' && index === last && !context.scrubbing))}
			<text x={context.xAt(index)} y={context.yAt(total) - 6} text-anchor="middle" class="total"
				>{formatValue(total)}</text
			>
		{/if}
	{/each}
{/snippet}

<CartesianChart
	{data}
	{x}
	{series}
	scale={niceScale(totals)}
	layout="band"
	{height}
	{formatValue}
	pointsAt={(index, context) => barsAt(index, context)}
	{marks}
	{legend}
	{xMark}
	{ariaLabel}
/>

<style>
	.bar {
		transition: opacity 200ms ease-out;
	}
	.total {
		fill: var(--foreground);
		font-family: var(--theme-font-sans);
		font-size: 0.8125rem;
		font-weight: 500;
		font-variant-numeric: tabular-nums;
	}
	@media (prefers-reduced-motion: reduce) {
		.bar {
			transition: none;
		}
	}
</style>
