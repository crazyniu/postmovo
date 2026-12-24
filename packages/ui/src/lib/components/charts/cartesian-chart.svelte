<script lang="ts" generics="T">
	import './chart.css';
	import type { Snippet } from 'svelte';
	import { getUiMessages } from '../../messages.js';
	import {
		DIMMED,
		estimateLabelWidth,
		hasValue,
		labelAnchor,
		layoutPlot,
		readLabel,
		readValue,
		xLabelIndices,
		type Accessor,
		type ChartContext,
		type ChartSeries,
		type NonEmpty,
		type ReadoutRow,
		type Scale,
		type ScrubPoint
	} from './cartesian.js';

	/**
	 * The shared frame behind AreaChart and BarChart: measuring, scales, axes,
	 * the hover and keyboard readout, the legend and the screen-reader table.
	 * Charts pass their marks as a snippet of the layout.
	 */
	let {
		data,
		x,
		at,
		series,
		scale,
		layout,
		height,
		formatValue,
		pointsAt,
		marks,
		legend = true,
		xMark,
		ariaLabel
	}: {
		data: readonly T[];
		x: Accessor<T, string | number>;
		/** Where a point stands on the x axis, such as its time; without it points are evenly spaced. */
		at?: Accessor<T, number>;
		series: NonEmpty<ChartSeries<T>>;
		scale: Scale;
		/** `point`: marks on the ticks, read with a line. `band`: marks between them, read with a column. */
		layout: 'point' | 'band';
		height: number;
		formatValue: (value: number) => string;
		pointsAt: (index: number, context: ChartContext) => readonly ScrubPoint[];
		marks: Snippet<[ChartContext]>;
		/** Leave the legend out where the page names the series itself. */
		legend?: boolean;
		/** Stands under a mark instead of its written x label, such as a logo. */
		xMark?: Snippet<[T]>;
		ariaLabel: string;
	} = $props();

	const messages = getUiMessages();
	const uid = $props.id();
	const READOUT_GAP = 12;

	let root: HTMLDivElement;
	let readoutEl = $state<HTMLDivElement>();
	let width = $state(0);
	let hoveredSeries = $state<number | null>(null);
	let lockedSeries = $state<number | null>(null);
	let scrub = $state<{ index: number; glide: boolean; visible: boolean } | null>(null);

	$effect(() => {
		const observer = new ResizeObserver(([entry]) => {
			if (entry) width = Math.floor(entry.contentRect.width);
		});
		observer.observe(root);
		return () => observer.disconnect();
	});

	const count = $derived(data.length);
	const positions = $derived(at && data.map((datum) => readValue(datum, at)));
	const frame = $derived(
		layoutPlot({ count, formatTick: formatValue, height, layout, positions, scale, width })
	);
	const focus = $derived(hoveredSeries ?? lockedSeries);
	const scrubbing = $derived(scrub?.visible === true);
	const context = $derived<ChartContext | null>(
		width === 0
			? null
			: {
					band: frame.band,
					opacityOf: (index) => (focus === null || focus === index ? 1 : DIMMED),
					plot: frame.plot,
					scrubbing,
					xAt: frame.xAt,
					yAt: frame.yAt
				}
	);

	const rowsFor = (datum: T): readonly ReadoutRow[] =>
		series.map((entry) => ({
			color: entry.color,
			label: entry.label,
			value: hasValue(datum, entry.value) ? formatValue(readValue(datum, entry.value)) : '–'
		}));
	const tableRows = $derived(
		data.map((datum) => ({ label: readLabel(datum, x), values: rowsFor(datum) }))
	);

	const view = $derived.by(() => {
		const glide = String(scrub?.glide ?? false);
		if (scrub === null || context === null) {
			return { activeRow: undefined, activeX: 0, anchorY: frame.plot.bottom, glide, points: [] as readonly ScrubPoint[] };
		}
		const points = pointsAt(scrub.index, context);
		return {
			activeRow: tableRows[scrub.index],
			activeX: frame.xAt(scrub.index),
			anchorY: Math.min(frame.plot.bottom, ...points.map((point) => point.y)),
			glide,
			points
		};
	});
	// Measure x labels in the font they render with, so spacing holds for any theme font and size.
	let labelProbe = $state<SVGTextElement>();
	let measureLabel = $state<(label: string) => number>(estimateLabelWidth);
	$effect(() => {
		const probe = labelProbe;
		const context = probe ? document.createElement('canvas').getContext('2d') : null;
		if (!probe || !context) return;
		let active = true;
		const read = () => {
			if (!active) return;
			const style = getComputedStyle(probe);
			context.font = `${style.fontStyle} ${style.fontWeight} ${style.fontSize} ${style.fontFamily}`;
			measureLabel = (label) => context.measureText(label).width;
		};
		read();
		void document.fonts?.ready.then(read);
		return () => {
			active = false;
		};
	});
	const xShown = $derived(
		xLabelIndices({
			count,
			evenlySpaced: positions === undefined,
			layout,
			plotWidth: frame.plotWidth,
			widthOf: (index) => {
				const datum = data[index];
				return datum === undefined ? 0 : measureLabel(readLabel(datum, x));
			},
			xAt: frame.xAt
		})
	);

	// Sit the readout above the highest marker, or beside the crosshair when there is no room.
	$effect(() => {
		const el = readoutEl;
		if (!el || !scrubbing) return;
		const anchor = { top: frame.plot.top, width, x: view.activeX, y: view.anchorY };
		const { offsetWidth: w, offsetHeight: h } = el;
		const above = anchor.y - h - READOUT_GAP;
		let left = Math.min(Math.max(0, anchor.x - w / 2), Math.max(0, anchor.width - w));
		let top = above;
		if (above < 0) {
			const right = anchor.x + READOUT_GAP;
			left = right + w <= anchor.width ? right : anchor.x - READOUT_GAP - w;
			top = anchor.top;
		}
		el.style.transform = `translate3d(${Math.round(left)}px, ${Math.round(top)}px, 0)`;
	});

	let pointerX: number | null = null;
	let pointerFrame = 0;
	const indexAt = (px: number) => {
		if (layout === 'point') {
			let nearest = 0;
			for (let index = 1; index < count; index += 1) {
				if (Math.abs(frame.xAt(index) - px) < Math.abs(frame.xAt(nearest) - px)) nearest = index;
			}
			return nearest;
		}
		return Math.min(count - 1, Math.max(0, Math.floor((px - frame.plot.left) / frame.band)));
	};
	const hide = () => {
		if (scrub) scrub = { ...scrub, glide: false, visible: false };
	};
	const onpointermove = (event: PointerEvent) => {
		if (count === 0) return;
		pointerX = event.clientX - (event.currentTarget as HTMLElement).getBoundingClientRect().left;
		if (pointerFrame !== 0) return;
		pointerFrame = requestAnimationFrame(() => {
			pointerFrame = 0;
			if (pointerX === null) return;
			const index = indexAt(pointerX);
			if (scrub?.index === index && scrub.visible) return;
			scrub = { glide: scrub?.visible === true, index, visible: true };
		});
	};
	const onpointerleave = () => {
		pointerX = null;
		cancelAnimationFrame(pointerFrame);
		pointerFrame = 0;
		hide();
	};
	const jumpTo = (index: number) => {
		scrub = { glide: false, index: Math.min(count - 1, Math.max(0, index)), visible: true };
	};
	const onkeydown = (event: KeyboardEvent) => {
		if (event.key === 'Escape') {
			hide();
			lockedSeries = null;
			return;
		}
		if (count === 0) return;
		const current = scrub?.index ?? count - 1;
		const page = Math.max(1, Math.round(count / 10));
		const targets: Record<string, number> = {
			ArrowLeft: current - 1,
			ArrowRight: current + 1,
			End: count - 1,
			Home: 0,
			PageDown: current + page,
			PageUp: current - page
		};
		const target = targets[event.key];
		if (target === undefined) return;
		event.preventDefault();
		event.stopPropagation();
		jumpTo(target);
	};
	const onfocus = () => {
		if (scrub?.visible) return;
		scrub = { glide: false, index: scrub?.index ?? count - 1, visible: true };
	};
	$effect(() => () => cancelAnimationFrame(pointerFrame));
