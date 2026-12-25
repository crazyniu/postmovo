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
	import * as ToggleGroup from '@openpost/ui/components/toggle-group';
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

	function choose(next: string) {
		// Pressing the chosen one again changes nothing.
		const option = options.find((candidate) => String(candidate.value) === next);
		if (option) onchange?.(option.value);
	}
</script>

{#snippet content(option: SegmentedOption<T>)}
	{#if option.icon}<ThemeIcon role={option.icon} />{/if}
	<span class={option.icon ? hidden : ''}>{option.label}</span>
	{#if option.note}<span class="text-xs text-muted-foreground">{option.note}</span>{/if}
{/snippet}

<div class={['inline-flex flex-none items-center gap-2.5', width]} data-testid={testid}>
	{#if named}<span class="text-muted-foreground" aria-hidden="true">{label}</span>{/if}
	<ToggleGroup.Root
		type="single"
		variant="outline"
		aria-label={label}
		class={width}
		bind:value={() => String(value), choose}
	>
		{#each options as option (option.value)}
			{@const chosen = value === option.value}
			<ToggleGroup.Item
				value={String(option.value)}
				class={[
					fill && 'max-sm:flex-1',
					named &&
						'data-[state=on]:bg-foreground data-[state=on]:text-background data-[state=on]:hover:bg-foreground/90 data-[state=on]:hover:text-background'
				]}
				title={option.icon && optionLabels !== 'always' ? option.label : undefined}
				data-value={option.value}
				data-testid={optionTestid && `${optionTestid}-${option.value}`}
			>
				{#snippet child({ props })}
					{#if option.href}
						<a
							{...props}
							role={undefined}
							aria-checked={undefined}
							type={undefined}
							href={option.href}
							aria-current={chosen ? 'page' : undefined}>{@render content(option)}</a
						>
					{:else}
						<button {...props}>{@render content(option)}</button>
					{/if}
				{/snippet}
			</ToggleGroup.Item>
		{/each}
	</ToggleGroup.Root>
</div>
