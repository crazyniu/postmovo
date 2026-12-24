<script lang="ts" generics="T">
	import CartesianChart from './cartesian-chart.svelte';
	import {
		hasValue,
		niceScale,
		readValue,
		toFormatter,
		type Accessor,
		type ChartContext,
		type ChartSeries,
		type NonEmpty,
		type ValueFormat
	} from './cartesian.js';

	/** Dots over a few named steps, one colour for each series. A missing value has no dot. */
	let {
		data,
		x,
		series,
		legend,
		height = 240,
		format,
		locale,
		ariaLabel
	}: {
		data: readonly T[];
		x: Accessor<T, string | number>;
		series: NonEmpty<ChartSeries<T>>;
		/** Leave the legend out where the page names the series itself. */
		legend?: boolean;
		height?: number;
		format?: ValueFormat;
		locale?: string;
		ariaLabel: string;
	} = $props();

	const RADIUS = 5;
	const formatValue = $derived(toFormatter(format, locale));
	const measured = $derived(
		data.flatMap((datum) =>
			series.flatMap((entry) => (hasValue(datum, entry.value) ? readValue(datum, entry.value) : []))
		)
	);

	/** The series stand side by side within a step, so equal values do not cover each other. */
	const dotsAt = (index: number, { band, xAt, yAt }: ChartContext) => {
		const gap = Math.min(RADIUS * 3, band / (series.length + 1));
		return series.flatMap((entry, seriesIndex) => {
			const datum = data[index];
			if (datum === undefined || !hasValue(datum, entry.value)) return [];
			const offset = (seriesIndex - (series.length - 1) / 2) * gap;
			return [{ seriesIndex, x: xAt(index) + offset, y: yAt(readValue(datum, entry.value)) }];
		});
	};
</script>

{#snippet marks(context: ChartContext)}
	{#each data as _, index (index)}
		{#each dotsAt(index, context) as dot (dot.seriesIndex)}
			<circle
				cx={dot.x}
				cy={dot.y}
				r={RADIUS}
				fill={series[dot.seriesIndex]?.color}
				opacity={context.opacityOf(dot.seriesIndex)}
				stroke="var(--card)"
				stroke-width="2"
			/>
		{/each}
	{/each}
{/snippet}

<CartesianChart
	{data}
	{x}
	{series}
	scale={niceScale(measured)}
	layout="band"
	{height}
	{formatValue}
	pointsAt={(index, context) => dotsAt(index, context)}
	{marks}
	{legend}
	{ariaLabel}
/>
