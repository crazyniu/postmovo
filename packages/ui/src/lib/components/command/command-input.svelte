<script lang="ts">
	import type { Snippet } from 'svelte';
	import { Command as CommandPrimitive } from 'bits-ui';
	import * as InputGroup from '../input-group/index.js';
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

<div data-slot="command-input-wrapper" class="p-1 pb-0">
	<InputGroup.Root
		class="h-8! rounded-lg! border-input/30 bg-input/30 shadow-none! *:data-[slot=input-group-addon]:ps-2!"
	>
		<CommandPrimitive.Input
			{value}
			data-slot="command-input"
			class={cn(
				'w-full text-sm outline-hidden disabled:cursor-not-allowed disabled:opacity-50',
				className
			)}
			{...restProps}
		>
			{#snippet child({ props })}
				<InputGroup.Input {...props} bind:value bind:ref />
			{/snippet}
		</CommandPrimitive.Input>
		<InputGroup.Addon>
			<ThemeIcon role="search" class="size-4 shrink-0 opacity-50" />
		</InputGroup.Addon>
		{#if trailing}
			<InputGroup.Addon align="inline-end">{@render trailing()}</InputGroup.Addon>
		{/if}
	</InputGroup.Root>
</div>
