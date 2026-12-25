<script lang="ts" generics="T">
	import { BarChart, Highlight, Points, type ChartState } from 'layerchart';
	import ChartFrame from './chart-frame.svelte';
	import ChartReadout from './chart-readout.svelte';
	import {
		chartRows,
		niceScale,
		plotSeries,
		shownValues,
		toFormatter,
		type Accessor,
		type ChartRow,
		type ChartSeries,
		type NonEmpty,
		type ValueFormat
	} from './plot.js';

	/** Dots over a few named steps, one colour for each series. A missing value has no dot. */
	let {
		data,
		x,
		series,
		height = 240,
		format,
		locale,
		ariaLabel
	}: {
		data: readonly T[];
		x: Accessor<T, string | number>;
		series: NonEmpty<ChartSeries<T>>;
		height?: number;
		format?: ValueFormat;
		locale?: string;
		ariaLabel: string;
	} = $props();

	const radius = 5;

	let context = $state<ChartState<ChartRow>>();
	const formatValue = $derived(toFormatter(format, locale));
	const rows = $derived(chartRows(data, x, series));
	const scale = $derived(niceScale(shownValues(rows)));
	const dots = $derived(plotSeries(rows, series));
	// The series stand side by side within a step, so equal values do not cover each other.
	const offset = (index: number) => (index - (series.length - 1) / 2) * radius * 3;
</script>

<ChartFrame {rows} {series} {context} {height} {formatValue} {ariaLabel}>
	<BarChart
		bind:context
		data={rows}
		x="x"
		yDomain={[scale.min, scale.max]}
		series={dots}
		seriesLayout="overlap"
		legend={series.length > 1}
		rule={false}
		padding={{ top: 8, right: 0, bottom: 'auto', left: 'auto' }}
		props={{
			highlight: { area: { fill: 'none' } },
			xAxis: { tickOcclusion: { padding: 8 }, format: (at: number) => rows[at]?.label ?? '' },
			yAxis: { ticks: [...scale.ticks], format: formatValue }
		}}
	>
		{#snippet belowMarks()}<Highlight area={{ class: 'fill-muted' }} />{/snippet}
		{#snippet marks({ context })}
			{#each context.series.visibleSeries as line (line.key)}
				<Points
					seriesKey={line.key}
					r={radius}
					offsetX={(_, { xScale }) =>
						xScale.bandwidth() / 2 + offset(dots.findIndex((entry) => entry.key === line.key))}
					fill={line.color}
				/>
			{/each}
		{/snippet}
		{#snippet tooltip()}<ChartReadout {rows} {formatValue} />{/snippet}
	</BarChart>
</ChartFrame>
