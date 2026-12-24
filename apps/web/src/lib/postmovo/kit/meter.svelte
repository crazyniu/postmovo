<script lang="ts">
	// How much of a limit is used, or how one thing compares with the best.
	import { meterPercent, meterTone } from './meter.ts';

	let {
		label,
		used,
		limit,
		plain = false
	}: {
		label: string;
		used: number;
		limit: number;
		/** A comparison: reaching the end is no warning. */
		plain?: boolean;
	} = $props();
</script>

<div
	data-slot="meter"
	data-tone={plain ? 'ok' : meterTone(used, limit)}
	role="progressbar"
	aria-label={label}
	aria-valuemin={0}
	aria-valuemax={limit}
	aria-valuenow={Math.min(used, limit)}
>
	<span style:width="{meterPercent(used, limit)}%"></span>
</div>
