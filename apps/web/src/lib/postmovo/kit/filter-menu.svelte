<script lang="ts">
	// The filter button of a page's toolbar. Each group of choices is a submenu;
	// the button counts the groups that are on.
	// Each submenu is portalled: inside the parent menu it is positioned against
	// that menu's box and cut off by its scroll area.
	import { Button } from '@openpost/ui/components/button';
	import * as DropdownMenu from '@openpost/ui/components/dropdown-menu';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { m } from '#lib/paraglide/messages.js';
	import OptionMark from './option-mark.svelte';
	import type { FilterGroup, PickOption } from './options.ts';

	let {
		groups,
		more,
		align = 'end',
		testId = 'page-filter'
	}: {
		groups: readonly FilterGroup[];
		/** Filters that need fields of their own, opened from the end of the menu. */
		more?: { label: string; on: boolean; run: () => void; clear: () => void };
		align?: 'start' | 'end';
		testId?: string;
	} = $props();

	const shown = $derived(groups.filter((group) => group.options.length > 0));
	const active = $derived(
		shown.filter((group) => group.chosen.length > 0).length + (more?.on ? 1 : 0)
	);

	function toggle(group: FilterGroup, value: string, on: boolean) {
		group.onchange(
			on ? [...group.chosen, value] : group.chosen.filter((existing) => existing !== value)
		);
	}
	function clear() {
		for (const group of shown) if (group.chosen.length) group.onchange([]);
		if (more?.on) more.clear();
	}
</script>

{#snippet name(option: PickOption)}
	<OptionMark {option} />
	<span class="min-w-0 flex-1 truncate">{option.label}</span>
	{#if option.count !== undefined}
		<span class="text-muted-foreground tabular-nums">{option.count}</span>
	{/if}
{/snippet}

{#if shown.length}
	<DropdownMenu.Root>
		<DropdownMenu.Trigger>
			{#snippet child({ props })}
				<Button
					{...props}
					variant={active ? 'secondary' : 'outline'}
					size={active ? 'default' : 'icon'}
					aria-label={active ? `${m.common_filters()}, ${active}` : m.common_filters()}
					title={m.common_filters()}
					data-testid={testId}
				>
					<ThemeIcon role="controls" class="size-4" />
					{#if active}<span class="tabular-nums">{active}</span>{/if}
				</Button>
			{/snippet}
		</DropdownMenu.Trigger>
		<DropdownMenu.Content {align} class="min-w-48">
			{#each shown as group (group.id)}
				<DropdownMenu.Sub>
					<DropdownMenu.SubTrigger data-testid={`${testId}-${group.id}`}>
						<span class="flex-1">{group.label}</span>
						{#if group.chosen.length}
							<span class="text-muted-foreground tabular-nums">{group.chosen.length}</span>
						{/if}
					</DropdownMenu.SubTrigger>
					<DropdownMenu.Portal>
						<DropdownMenu.SubContent
							align="start"
							alignOffset={-4}
							class="max-h-96 min-w-52 overflow-y-auto"
						>
							{#if group.single}
								<DropdownMenu.RadioGroup
									value={group.chosen[0] ?? ''}
									onValueChange={(value) => group.onchange(value ? [value] : [])}
								>
									<DropdownMenu.RadioItem value="">{m.common_all()}</DropdownMenu.RadioItem>
									{#each group.options as option (option.value)}
										<DropdownMenu.RadioItem value={option.value}>
											{@render name(option)}
										</DropdownMenu.RadioItem>
									{/each}
								</DropdownMenu.RadioGroup>
							{:else}
								{#each group.options as option (option.value)}
									<DropdownMenu.CheckboxItem
										closeOnSelect={false}
										checked={group.chosen.includes(option.value)}
										onCheckedChange={(on) => toggle(group, option.value, on)}
									>
										{@render name(option)}
									</DropdownMenu.CheckboxItem>
								{/each}
							{/if}
						</DropdownMenu.SubContent>
					</DropdownMenu.Portal>
				</DropdownMenu.Sub>
			{/each}
			{#if more}
				<DropdownMenu.Item onSelect={more.run} data-testid={`${testId}-more`}>
					<span class="flex-1">{more.label}</span>
					{#if more.on}<ThemeIcon role="check" class="size-4 text-muted-foreground" />{/if}
				</DropdownMenu.Item>
			{/if}
			{#if active}
				<DropdownMenu.Separator />
				<DropdownMenu.Item onSelect={clear}>{m.common_clear_filters()}</DropdownMenu.Item>
			{/if}
		</DropdownMenu.Content>
	</DropdownMenu.Root>
{/if}
