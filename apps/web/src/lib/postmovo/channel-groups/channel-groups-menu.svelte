<script lang="ts">
	// PostMovo fork: the composer's channel groups menu, beside the channel
	// row. Picking a group selects exactly its channels and applies the
	// formats and settings saved with it, as upstream's Social Set picker does.
	import { goto } from '$app/navigation';
	import { createQuery } from '@tanstack/svelte-query';
	import { Button } from '@openpost/ui/components/button';
	import * as DropdownMenu from '@openpost/ui/components/dropdown-menu';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { resolveAppPath } from '#lib/app-path.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { channelGroupsQueryOptions } from './api.ts';
	import { matchingGroup, type ChannelGroup } from './groups.ts';

	interface Props {
		workspaceId: string;
		selectedAccountIds: readonly string[];
		selectedSetId: string;
		disabled?: boolean;
		autoApplyDefault?: boolean;
		onApply: (group: ChannelGroup | null, options?: { automatic?: boolean }) => void;
		onSelectAll?: () => void;
	}

	let {
		workspaceId,
		selectedAccountIds,
		selectedSetId = $bindable(''),
		disabled = false,
		autoApplyDefault = false,
		onApply,
		onSelectAll
	}: Props = $props();

	const groups = createQuery(() => channelGroupsQueryOptions(workspaceId));
	const list = $derived(groups.data ?? []);
	const current = $derived(matchingGroup(list, selectedAccountIds));
	let chosen = false;

	// A new post starts from the workspace's default group, once, unless a
	// channel was already picked while the groups loaded.
	$effect(() => {
		if (!autoApplyDefault || chosen || selectedSetId || !groups.isSuccess) return;
		chosen = true;
		const fallback = list.find((group) => group.is_default);
		if (fallback && !selectedAccountIds.length) {
			selectedSetId = fallback.id;
			onApply(fallback, { automatic: true });
		}
	});

	function pick(group: ChannelGroup) {
		chosen = true;
		selectedSetId = group.id;
		onApply(group);
	}
</script>

<DropdownMenu.Root>
	<DropdownMenu.Trigger {disabled}>
		{#snippet child({ props })}
			<Button
				{...props}
				variant="ghost"
				size="sm"
				class="max-w-48 shrink-0 [@media(pointer:coarse)]:min-h-11"
				data-testid="composer-channel-groups"
			>
				<ThemeIcon role="layout" class="size-4" />
				<span class="truncate">{current?.name ?? m.postmovo_groups_title()}</span>
				<ThemeIcon role="chevron-down" class="size-4" />
			</Button>
		{/snippet}
	</DropdownMenu.Trigger>
	<DropdownMenu.Content align="start" class="max-w-72">
		{#each list as group (group.id)}
			<DropdownMenu.Item onSelect={() => pick(group)}>
				<span class="min-w-0 flex-1 truncate">{group.name}</span>
				{#if current?.id === group.id}<ThemeIcon role="check" class="size-4" />{/if}
			</DropdownMenu.Item>
		{/each}
		{#if onSelectAll}
			{#if list.length}<DropdownMenu.Separator />{/if}
			<DropdownMenu.Item
				onSelect={() => {
					chosen = true;
					selectedSetId = '';
					onSelectAll();
				}}>{m.postmovo_publish_all_channels()}</DropdownMenu.Item
			>
		{/if}
		<DropdownMenu.Separator />
		<DropdownMenu.Item onSelect={() => void goto(resolveAppPath('/settings?tab=channel-groups'))}
			>{m.postmovo_groups_manage()}</DropdownMenu.Item
		>
	</DropdownMenu.Content>
</DropdownMenu.Root>
