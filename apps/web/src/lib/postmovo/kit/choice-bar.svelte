<script lang="ts" generics="Value extends string">
	// A few choices of which one counts, side by side with a radio mark on each.
	import * as RadioGroup from '@openpost/ui/components/radio-group';

	interface BarChoice {
		value: Value;
		label: string;
		disabled?: boolean;
	}

	let {
		value,
		options,
		label,
		disabled = false,
		onpick,
		testId
	}: {
		/** Empty while nothing is chosen. */
		value: Value | '';
		options: readonly BarChoice[];
		/** What the choice is about, for screen readers. */
		label: string;
		disabled?: boolean;
		onpick: (value: Value) => void;
		testId?: string;
	} = $props();

	function pick(next: string) {
		const option = options.find((candidate) => candidate.value === next);
		if (option && option.value !== value) onpick(option.value);
	}
</script>

<RadioGroup.Root
	{value}
	onValueChange={pick}
	{disabled}
	orientation="horizontal"
	aria-label={label}
	data-slot="choice-bar"
	class="gap-0"
	data-testid={testId}
>
	{#each options as option (option.value)}
		<label
			data-slot="choice-bar-option"
			data-chosen={option.value === value || undefined}
			data-disabled={disabled || option.disabled || undefined}
			data-value={option.value}
		>
			<RadioGroup.Item value={option.value} disabled={option.disabled} />
			<span class="min-w-0 truncate">{option.label}</span>
		</label>
	{/each}
</RadioGroup.Root>
