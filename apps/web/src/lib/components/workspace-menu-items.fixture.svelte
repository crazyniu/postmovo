<script lang="ts">
	import * as DropdownMenu from '@openpost/ui/components/dropdown-menu';
	import WorkspaceMenuItems from './workspace-menu-items.svelte';
</script>

<DropdownMenu.Root open>
	<DropdownMenu.Trigger>Open</DropdownMenu.Trigger>
	<DropdownMenu.Content><WorkspaceMenuItems /></DropdownMenu.Content>
</DropdownMenu.Root>
