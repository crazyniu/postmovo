<script lang="ts">
	// PostMovo fork: `busy` is our addition to the shadcn component.
	import { AlertDialog as AlertDialogPrimitive } from 'bits-ui';

	let {
		open = $bindable(false),
		busy = false,
		...restProps
	}: AlertDialogPrimitive.RootProps & {
		/** What it started is under way: no key, click or close button closes it before that is done. */
		busy?: boolean;
	} = $props();
</script>

<AlertDialogPrimitive.Root
	bind:open={
		() => open,
		(next) => {
			if (next || !busy) open = next;
		}
	}
	{...restProps}
/>
