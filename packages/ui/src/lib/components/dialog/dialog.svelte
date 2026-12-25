<script lang="ts">
	// PostMovo fork: `busy` is our addition to the shadcn component.
	import { Dialog as DialogPrimitive } from 'bits-ui';

	let {
		open = $bindable(false),
		busy = false,
		...restProps
	}: DialogPrimitive.RootProps & {
		/** What it started is under way: no key, click or close button closes it before that is done. */
		busy?: boolean;
	} = $props();
</script>

<DialogPrimitive.Root
	bind:open={
		() => open,
		(next) => {
			if (next || !busy) open = next;
		}
	}
	{...restProps}
/>
