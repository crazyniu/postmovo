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
	// PostMovo fork: the one control for a few choices side by side, such as
	// views and periods. The chosen one is filled. It is as high as a button,
	// so toolbars keep one line.
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';

	let {
		value,
		options,
		label,
		onchange,
		showLabel = false,
		optionLabels = 'always',
		fill = false,
		testid,
		optionTestid
	}: {
		value: T;
		options: readonly SegmentedOption<T>[];
		/** What the choice is about; read out, and shown before it with `showLabel`. */
		label: string;
		onchange?: (value: T) => void;
		showLabel?: boolean;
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
	function look(chosen: boolean, icon: boolean) {
		return [
			// The invisible edge keeps the touch target at 44px inside the frame.
			'relative inline-flex h-full min-h-0! grow items-center justify-center gap-1.5 rounded-md text-sm font-medium whitespace-nowrap transition-colors after:absolute after:-inset-y-1 after:inset-x-0 focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none',
			icon && optionLabels === 'never'
				? 'w-8 [@media(pointer:coarse)]:w-11'
				: 'px-2.5 [@media(pointer:coarse)]:px-3',
			chosen
				? 'bg-navigation-active text-navigation-active-foreground'
				: 'text-muted-foreground hover:text-foreground'
		];
	}
</script>

{#snippet content(option: SegmentedOption<T>)}
	{#if option.icon}<ThemeIcon role={option.icon} class="size-4" />{/if}
	<span class={option.icon ? hidden : ''}>{option.label}</span>
	{#if option.note}<span class="text-xs text-success-foreground">{option.note}</span>{/if}
{/snippet}

<div class={['flex items-center gap-2', fill && 'max-sm:w-full']} data-testid={testid}>
	{#if showLabel}
		<span class="text-sm text-muted-foreground max-md:sr-only" aria-hidden="true">{label}</span>
	{/if}
	<div
		role="group"
		aria-label={label}
		class={[
			'inline-flex h-9 gap-0.5 rounded-lg border bg-background p-0.5 [@media(pointer:coarse)]:h-11',
			fill && 'max-sm:w-full'
		]}
	>
		{#each options as option (option.value)}
			{@const chosen = value === option.value}
			{@const title = option.icon && optionLabels !== 'always' ? option.label : undefined}
			{#if option.href}
				<a
					href={option.href}
					aria-current={chosen ? 'page' : undefined}
					class={look(chosen, Boolean(option.icon))}
					{title}
					data-value={option.value}
					data-testid={optionTestid ? `${optionTestid}-${option.value}` : undefined}
					onclick={() => onchange?.(option.value)}>{@render content(option)}</a
				>
			{:else}
				<button
					type="button"
					aria-pressed={chosen}
					class={look(chosen, Boolean(option.icon))}
					{title}
					data-value={option.value}
					data-testid={optionTestid ? `${optionTestid}-${option.value}` : undefined}
					onclick={() => onchange?.(option.value)}>{@render content(option)}</button
				>
			{/if}
		{/each}
	</div>
</div>
