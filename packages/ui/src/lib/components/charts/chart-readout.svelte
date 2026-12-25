<script lang="ts">
	import * as Chart from '../chart/index.js';
	import type { ChartRow } from './plot.js';

	/** The numbers under the pointer. */
	let {
		rows,
		formatValue
	}: { rows: readonly ChartRow[]; formatValue: (value: number) => string } = $props();
</script>

<Chart.Tooltip
	dir="auto"
	labelFormatter={(at) => rows.find((row) => row.x === at)?.label ?? ''}
>
	{#snippet formatter({ item, name, value })}
		<span class="size-2.5 shrink-0 rounded-[2px]" style:background={item.color}></span>
		<span class="text-muted-foreground">{name}</span>
		<span class="ms-auto font-medium text-foreground tabular-nums">{formatValue(Number(value))}</span>
	{/snippet}
</Chart.Tooltip>
