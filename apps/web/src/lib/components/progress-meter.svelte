<script lang="ts">
	import { Progress } from '@openpost/ui/components/progress';

	let {
		fraction,
		label,
		class: className
	}: {
		/** Null while nobody knows how far it is. */
		fraction: number | null;
		label: string;
		class?: string;
	} = $props();

	const value = $derived(
		fraction !== null && Number.isFinite(fraction)
			? Math.round(Math.max(0, Math.min(1, fraction)) * 100)
			: null
	);
</script>

<Progress data-slot="progress-meter" class={className} aria-label={label} {value} />
