<!-- An outline button that opens the file chooser; replaces the browser's raw file input. -->
<script lang="ts">
	import { buttonVariants } from '@openpost/ui/components/button';
	import { Input } from '@openpost/ui/components/input';
	import { ProtectedIcon, ThemeIcon } from '@openpost/ui/themes/icons/index';

	let {
		id,
		label,
		ariaLabel,
		accept,
		busy = false,
		disabled = false,
		class: className = '',
		onfile
	}: {
		id?: string;
		label: string;
		/** Says what the file is for where the label alone does not. */
		ariaLabel?: string;
		accept: string;
		busy?: boolean;
		disabled?: boolean;
		class?: string;
		onfile: (file: File) => void;
	} = $props();
</script>

<label
	data-action-intent="ordinary"
	aria-disabled={disabled || busy || undefined}
	class={[
		buttonVariants({ variant: 'outline' }),
		'has-[:focus-visible]:ring-2 has-[:focus-visible]:ring-ring',
		disabled || busy ? 'pointer-events-none cursor-not-allowed opacity-50' : 'cursor-pointer',
		className
	]}
>
	{#if busy}
		<ProtectedIcon icon="loading" class="size-4 animate-spin motion-reduce:animate-none" />
	{:else}
		<ThemeIcon role="upload" class="size-4" />
	{/if}
	{label}
	<Input
		{id}
		type="file"
		aria-label={ariaLabel}
		class="sr-only !size-px !min-h-0 !min-w-0 !p-0"
		{accept}
		disabled={disabled || busy}
		onchange={(event) => {
			const file = event.currentTarget.files?.[0];
			event.currentTarget.value = '';
			if (file) onfile(file);
		}}
	/>
</label>
