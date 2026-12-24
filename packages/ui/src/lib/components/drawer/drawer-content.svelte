<script lang="ts">
	// PostMovo fork: the drawer a list opens beside itself, for details and forms.
	import type { ComponentProps, Snippet } from 'svelte';
	import SheetContent from '../sheet/sheet-content.svelte';

	let {
		ref = $bindable(null),
		size = 'default',
		children,
		...restProps
	}: Omit<ComponentProps<typeof SheetContent>, 'side' | 'showCloseButton' | 'children'> & {
		/** `wide` holds a post with its networks, `full` a form with its preview. */
		size?: 'default' | 'wide' | 'full';
		children: Snippet;
	} = $props();
</script>

<SheetContent bind:ref side="right" showCloseButton={false} data-drawer={size} {...restProps}>
	{@render children()}
</SheetContent>
