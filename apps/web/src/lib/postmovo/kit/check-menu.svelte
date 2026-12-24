<script lang="ts">
	// Several choices for a whole page, on their button: "All platforms ⌄". The
	// button names the one that is on, or counts them.
	import { Button } from '@openpost/ui/components/button';
	import * as DropdownMenu from '@openpost/ui/components/dropdown-menu';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import OptionMark from './option-mark.svelte';
	import type { Snippet } from 'svelte';
	import type { PickOption } from './options.ts';

	let {
		label,
		all,
		options,
		chosen,
		onchange,
		footer,
		testId
	}: {
		/** What it chooses, for screen readers and for "Platforms · 2". */
		label: string;
		/** On the button while nothing is chosen, such as "All platforms". */
		all: string;
		options: readonly PickOption[];
		chosen: readonly string[];
		onchange: (chosen: string[]) => void;
		/** Menu items after the choices, such as "Manage tags". */
		footer?: Snippet;
		testId?: string;
	} = $props();

	const on = $derived(options.filter((option) => chosen.includes(option.value)));
	const only = $derived(on.length === 1 ? on[0] : undefined);
	const text = $derived(only?.label ?? (on.length ? `${label} · ${on.length}` : all));

	function toggle(value: string, checked: boolean) {
		const kept = on.map((option) => option.value).filter((existing) => existing !== value);
		onchange(checked ? [...kept, value] : kept);
	}
</script>

<DropdownMenu.Root>
	<DropdownMenu.Trigger>
		{#snippet child({ props })}
			<Button
				{...props}
				variant="outline"
				class="max-w-56"
				aria-label="{label}: {text}"
				data-testid={testId}
			>
				{#if only}<OptionMark option={only} />{/if}
				<span class="truncate">{text}</span>
				<ThemeIcon role="chevron-down" class="size-4" />
			</Button>
		{/snippet}
	</DropdownMenu.Trigger>
	<DropdownMenu.Content align="start" class="max-h-96 min-w-52">
		<DropdownMenu.CheckboxItem checked={on.length === 0} onCheckedChange={() => onchange([])}
			>{all}</DropdownMenu.CheckboxItem
		>
		<DropdownMenu.Separator />
		{#each options as option (option.value)}
			<DropdownMenu.CheckboxItem
				closeOnSelect={false}
				checked={chosen.includes(option.value)}
				onCheckedChange={(checked) => toggle(option.value, checked)}
			>
				<OptionMark {option} />
				<span class="min-w-0 flex-1 truncate">{option.label}</span>
				{#if option.count !== undefined}
					<span class="ps-4 text-muted-foreground tabular-nums">{option.count}</span>
				{/if}
			</DropdownMenu.CheckboxItem>
		{/each}
		{#if footer}
			{#if options.length}<DropdownMenu.Separator />{/if}
			{@render footer()}
		{/if}
	</DropdownMenu.Content>
</DropdownMenu.Root>
