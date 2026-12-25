<script lang="ts">
	// How much of a limit is used, or how one thing compares with the best.
	import { Progress } from '@openpost/ui/components/progress';
	import { meterTone } from './meter.ts';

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

	const tones = {
		ok: '',
		near: '*:data-[slot=progress-indicator]:bg-warning-foreground',
		full: '*:data-[slot=progress-indicator]:bg-destructive'
	};
</script>

<Progress
	class={tones[plain ? 'ok' : meterTone(used, limit)]}
	aria-label={label}
	value={Math.max(0, Math.min(used, limit))}
	max={Math.max(limit, 1)}
/>
