<script lang="ts">
	import type { Snippet } from 'svelte';
	import { Command as CommandPrimitive } from 'bits-ui';
	import { cn } from '../../utils.js';
	import { ThemeIcon } from '../../themes/icons/index.js';

	let {
		ref = $bindable(null),
		class: className,
		value = $bindable(''),
		trailing,
		...restProps
	}: CommandPrimitive.InputProps & {
		/** Stands at the end of the row, such as the shortcut that opens the window. */
		trailing?: Snippet;
	} = $props();
</script>

<div
	data-slot="command-input-wrapper"
	class="flex h-10 shrink-0 items-center gap-2 border-b px-3 [@media(pointer:coarse)]:h-11"
>
	<ThemeIcon role="search" class="size-4 shrink-0 text-muted-foreground" />
	<CommandPrimitive.Input
		bind:value
		bind:ref
		data-slot="command-input"
		class={cn(
			'h-full min-w-0 flex-1 border-0 bg-transparent p-0 text-sm outline-hidden focus:ring-0 placeholder:text-muted-foreground disabled:cursor-not-allowed disabled:opacity-50',
			className
		)}
		{...restProps}
	/>
	{@render trailing?.()}
</div>
