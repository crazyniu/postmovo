<script lang="ts">
	// How much of a limit is used.
	import { meterPercent, meterTone } from './meter.ts';

	let { label, used, limit }: { label: string; used: number; limit: number } = $props();
</script>

<div
	data-slot="meter"
	data-tone={meterTone(used, limit)}
	role="progressbar"
	aria-label={label}
	aria-valuemin={0}
	aria-valuemax={limit}
	aria-valuenow={Math.min(used, limit)}
>
	<span style:width="{meterPercent(used, limit)}%"></span>
</div>
