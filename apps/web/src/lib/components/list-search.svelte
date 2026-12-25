<script lang="ts">
	import * as InputGroup from '@openpost/ui/components/input-group';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { cn } from '#lib/utils.ts';

	interface Props {
		label: string;
		value?: string;
		onclear?: () => void;
		clearLabel?: string;
		class?: string;
	}

	let {
		label,
		value = $bindable(''),
		onclear,
		clearLabel = label,
		class: className
	}: Props = $props();
</script>

<InputGroup.Root class={cn('min-w-0', className)}>
	<InputGroup.Addon><ThemeIcon role="search" /></InputGroup.Addon>
	<InputGroup.Input
		type="search"
		bind:value
		placeholder={label}
		aria-label={label}
		class={onclear && '[&::-webkit-search-cancel-button]:hidden'}
	/>
	{#if onclear && value !== ''}
		<InputGroup.Addon align="inline-end">
			<InputGroup.Button size="icon-xs" aria-label={clearLabel} onclick={onclear}>
				<ThemeIcon role="close" />
			</InputGroup.Button>
		</InputGroup.Addon>
	{/if}
</InputGroup.Root>
