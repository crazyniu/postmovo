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

<!-- The action stands beside the words instead of over them, so long words never run under it. -->
<Alert.Root
	data-slot="inline-notice"
	variant={tone === 'error' ? 'destructive' : tone}
	class={cn(
		'grid-cols-[minmax(0,1fr)_auto] has-data-[slot=alert-action]:pe-2.5 has-[>svg]:grid-cols-[auto_minmax(0,1fr)_auto]',
		size === 'compact' && 'py-1.5 text-xs',
		className
	)}
	role={tone === 'error' ? 'alert' : 'status'}
	aria-live={tone === 'error' ? 'assertive' : 'polite'}
	aria-label={label}
>
	<ProtectedIcon icon={tone} />
	<Alert.Description class={cn('min-w-0 self-center', size === 'compact' && 'text-xs')}>
		{#if message}{message}{/if}
		{@render children?.()}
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
