<script module lang="ts">
	import type { ThemeIconRole } from '@openpost/ui/themes/index';

	export interface SegmentedOption<V extends string | number> {
		value: V;
		label: string;
		icon?: ThemeIconRole;
		/** A short extra after the label, such as what a yearly plan saves. */
		note?: string;
		/** Set when the choice is a page address; the option is then a link. */
		href?: string;
	}
</script>

<script lang="ts" generics="T extends string | number">
	// The one control for a few choices side by side, such as views and periods.
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';

	let {
		value,
		options,
		label,
		named = false,
		onchange,
		optionLabels = 'always',
		fill = false,
		testid,
		optionTestid
	}: {
		value: T;
		options: readonly SegmentedOption<T>[];
		/** What the choice is about; read out, and written before it when `named`. */
		label: string;
		named?: boolean;
		onchange?: (value: T) => void;
		/** "wide" hides the texts beside the icons on phones, "never" everywhere. */
		optionLabels?: 'always' | 'wide' | 'never';
		/** Take the whole width on phones. */
		fill?: boolean;
		testid?: string;
		/** Each option gets `<optionTestid>-<value>`. */
		optionTestid?: string;
	} = $props();

	const hidden = $derived(
		optionLabels === 'never' ? 'sr-only' : optionLabels === 'wide' ? 'max-sm:sr-only' : ''
	);
	const width = $derived(fill ? 'max-sm:w-full' : undefined);
</script>

{#snippet content(option: SegmentedOption<T>)}
	{#if option.icon}<ThemeIcon role={option.icon} class="size-4" />{/if}
	<span class={option.icon ? hidden : ''}>{option.label}</span>
	{#if option.note}<span class="text-xs">{option.note}</span>{/if}
{/snippet}

<div
	data-slot="segmented"
	data-marks={optionLabels === 'never' || undefined}
	class={width}
	data-testid={testid}
>
	{#if named}<span aria-hidden="true">{label}</span>{/if}
	<div role="group" aria-label={label} data-slot="segmented-options" class={width}>
		{#each options as option (option.value)}
			{@const chosen = value === option.value}
			{@const title = option.icon && optionLabels !== 'always' ? option.label : undefined}
			{#if option.href}
				<a
					href={option.href}
					data-slot="segmented-option"
					aria-current={chosen ? 'page' : undefined}
					{title}
					data-value={option.value}
					data-testid={optionTestid ? `${optionTestid}-${option.value}` : undefined}
					onclick={() => onchange?.(option.value)}>{@render content(option)}</a
				>
			{:else}
				<button
					type="button"
					data-slot="segmented-option"
					aria-pressed={chosen}
					{title}
					data-value={option.value}
					data-testid={optionTestid ? `${optionTestid}-${option.value}` : undefined}
					onclick={() => onchange?.(option.value)}>{@render content(option)}</button
				>
			{/if}
		{/each}
	</div>
</div>
