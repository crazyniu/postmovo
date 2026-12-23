<script lang="ts">
	import { Button } from '@openpost/ui/components/button';
	import { Input } from '@openpost/ui/components/input';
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

	const clearShown = $derived(value !== '');
</script>

<div class={cn('relative min-w-0', onclear && 'list-search-field', className)}>
	<ThemeIcon
		role="search"
		class="pointer-events-none absolute start-3 top-1/2 size-4 -translate-y-1/2 text-muted-foreground"
	/>
	<Input
		type="search"
		bind:value
		placeholder={label}
		aria-label={label}
		class={cn('ps-9', onclear && clearShown && 'pe-10')}
	/>
	{#if onclear && clearShown}
		<Button
			type="button"
			variant="ghost"
			size="icon-sm"
			class="absolute end-0.5 top-1/2 -translate-y-1/2"
			aria-label={clearLabel}
			onclick={onclear}
		>
			<ThemeIcon role="close" class="size-4" />
		</Button>
	{/if}
</div>

<style>
	.list-search-field :global(input::-webkit-search-cancel-button) {
		display: none;
	}
</style>
