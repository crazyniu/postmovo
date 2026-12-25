<script lang="ts" generics="T">
	import { BarChart, Highlight, Labels, type ChartState } from 'layerchart';
	import type { Snippet } from 'svelte';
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
		type ValueFormat
	} from './plot.js';

	/** One number for each name or day, as bars. */
	let {
		data,
		x,
		series,
		labels = false,
		xMark,
		height = 240,
		format,
		locale,
		ariaLabel
	}: {
		data: readonly T[];
		x: Accessor<T, string | number>;
		series: readonly [ChartSeries<T>];
		/** Writes the number above every bar, where the bars leave room for it. */
		labels?: boolean;
		/** Stands under a bar instead of its written x label, such as a logo. */
		xMark?: Snippet<[T]>;
		height?: number;
		format?: ValueFormat;
		locale?: string;
		ariaLabel: string;
	} = $props();

	/** Widest a bar gets, so two bars do not fill a whole card. */
	const maxWidth = 64;
	const labelRoom = 34;
	const markSize = 24;

	let context = $state<ChartState<ChartRow>>();
	let width = $state(0);
	const formatValue = $derived(toFormatter(format, locale));
	const rows = $derived(chartRows(data, x, series));
	const scale = $derived(niceScale(shownValues(rows)));
	const band = $derived(width / Math.max(1, rows.length));
	const bandPadding = $derived(band ? Math.max(0.25, 1 - maxWidth / band) : 0.25);
</script>

{#snippet logo({ props, index }: { props: { x?: number | string; y?: number | string }; index: number })}
	{@const datum = data[index]}
	{#if xMark && datum !== undefined}
		<foreignObject
			x={Number(props.x) - markSize / 2}
			y={Number(props.y)}
			width={markSize}
			height={markSize}
		>
			<span class="grid size-6 place-items-center">{@render xMark(datum)}</span>
		</foreignObject>
	{/if}
{/snippet}

<ChartFrame {rows} {series} {context} {height} {formatValue} {ariaLabel}>
	<BarChart
		bind:context
		data={rows}
		x="x"
		yDomain={[scale.min, scale.max]}
		{bandPadding}
		series={plotSeries(rows, series)}
		rule={false}
		padding={{ top: labels ? 20 : 8, right: 0, bottom: xMark ? markSize + 8 : 'auto', left: 'auto' }}
		onResize={(size) => (width = size.width)}
		props={{
			bars: { stroke: 'none', radius: 6 },
			highlight: { area: { fill: 'none' } },
			xAxis: {
				tickOcclusion: xMark ? false : { padding: 8 },
				format: (at: number) => rows[at]?.label ?? '',
				tickLabel: xMark ? logo : undefined
			},
			yAxis: { ticks: [...scale.ticks], format: formatValue }
		}}
	>
		{#snippet belowMarks()}<Highlight area={{ class: 'fill-muted' }} />{/snippet}
		{#snippet aboveMarks()}
			{#if labels && band >= labelRoom}
				<Labels
					seriesKey="s0"
					data={rows.filter((row) => row.values[0])}
					offset={6}
					format={formatValue}
					class="font-medium"
				/>
			{/if}
		{/snippet}
		{#snippet tooltip()}<ChartReadout {rows} {formatValue} />{/snippet}
	</BarChart>
</ChartFrame>
