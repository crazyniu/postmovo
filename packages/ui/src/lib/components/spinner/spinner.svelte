<script lang="ts">
	import Loader2Icon from '@lucide/svelte/icons/loader-2';
	import { cn } from '../../utils.js';
	import type { SVGAttributes } from 'svelte/elements';

	let {
		class: className,
		// Beside words that say what is going on it is a picture; alone it needs a label.
		'aria-label': ariaLabel,
		...restProps
	}: Pick<SVGAttributes<SVGSVGElement>, 'class' | 'aria-label'> & { 'data-icon'?: string } = $props();
</script>

<Loader2Icon
	role={ariaLabel ? 'status' : undefined}
	aria-label={ariaLabel}
	aria-hidden={ariaLabel ? undefined : 'true'}
	class={cn('size-4 animate-spin', className)}
	{...restProps}
/>
