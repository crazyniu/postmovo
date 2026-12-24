<script lang="ts" generics="T">
	import CartesianChart from './cartesian-chart.svelte';
	import {
		hasValue,
		monotonePath,
		niceScale,
		readValue,
		toFormatter,
		type Accessor,
		type ChartContext,
		type ChartSeries,
		type NonEmpty,
		type Scale,
		type ValueFormat
	} from './cartesian.js';

	/**
	 * An area chart: each series is a crisp line over a pale fill of its colour,
	 * or only the line. A series without its first values starts later.
	 */
	let {
		data,
		x,
		at,
		series,
		fill = true,
		dots = false,
		legend,
		scale: fixedScale,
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
		/** Several lines are easier to follow without their fills. */
		fill?: boolean;
		/** Marks every point, for a few readings that are not days. */
		dots?: boolean;
		/** Leave the legend out where the page names the series itself. */
		legend?: boolean;
		/** Ticks of its own, such as 0 to 100 %. */
		scale?: Scale;
		height?: number;
		format?: ValueFormat;
		locale?: string;
		ariaLabel: string;
	} = $props();

	const formatValue = $derived(toFormatter(format, locale));
	const values = $derived(series.map((entry) => data.map((datum) => readValue(datum, entry.value))));
	const scale = $derived(fixedScale ?? niceScale(values.flat()));

	const shapesFor = ({ xAt, yAt }: ChartContext) =>
		series.map((entry, seriesIndex) => {
			const row = values[seriesIndex] ?? [];
			const points = data.flatMap((datum, index) =>
				hasValue(datum, entry.value) ? [{ x: xAt(index), y: yAt(row[index] ?? 0) }] : []
			);
			const line = monotonePath(points);
			const baseline = yAt(0);
			const [first, last] = [points[0], points.at(-1)];
			const area = first && last ? `${line}L${last.x} ${baseline}L${first.x} ${baseline}Z` : '';
			return { area, color: entry.color, key: entry.label, line, points, seriesIndex };
		});
</script>

{#snippet marks(context: ChartContext)}
	{#each shapesFor(context) as shape (shape.key)}
		<g opacity={context.opacityOf(shape.seriesIndex)} class="series">
			{#if fill}<path d={shape.area} fill={shape.color} opacity="0.2" />{/if}
			<path
				d={shape.line}
				fill="none"
				stroke={shape.color}
				stroke-width="1.5"
				stroke-linejoin="round"
				stroke-linecap="round"
			/>
			{#each shape.points as point, index (index)}
				{#if dots || shape.points.length === 1}
					<circle cx={point.x} cy={point.y} r="3" fill={shape.color} />
				{/if}
			{/each}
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
		series.flatMap((entry, seriesIndex) => {
			const datum = data[index];
			return datum !== undefined && hasValue(datum, entry.value)
				? [{ seriesIndex, y: yAt(values[seriesIndex]?.[index] ?? 0) }]
				: [];
		})}
	{marks}
	{legend}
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
