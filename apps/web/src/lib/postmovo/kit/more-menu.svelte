<script lang="ts">
	// The "…" of a table row. The action that takes something away comes last,
	// after a line.
	import { Button } from '@openpost/ui/components/button';
	import * as DropdownMenu from '@openpost/ui/components/dropdown-menu';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { m } from '#lib/paraglide/messages.js';
	import type { MoreAction } from './actions.ts';

	let {
		actions,
		label = m.common_more_actions()
	}: { actions: readonly MoreAction[]; label?: string } = $props();

	const plain = $derived(actions.filter((action) => !action.destructive));
	const destructive = $derived(actions.filter((action) => action.destructive));
</script>

{#snippet row(action: MoreAction)}
	<DropdownMenu.Item
		variant={action.destructive ? 'destructive' : 'default'}
		disabled={Boolean(action.reason)}
		reason={action.reason}
		onSelect={action.run}
	>
		<ThemeIcon role={action.icon} class="size-4" />{action.label}
	</DropdownMenu.Item>
{/snippet}

{#if actions.length}
	<DropdownMenu.Root>
		<DropdownMenu.Trigger>
			{#snippet child({ props })}
				<Button
					{...props}
					size="icon-sm"
					variant="ghost"
					aria-label={label}
					onclick={(event: MouseEvent) => event.stopPropagation()}
				>
					<ThemeIcon role="more-horizontal" class="size-4" />
				</Button>
			{/snippet}
		</DropdownMenu.Trigger>
		<DropdownMenu.Content align="end" class="min-w-48">
			{#each plain as action (action.id)}{@render row(action)}{/each}
			{#if plain.length && destructive.length}<DropdownMenu.Separator />{/if}
			{#each destructive as action (action.id)}{@render row(action)}{/each}
		</DropdownMenu.Content>
	</DropdownMenu.Root>
{/if}
