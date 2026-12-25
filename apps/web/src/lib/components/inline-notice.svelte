<script lang="ts">
	import type { Snippet } from 'svelte';
	import * as Alert from '@openpost/ui/components/alert';
	import { Button } from '@openpost/ui/components/button';
	import { ProtectedIcon, ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { m } from '#lib/paraglide/messages.js';
	import { cn } from '#lib/utils.ts';

	interface Props {
		tone?: 'error' | 'success' | 'warning' | 'info';
		size?: 'default' | 'compact';
		label?: string;
		message?: string;
		children?: Snippet;
		actions?: Snippet;
		onDismiss?: () => void;
		dismissLabel?: string;
		class?: string;
	}

	let {
		tone = 'info',
		size = 'default',
		label,
		message,
		children,
		actions,
		onDismiss,
		dismissLabel = m.common_dismiss(),
		class: className
	}: Props = $props();
</script>

<!-- The action stands beside the words instead of over them, so long words never run under it.
     The icon goes with the first line, wherever the action's height puts it. -->
<Alert.Root
	data-slot="inline-notice"
	variant={tone === 'error' ? 'destructive' : tone}
	class={cn(
		'grid-cols-[minmax(0,1fr)_auto] gap-x-2 has-data-[slot=alert-action]:pe-2.5',
		size === 'compact' && 'py-1.5 text-xs',
		className
	)}
	role={tone === 'error' ? 'alert' : 'status'}
	aria-live={tone === 'error' ? 'assertive' : 'polite'}
	aria-label={label}
>
	<Alert.Description
		class={cn('flex min-w-0 items-start gap-2 self-center', size === 'compact' && 'text-xs')}
	>
		<ProtectedIcon icon={tone} class="h-lh w-4 shrink-0" />
		<div class="min-w-0 flex-1">
			{#if message}{message}{/if}
			{@render children?.()}
		</div>
	</Alert.Description>
	{#if actions || onDismiss}
		<Alert.Action class="static -my-0.5 flex flex-wrap items-center gap-2 self-center">
			{@render actions?.()}
			{#if onDismiss}
				<Button variant="ghost" size="icon-xs" onclick={onDismiss} aria-label={dismissLabel}>
					<ThemeIcon role="close" />
				</Button>
			{/if}
		</Alert.Action>
	{/if}
</Alert.Root>
