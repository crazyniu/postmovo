<script lang="ts" generics="T">
	import CartesianChart from './cartesian-chart.svelte';
	import {
		monotonePath,
		niceScale,
		readValue,
		toFormatter,
		type Accessor,
		type ChartContext,
		type ChartSeries,
		type NonEmpty,
		type ValueFormat
	} from './cartesian.js';

	/** An area chart: each series is a crisp line over a pale fill of its colour. */
	let {
		data,
		x,
		at,
		series,
		height = 240,
		format,
		locale,
		ariaLabel
	}: {
		data: readonly T[];
		x: Accessor<T, string | number>;
		/** Where a point stands on the x axis, such as its time; without it points are evenly spaced. */
		at?: Accessor<T, number>;
		series: NonEmpty<ChartSeries<T>>;
		height?: number;
		format?: ValueFormat;
		locale?: string;
		ariaLabel: string;
	} = $props();

	const formatValue = $derived(toFormatter(format, locale));
	const values = $derived(series.map((entry) => data.map((datum) => readValue(datum, entry.value))));
	const scale = $derived(niceScale(values.flat()));

	const shapesFor = ({ xAt, yAt }: ChartContext) =>
		series.map((entry, seriesIndex) => {
			const row = values[seriesIndex] ?? [];
			const line = monotonePath(row.map((value, index) => ({ x: xAt(index), y: yAt(value) })));
			const baseline = yAt(0);
			const area = row.length > 0 ? `${line}L${xAt(row.length - 1)} ${baseline}L${xAt(0)} ${baseline}Z` : '';
			return { area, color: entry.color, key: entry.label, line, seriesIndex };
		});
</script>

{#snippet marks(context: ChartContext)}
	{#each shapesFor(context) as shape (shape.key)}
		<g opacity={context.opacityOf(shape.seriesIndex)} class="series">
			<path d={shape.area} fill={shape.color} opacity="0.2" />
			<path
				d={shape.line}
				fill="none"
				stroke={shape.color}
				stroke-width="1.5"
				stroke-linejoin="round"
				stroke-linecap="round"
			/>
		</g>
	{/each}
{/snippet}

<CartesianChart
	{data}
	{x}
	{at}
	{series}
	{scale}
	layout="point"
	{height}
	{formatValue}
	pointsAt={(index, { yAt }) =>
		values.map((row, seriesIndex) => ({ seriesIndex, y: yAt(row[index] ?? 0) }))}
	{marks}
	{ariaLabel}
/>

<style>
	.series {
		transition: opacity 200ms ease-out;
	}
	@media (prefers-reduced-motion: reduce) {
		.series {
			transition: none;
		}
	}
</style>
