<script lang="ts" generics="T">
	import { curveMonotoneX } from 'd3-shape';
	import { Area, AreaChart, LinearGradient, LineChart, type ChartState } from 'layerchart';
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
		type Scale,
		type ValueFormat
	} from './plot.js';

	/** Numbers over time: a line over its pale area, or several lines. */
	let {
		data,
		x,
		at,
		series,
		fill = true,
		dots = false,
		legend = true,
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

	let context = $state<ChartState<ChartRow>>();
	const formatValue = $derived(toFormatter(format, locale));
	const rows = $derived(chartRows(data, x, series, at));
	const scale = $derived(fixedScale ?? niceScale(shownValues(rows)));
	const lines = $derived(plotSeries(rows, series));
	const labels = $derived(new Map(rows.map((row) => [row.x, row.label])));

	/** One reading makes no line, so it shows as a point. */
	const alone = $derived(
		series.some((_, index) => rows.filter((row) => row.values[index] !== undefined).length === 1)
	);

	const shared = $derived({
		data: rows.filter((row) => row.values.some((value) => value !== undefined)),
		x: 'x',
		xDomain: [rows[0]?.x ?? 0, rows.at(-1)?.x ?? 0],
		yDomain: [scale.min, scale.max],
		yNice: false,
		series: lines,
		seriesLayout: 'overlap' as const,
		legend: legend && series.length > 1,
		points: dots || alone ? { r: 4 } : false,
		padding: { top: 8, right: 'auto' as const, bottom: 'auto' as const, left: 'auto' as const },
		props: {
			spline: { curve: curveMonotoneX, strokeWidth: 2 },
			highlight: { points: { r: 5, motion: 'none' as const } },
			xAxis: {
				ticks: rows.map((row) => row.x),
				// Clear of the lowest number on the other axis.
				tickLength: 10,
				tickOcclusion: { padding: 24 },
				format: (value: number) => labels.get(value) ?? ''
			},
			yAxis: { ticks: [...scale.ticks], format: formatValue }
		}
	});
</script>

{#snippet tooltip()}<ChartReadout {rows} {formatValue} />{/snippet}

<ChartFrame {rows} {series} {context} {height} {formatValue} {ariaLabel}>
	{#if fill}
		<AreaChart bind:context {...shared} {tooltip}>
			{#snippet marks({ context })}
				{#each context.series.visibleSeries as line (line.key)}
					<LinearGradient
						stops={[
							[0.05, `color-mix(in oklab, ${line.color} 40%, transparent)`],
							[0.95, `color-mix(in oklab, ${line.color} 5%, transparent)`]
						]}
						vertical
					>
						{#snippet children({ gradient })}
							<Area
								seriesKey={line.key}
								curve={curveMonotoneX}
								line={{ stroke: line.color, strokeWidth: 2 }}
								fill={gradient}
							/>
						{/snippet}
					</LinearGradient>
				{/each}
			{/snippet}
		</AreaChart>
	{:else}
		<LineChart bind:context {...shared} {tooltip} />
	{/if}
</ChartFrame>
