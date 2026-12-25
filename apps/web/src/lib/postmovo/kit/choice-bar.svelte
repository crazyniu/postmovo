<script lang="ts" generics="Value extends string">
	// A few choices of which one counts, side by side with a radio mark on each.
	import * as Field from '@openpost/ui/components/field';
	import * as RadioGroup from '@openpost/ui/components/radio-group';

	interface BarChoice {
		value: Value;
		label: string;
		/** A few words beside the name, such as how much it holds. */
		detail?: string;
		disabled?: boolean;
		/** Why it cannot be chosen, shown on hover. */
		reason?: string;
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

	const uid = $props.id();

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
	class="flex flex-wrap gap-0 overflow-hidden rounded-lg border"
	data-testid={testId}
>
	{#each options as option (option.value)}
		{@const id = `${uid}-${option.value}`}
		<Field.Label
			for={id}
			class="-ms-px -mt-px min-w-max flex-1 cursor-pointer has-[>[data-slot=field]]:rounded-none has-[>[data-slot=field]]:border-0 has-[>[data-slot=field]]:border-s has-[>[data-slot=field]]:border-t has-[>[data-slot=field]]:has-[:focus-visible]:ring-inset *:data-[slot=field]:py-1.5"
			data-value={option.value}
			title={option.reason || undefined}
		>
			<Field.Root orientation="horizontal" data-disabled={disabled || option.disabled || undefined}>
				<RadioGroup.Item
					{id}
					value={option.value}
					disabled={option.disabled}
					class="data-[state=unchecked]:border-muted-foreground"
				/>
				<Field.Title class="min-w-0 truncate">
					{option.label}
					{#if option.detail}
						<span class="font-normal text-muted-foreground">{option.detail}</span>
					{/if}
					{#if option.reason}<span class="sr-only">{option.reason}</span>{/if}
				</Field.Title>
			</Field.Root>
		</Field.Label>
	{/each}
</RadioGroup.Root>
