<script lang="ts">
	import { Switch as SwitchPrimitive } from 'bits-ui';
	import { cn, type WithoutChildrenOrChild } from '../../utils.js';

	let {
		ref = $bindable(null),
		checked = $bindable(false),
		class: className,
		...restProps
	}: WithoutChildrenOrChild<SwitchPrimitive.RootProps> = $props();
</script>

<!-- A setting that applies on its own. Use Checkbox for choices in a form or a list. -->
<SwitchPrimitive.Root
	bind:ref
	bind:checked
	data-slot="switch"
	data-cuelume-toggle="toggle"
	class={cn(
		'peer relative inline-flex h-5 w-9 shrink-0 items-center rounded-full bg-muted-foreground/45 p-0.5 transition-colors outline-none after:absolute after:-inset-x-2 after:-inset-y-3 focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 focus-visible:ring-offset-background disabled:cursor-not-allowed disabled:opacity-50 aria-invalid:ring-2 aria-invalid:ring-destructive/40 data-checked:bg-action-focal',
		className
	)}
	{...restProps}
>
	<SwitchPrimitive.Thumb
		data-slot="switch-thumb"
		class="pointer-events-none block size-4 rounded-full bg-background shadow-xs transition-[margin] data-checked:ms-4 data-checked:bg-action-focal-foreground"
	/>
</SwitchPrimitive.Root>