</script>

<div class="cartesian">
	<!-- svelte-ignore a11y_no_noninteractive_tabindex, a11y_no_noninteractive_element_interactions (a chart is a focusable group with arrow-key scrubbing) -->
	<div
		bind:this={root}
		class="cartesian-root"
		style:height="{height}px"
		role="group"
		aria-label={ariaLabel}
		aria-roledescription="chart"
		aria-describedby="{uid}-keys"
		tabindex={count > 0 ? 0 : undefined}
		{onpointermove}
		{onpointerleave}
		{onkeydown}
		{onfocus}
		onblur={hide}
	>
		{#if context}
			<svg aria-hidden="true" {width} {height} viewBox="0 0 {width} {height}" class="cartesian-svg">
				<g>
					<text bind:this={labelProbe} class="tick" visibility="hidden"></text>
					{#each scale.ticks as tick, index (tick)}
						<line
							x1={frame.plot.left}
							x2={frame.plot.right}
							y1={Math.round(frame.yAt(tick)) + 0.5}
							y2={Math.round(frame.yAt(tick)) + 0.5}
							class="grid"
							stroke-width="1"
							shape-rendering="crispEdges"
						/>
						<text x={frame.plot.left - 10} y={frame.yAt(tick)} dy="0.32em" text-anchor="end" class="tick"
							>{frame.tickLabels[index]}</text
						>
					{/each}
					{#each data as datum, index (index)}
						{#if !xMark && xShown.has(index)}
							<text
								x={frame.xAt(index)}
								y={height - 6}
								text-anchor={labelAnchor(layout, index, count, frame.band, measureLabel(readLabel(datum, x)))}
								class="tick">{readLabel(datum, x)}</text
							>
						{/if}
					{/each}
				</g>
				{#if layout === 'band'}
					<rect
						data-glide={view.glide}
						x={-frame.band / 2}
						y={frame.plot.top}
						width={frame.band}
						height={frame.plot.bottom - frame.plot.top}
						class="column chart-glide"
						style:opacity={scrubbing ? 1 : 0}
						style:transform="translateX({view.activeX}px)"
					/>
				{/if}
				{@render marks(context)}
				{#if layout === 'point'}
					<g aria-hidden="true">
						<line
							data-glide={view.glide}
							x1="0.5"
							x2="0.5"
							y1={frame.plot.top}
							y2={frame.plot.bottom}
							class="crosshair chart-glide"
							stroke-width="1"
							stroke-dasharray="2 3"
							style:opacity={scrubbing ? 1 : 0}
							style:transform="translateX({Math.round(view.activeX)}px)"
						/>
						{#each series as entry, index (index)}
							{@const point = view.points.find((candidate) => candidate.seriesIndex === index)}
							<circle
								data-glide={view.glide}
								r="4"
								fill={entry.color}
								stroke="var(--background)"
								stroke-width="2"
								class="chart-glide"
								style:opacity={point === undefined || !scrubbing ? 0 : context.opacityOf(index)}
								style:transform="translate({view.activeX}px, {point?.y ?? view.anchorY}px)"
							/>
						{/each}
					</g>
				{/if}
			</svg>
			{#if xMark}
				{#each data as datum, index (index)}
					<span
						aria-hidden="true"
						class="x-mark"
						style:left="{frame.xAt(index)}px"
						style:top="{frame.plot.bottom + 4}px">{@render xMark(datum)}</span
					>
				{/each}
			{/if}
		{/if}
		<div
			bind:this={readoutEl}
			aria-hidden="true"
			data-glide={view.glide}
			data-slot="chart-readout"
			class="chart-readout chart-glide"
			style:opacity={scrubbing ? 1 : 0}
		>
			{#if view.activeRow}
				<div class="chart-readout-label">{view.activeRow.label}</div>
				<div class="chart-readout-rows">
					{#each view.activeRow.values as value, index (index)}
						<div class="chart-readout-row" class:dim={focus !== null && focus !== index}>
							<span class="chart-swatch" style:background={value.color}></span>
							<span class="chart-readout-name">{value.label}</span>
							<span class="chart-readout-value">{value.value}</span>
						</div>
					{/each}
				</div>
			{/if}
		</div>
	</div>
	{#if legend && series.length > 1}
		<div class="legend" role="group" aria-label={messages.chart_series()}>
			{#each series as entry, index (index)}
				<button
					type="button"
					class="chart-legend-item"
					class:dim={focus !== null && focus !== index}
					aria-pressed={lockedSeries === index}
					aria-label={messages.chart_spotlight(entry.label)}
					onpointerenter={() => (hoveredSeries = index)}
					onpointerleave={() => (hoveredSeries = null)}
					onfocus={() => (hoveredSeries = index)}
					onblur={() => (hoveredSeries = null)}
					onclick={() => (lockedSeries = lockedSeries === index ? null : index)}
					onkeydown={(event) => {
						if (event.key === 'Escape') lockedSeries = null;
					}}
					><span class="chart-swatch" style:background={entry.color}></span>{entry.label}</button
				>
			{/each}
		</div>
	{/if}
	<p id="{uid}-keys" class="chart-sr-only">{messages.chart_keyboard_help()}</p>
	<div aria-live="polite" aria-atomic="true" class="chart-sr-only">
		{scrubbing && view.activeRow
			? `${view.activeRow.label}: ${view.activeRow.values.map((value) => `${value.label} ${value.value}`).join(', ')}`
			: ''}
	</div>
	<div class="chart-sr-only">
		<table>
			<caption>{ariaLabel}</caption>
			<thead>
				<tr>
					<th scope="col">{messages.chart_category()}</th>
					{#each series as entry, index (index)}<th scope="col">{entry.label}</th>{/each}
				</tr>
			</thead>
			<tbody>
				{#each tableRows as row, index (index)}
					<tr>
						<th scope="row">{row.label}</th>
						{#each row.values as value, column (column)}<td>{value.value}</td>{/each}
					</tr>
				{/each}
			</tbody>
		</table>
	</div>
</div>

<style>
	.cartesian {
		position: relative;
		width: 100%;
	}
	.cartesian-root {
		position: relative;
		width: 100%;
		touch-action: pan-y;
		border-radius: 0.125rem;
		outline: none;
	}
	.cartesian-root:focus-visible {
		box-shadow: 0 0 0 2px color-mix(in oklch, var(--ring) 60%, transparent);
	}
	.cartesian-svg {
		display: block;
		overflow: visible;
		user-select: none;
	}
	.x-mark {
		position: absolute;
		translate: -50% 0;
	}
	.grid {
		stroke: var(--border);
		stroke-dasharray: 3 4;
	}
	.tick {
		direction: ltr;
		fill: var(--muted-foreground);
		font-family: var(--theme-font-sans);
		font-size: 0.8125rem;
		font-variant-numeric: tabular-nums;
	}
	.column {
		fill: color-mix(in oklch, var(--foreground) 6%, transparent);
	}
	.crosshair {
		stroke: color-mix(in oklch, var(--foreground) 35%, transparent);
	}
	.legend {
		margin-top: 0.75rem;
		display: flex;
		flex-wrap: wrap;
		gap: 0.25rem;
	}
</style>
