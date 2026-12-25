<script lang="ts">
	import { ContextMenu as ContextMenuPrimitive } from 'bits-ui';
	import { cn } from '../../utils.js';
	import MenuItemRow, { type MenuItemRowProps } from '../menu-item-row.svelte';

	let { ref = $bindable(null), class: className, ...restProps }: MenuItemRowProps = $props();
</script>

<MenuItemRow
	item={ContextMenuPrimitive.Item}
	bind:ref
	data-slot="context-menu-item"
	data-cuelume-toggle="select"
	class={cn("focus:bg-accent focus:text-accent-foreground data-[variant=destructive]:text-destructive data-[variant=destructive]:focus:bg-destructive/10 dark:data-[variant=destructive]:focus:bg-destructive/20 data-[variant=destructive]:focus:text-destructive data-[variant=destructive]:*:[svg]:text-destructive focus:*:[svg]:text-accent-foreground gap-1.5 rounded-md px-1.5 py-1 text-sm data-inset:ps-7 [&_svg:not([class*='size-'])]:size-4 group/context-menu-item relative flex cursor-default items-center outline-hidden select-none data-disabled:pointer-events-none data-disabled:opacity-50 [&_svg]:pointer-events-none [&_svg]:shrink-0", className)}
	{...restProps}
/>
