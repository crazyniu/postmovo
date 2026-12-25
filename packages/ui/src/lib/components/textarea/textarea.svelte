<script lang="ts">
	import { cn, type WithElementRef, type WithoutChildren } from '../../utils.js';
	import type { HTMLTextareaAttributes } from 'svelte/elements';

	type Props = WithoutChildren<WithElementRef<HTMLTextareaAttributes>> & {
		unstyled?: boolean;
	};

	let {
		ref = $bindable(null),
		value = $bindable(),
		unstyled = false,
		class: className,
		'data-slot': dataSlot = 'textarea',
		...restProps
	}: Props = $props();

	// PostMovo fork: what is written decides its direction, so that an English
	// answer reads right in an Arabic interface. Empty, the page decides.
	const direction = $derived(/\p{L}/u.test(String(value ?? '')) ? 'auto' : undefined);
</script>

<textarea
	bind:this={ref}
	data-slot={dataSlot}
	dir={direction}
	class={cn(
		!unstyled &&
			'border-input dark:bg-input/30 focus-visible:border-ring focus-visible:ring-ring/50 aria-invalid:ring-destructive/20 dark:aria-invalid:ring-destructive/40 aria-invalid:border-destructive dark:aria-invalid:border-destructive/50 disabled:bg-input/50 dark:disabled:bg-input/80 rounded-lg border bg-transparent px-2.5 py-2 text-base transition-colors focus-visible:ring-3 aria-invalid:ring-3 md:text-sm flex field-sizing-content min-h-16 w-full outline-none placeholder:text-muted-foreground disabled:cursor-not-allowed disabled:opacity-50',
		className
	)}
	bind:value
	{...restProps}></textarea>
