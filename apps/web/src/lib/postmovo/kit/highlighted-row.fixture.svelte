<script lang="ts">
	import * as Command from '@openpost/ui/components/command';
	import * as DropdownMenu from '@openpost/ui/components/dropdown-menu';
	import * as Select from '@openpost/ui/components/select';
	import PlatformTile from '#lib/postmovo/platform-tile.svelte';

	let value = $state('all');
</script>

{#snippet row()}
	<PlatformTile platform="tiktok" glyph={10} class="size-4 rounded-sm" />
	Little shop
	<span class="text-muted-foreground">TikTok</span>
{/snippet}

<div class="flex items-start gap-60 p-6">
	<Select.Root bind:value>
		<Select.Trigger>All accounts</Select.Trigger>
		<Select.Content>
			<Select.Item value="all">All accounts</Select.Item>
			<Select.Item value="shop">{@render row()}</Select.Item>
		</Select.Content>
	</Select.Root>
	<DropdownMenu.Root>
		<DropdownMenu.Trigger>Menu</DropdownMenu.Trigger>
		<DropdownMenu.Content class="min-w-60">
			<DropdownMenu.Item>{@render row()}</DropdownMenu.Item>
			<DropdownMenu.CheckboxItem checked>{@render row()}</DropdownMenu.CheckboxItem>
			<DropdownMenu.Sub>
				<DropdownMenu.SubTrigger>{@render row()}</DropdownMenu.SubTrigger>
				<DropdownMenu.SubContent
					><DropdownMenu.Item>Open</DropdownMenu.Item></DropdownMenu.SubContent
				>
			</DropdownMenu.Sub>
		</DropdownMenu.Content>
	</DropdownMenu.Root>
	<Command.Root class="w-60">
		<Command.List>
			<Command.Item value="shop">{@render row()}</Command.Item>
		</Command.List>
	</Command.Root>
</div>
