<script lang="ts" generics="Value extends string">
	// One choice for a whole list, on its button: "All groups ⌄". The choices can
	// show how many rows each holds, and the menu can end with an action.
	import { Button } from '@openpost/ui/components/button';
	import * as DropdownMenu from '@openpost/ui/components/dropdown-menu';
	import type { ThemeIconRole } from '@openpost/ui/themes/index';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import type { Snippet } from 'svelte';
	import OptionMark from './option-mark.svelte';
	import type { PickOption } from './options.ts';

	let {
		value,
		options,
		onpick,
		icon,
		heading = '',
		label = '',
		prefix = '',
		footer,
		align = 'end',
		testId
	}: {
		value: Value;
		options: readonly PickOption<Value>[];
		onpick: (value: Value) => void;
		icon?: ThemeIconRole;
		/** Above the choices. */
		heading?: string;
		/** What the button chooses, for screen readers; the button shows the choice. */
		label?: string;
		/** Stands quietly before the choice on the button, such as "Sort:". */
		prefix?: string;
		/** Menu items after the choices, such as "New group". */
		footer?: Snippet;
		align?: 'start' | 'end';
		testId?: string;
	} = $props();

	const current = $derived(options.find((option) => option.value === value) ?? options[0]);
	function pick(next: string) {
		const option = options.find((candidate) => candidate.value === next);
		if (option) onpick(option.value);
	}
</script>

<DropdownMenu.Root>
	<DropdownMenu.Trigger>
		{#snippet child({ props })}
			<Button
				{...props}
				variant="outline"
				class="max-w-80"
				aria-label={label ? `${label}: ${current?.label ?? ''}` : undefined}
				data-testid={testId}
			>
				{#if icon}<ThemeIcon role={icon} class="size-4" />{/if}
				{#if prefix}<span class="text-muted-foreground">{prefix}</span>{/if}
				<span class="truncate">{current?.label ?? ''}</span>
				<ThemeIcon role="chevron-down" class="size-4" />
			</Button>
		{/snippet}
	</DropdownMenu.Trigger>
	<DropdownMenu.Content {align} class="max-h-96 min-w-52">
		<DropdownMenu.RadioGroup {value} onValueChange={pick}>
			{#if heading}<DropdownMenu.GroupHeading>{heading}</DropdownMenu.GroupHeading>{/if}
			{#each options as option (option.value)}
				<DropdownMenu.RadioItem value={option.value} disabled={option.disabled}>
					<OptionMark {option} />
					<span class="min-w-0 flex-1 truncate">{option.label}</span>
					{#if option.count !== undefined}
						<span class="ps-4 text-muted-foreground tabular-nums">{option.count}</span>
					{/if}
				</DropdownMenu.RadioItem>
			{/each}
		</DropdownMenu.RadioGroup>
		{#if footer}
			<DropdownMenu.Separator />
			{@render footer()}
		{/if}
	</DropdownMenu.Content>
</DropdownMenu.Root>
