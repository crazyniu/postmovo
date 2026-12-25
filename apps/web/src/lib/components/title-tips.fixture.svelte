<script lang="ts">
	import * as DropdownMenu from '@openpost/ui/components/dropdown-menu';
	import * as Tooltip from '@openpost/ui/components/tooltip';

	let { hint }: { hint?: string } = $props();
</script>

<Tooltip.Provider>
	<Tooltip.TitleTips />
	<div class="flex gap-4 p-20">
		<button type="button" title={hint}>Copy</button>
		<button type="button" title="Refresh"><svg class="size-4" aria-hidden="true"></svg></button>
		<span title="Readable">Readable</span>
		<p>Plain</p>
		<DropdownMenu.Root>
			<DropdownMenu.Trigger>More</DropdownMenu.Trigger>
			<DropdownMenu.Content>
				<DropdownMenu.Item>Rename</DropdownMenu.Item>
				<DropdownMenu.Item disabled reason="Only an administrator can delete it"
					>Delete</DropdownMenu.Item
				>
			</DropdownMenu.Content>
		</DropdownMenu.Root>
	</div>
</Tooltip.Provider>
