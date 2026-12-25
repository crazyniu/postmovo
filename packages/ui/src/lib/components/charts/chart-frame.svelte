<script lang="ts">
	import type { ChartState } from 'layerchart';
	import type { Snippet } from 'svelte';
	import { getUiMessages } from '../../messages.js';
	import * as Chart from '../chart/index.js';
	import type { ChartRow, SeriesName } from './plot.js';

	/** Around every chart: its size and colours, the arrow keys and the table screen readers get. */
	let {
		rows,
		series,
		context,
		height,
		formatValue,
		ariaLabel,
		children
	}: {
		rows: readonly ChartRow[];
		series: readonly SeriesName[];
		context: ChartState<ChartRow> | undefined;
		height: number;
		formatValue: (value: number) => string;
		ariaLabel: string;
		children: Snippet;
	} = $props();

	const messages = getUiMessages();
	const uid = $props.id();
	const config = $derived(
		Object.fromEntries(series.map(({ label, color }, index) => [`s${index}`, { label, color }]))
	);
	const written = (value: number | undefined) => (value === undefined ? '–' : formatValue(value));
	const read = $derived<ChartRow | null>(context?.tooltip.data ?? null);

	const readAt = (index: number) =>
		context?.tooltip.show({ data: rows[Math.min(rows.length - 1, Math.max(0, index))] });
	function onkeydown(event: KeyboardEvent) {
		if (event.key === 'Escape') return context?.tooltip.hide();
		const current = read ? rows.indexOf(read) : rows.length;
		const page = Math.max(1, Math.round(rows.length / 10));
		const target = {
			ArrowLeft: current - 1,
			ArrowRight: current + 1,
			End: rows.length - 1,
			Home: 0,
			PageDown: current + page,
			PageUp: current - page
		}[event.key];
		if (target === undefined) return;
		event.preventDefault();
		event.stopPropagation();
		readAt(target);
	}
</script>

<div class="relative w-full">
	<!-- svelte-ignore a11y_no_noninteractive_tabindex, a11y_no_noninteractive_element_interactions (a chart is a focusable group read with the arrow keys) -->
	<div
		role="group"
		aria-label={ariaLabel}
		aria-roledescription="chart"
		aria-describedby="{uid}-keys"
		tabindex={rows.length ? 0 : undefined}
		class="rounded-md outline-none focus-visible:ring-3 focus-visible:ring-ring/50"
		{onkeydown}
		onblur={() => context?.tooltip.hide()}
	>
		<Chart.Container {config} dir="ltr" class="aspect-auto w-full" style="height: {height}px">
			{@render children()}
		</Chart.Container>
	</div>
	<p id="{uid}-keys" class="sr-only">{messages.chart_keyboard_help()}</p>
	<div aria-live="polite" aria-atomic="true" class="sr-only">
		{read
			? `${read.label}: ${series.map(({ label }, index) => `${label} ${written(read.values[index])}`).join(', ')}`
			: ''}
	</div>
	<div class="sr-only">
		<table>
			<caption>{ariaLabel}</caption>
			<thead>
				<tr>
					<th scope="col">{messages.chart_category()}</th>
					{#each series as { label }, index (index)}<th scope="col">{label}</th>{/each}
				</tr>
			</thead>
			<tbody>
				{#each rows as row, index (index)}
					<tr>
						<th scope="row">{row.label}</th>
						{#each row.values as value, column (column)}<td>{written(value)}</td>{/each}
					</tr>
				{/each}
			</tbody>
		</table>
	</div>
</div>
