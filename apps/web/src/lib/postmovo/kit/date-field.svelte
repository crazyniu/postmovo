<script lang="ts">
	// A date field for forms that keep their dates as text: "2027-01-31", or
	// "2027-01-31T09:00" with a time. Empty means no date.
	import { getLocalTimeZone } from '@internationalized/date';
	import { parseScheduleDateParam } from '#lib/components/compose/schedule-timezone.ts';
	import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
	import DateTimeField from './date-time-field.svelte';

	let {
		value = $bindable(''),
		min,
		max,
		timeZone = getLocalTimeZone(),
		onchange,
		...rest
	}: {
		value?: string;
		/** The first and the last day that can be picked; any day when left out. */
		min?: string;
		max?: string;
		/** The zone that says which day today is. */
		timeZone?: string;
		onchange?: (value: string) => void;
		id?: string;
		withTime?: boolean;
		clearable?: boolean;
		placeholder?: string;
		ariaLabel?: string;
		invalid?: boolean;
		disabled?: boolean;
	} = $props();

	const parts = $derived(value.split('T'));
</script>

<DateTimeField
	withTime={false}
	{...rest}
	date={parseScheduleDateParam(parts[0])}
	time={parts[1] || null}
	min={parseScheduleDateParam(min ?? null) ?? null}
	max={parseScheduleDateParam(max ?? null)}
	{timeZone}
	weekStartsOn={workspaceCtx.weekStartsOn}
	onchange={(date, time) => {
		value = date ? `${date.toString()}${time ? `T${time}` : ''}` : '';
		onchange?.(value);
	}}
/>
