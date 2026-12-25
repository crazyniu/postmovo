<script lang="ts">
	// Whether a Reel is tried out on people who do not follow the account, and
	// how it reaches the followers after that.
	import { Label } from '@openpost/ui/components/label';
	import AppSelect from '#lib/components/app-select.svelte';
	import { m } from '#lib/paraglide/messages.js';

	let {
		id,
		on,
		graduation,
		onChange
	}: {
		id: string;
		on: boolean;
		graduation: string;
		onChange: (on: boolean, graduation: string) => void;
	} = $props();
</script>

<Label for={id}>{m.postmovo_trial_reel()}</Label>
<AppSelect
	{id}
	ariaLabel={m.postmovo_trial_reel()}
	class="mt-1 w-full"
	value={on ? graduation : 'off'}
	placeholder={m.preview_choose_one()}
	options={[
		{ value: 'off', label: m.postmovo_trial_off() },
		{ value: 'MANUAL', label: m.postmovo_trial_manual() },
		{ value: 'SS_PERFORMANCE', label: m.postmovo_trial_performance() }
	]}
	onValueChange={(value) => onChange(value !== 'off', value === 'off' ? '' : value)}
/>
{#if on}<p class="mt-1 text-xs text-muted-foreground">{m.postmovo_trial_hint()}</p>{/if}
