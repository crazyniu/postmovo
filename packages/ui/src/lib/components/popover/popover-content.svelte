<script lang="ts">
	import { Popover as PopoverPrimitive } from 'bits-ui';
	import { preserveOpeningFocus } from '../opening-focus';
	import { cn } from '../../utils.js';

	let {
		ref = $bindable(null),
		class: className,
		align = 'center',
		sideOffset = 4,
		collisionPadding = 8,
		onOpenAutoFocus,
		...restProps
	}: PopoverPrimitive.ContentProps = $props();
	function handleOpenAutoFocus(event: Event) {
		preserveOpeningFocus(event, () => ref, onOpenAutoFocus);
	}
</script>

<PopoverPrimitive.Portal>
	<PopoverPrimitive.Content
		bind:ref
		data-slot="popover-content"
		{align}
		{sideOffset}
		{collisionPadding}
		onOpenAutoFocus={handleOpenAutoFocus}
		class={cn(
			'bg-popover text-popover-foreground data-open:animate-in data-closed:animate-out data-closed:fade-out-0 data-open:fade-in-0 data-closed:zoom-out-95 data-open:zoom-in-95 data-[side=bottom]:slide-in-from-top-2 data-[side=left]:slide-in-from-right-2 data-[side=right]:slide-in-from-left-2 data-[side=top]:slide-in-from-bottom-2 ring-foreground/10 flex flex-col gap-2.5 rounded-lg p-2.5 text-sm shadow-md ring-1 duration-100 z-50 w-72 origin-(--bits-popover-content-transform-origin) outline-hidden',
			className
		)}
		{...restProps}
	/>
</PopoverPrimitive.Portal>
