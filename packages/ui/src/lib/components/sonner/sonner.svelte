<script lang="ts">
	import { Toaster as Sonner, type ToasterProps as SonnerProps } from 'svelte-sonner';
	import { mode } from 'mode-watcher';
	import { ProtectedIcon, ThemeIcon } from '../../themes/icons/index.js';

	let { ...restProps }: SonnerProps = $props();
</script>

<Sonner
	data-slot="toaster"
	theme={mode.current}
	class="toaster group"
	position="top-center"
	offset={{
		top: '16px',
		bottom: 'calc(var(--toast-bottom-clearance, 0px) + 24px)'
	}}
	mobileOffset={{
		top: 'calc(env(safe-area-inset-top, 0px) + 4rem)',
		bottom: 'calc(var(--toast-bottom-clearance, 0px) + 16px)'
	}}
	style="--normal-bg: var(--popover); --normal-text: var(--popover-foreground); --normal-border: var(--border);"
	{...restProps}
>
	{#snippet loadingIcon()}<ProtectedIcon icon="loading" class="size-4 animate-spin motion-reduce:animate-none" />{/snippet}
	{#snippet successIcon()}<ProtectedIcon icon="success" class="size-4" />{/snippet}
	{#snippet errorIcon()}<ProtectedIcon icon="error" class="size-4" />{/snippet}
	{#snippet infoIcon()}<ProtectedIcon icon="info" class="size-4" />{/snippet}
	{#snippet warningIcon()}<ProtectedIcon icon="warning" class="size-4" />{/snippet}
</Sonner>

<style>
	/* One quiet card for every message: the icon carries the tone, the close key sits
	   in the row, and the action reads as a link. */
	:global([data-sonner-toaster] [data-sonner-toast][data-styled='true']) {
		align-items: center;
		gap: 0.625rem;
		padding: 0.75rem 0.875rem;
		border: 1px solid var(--border);
		border-radius: var(--radius-lg, 0.75rem);
		background: var(--popover);
		box-shadow:
			0 2px 6px rgb(0 0 0 / 0.08),
			0 12px 32px -8px rgb(0 0 0 / 0.32);
		color: var(--popover-foreground);
		font-size: 0.875rem;
		line-height: 1.25rem;
	}

	:global([data-sonner-toaster] [data-sonner-toast][data-styled='true'] [data-content]) {
		flex: 1;
		min-width: 0;
	}

	:global([data-sonner-toaster] [data-sonner-toast][data-styled='true'] [data-description]) {
		color: var(--muted-foreground);
		overflow-wrap: anywhere;
	}

	:global([data-sonner-toaster] [data-sonner-toast][data-styled='true'] [data-icon]) {
		margin: 0;
	}

	:global([data-sonner-toaster] [data-sonner-toast][data-styled='true'][data-type='success'] [data-icon]) {
		color: var(--success-foreground);
	}

	:global([data-sonner-toaster] [data-sonner-toast][data-styled='true'][data-type='error'] [data-icon]) {
		color: var(--destructive);
	}

	:global([data-sonner-toaster] [data-sonner-toast][data-styled='true'][data-type='warning'] [data-icon]) {
		color: var(--warning-foreground);
	}

	:global([data-sonner-toaster] [data-sonner-toast][data-styled='true'][data-type='info'] [data-icon]) {
		color: var(--info-foreground);
	}

	/* The card takes the colour of its tone, like a notice, so it stands out from the page. */
	:global([data-sonner-toaster] [data-sonner-toast][data-styled='true'][data-type='success']) {
		border-color: color-mix(in srgb, var(--success-foreground) 35%, var(--success));
		background: var(--success);
	}

	:global([data-sonner-toaster] [data-sonner-toast][data-styled='true'][data-type='warning']) {
		border-color: color-mix(in srgb, var(--warning-foreground) 35%, var(--warning));
		background: var(--warning);
	}

	:global([data-sonner-toaster] [data-sonner-toast][data-styled='true'][data-type='info']) {
		border-color: color-mix(in srgb, var(--info-foreground) 35%, var(--info));
		background: var(--info);
	}

	:global([data-sonner-toaster] [data-sonner-toast][data-styled='true'][data-type='error']) {
		border-color: color-mix(in srgb, var(--destructive) 45%, var(--border));
		background: color-mix(in srgb, var(--destructive) 10%, var(--popover));
	}

	:global([data-sonner-toaster] [data-sonner-toast][data-styled='true'] [data-button]) {
		flex-shrink: 0;
		height: 1.75rem;
		margin: 0;
		padding: 0 0.5rem;
		border-radius: var(--radius-sm, 0.375rem);
		background: transparent;
		color: var(--action-link);
		font-size: 0.875rem;
		font-weight: 600;
	}

	:global([data-sonner-toaster] [data-sonner-toast][data-styled='true'] [data-button]:hover) {
		background: var(--muted);
	}

	:global([data-sonner-toaster] [data-sonner-toast][data-styled='true'] [data-close-button]) {
		position: static;
		order: 9;
		width: 1.5rem;
		height: 1.5rem;
		min-width: 0;
		min-height: 0;
		transform: none;
		border: 0;
		border-radius: var(--radius-sm, 0.375rem);
		background: transparent;
		color: var(--muted-foreground);
	}

	:global([data-sonner-toaster] [data-sonner-toast][data-styled='true'] [data-close-button]:hover) {
		border: 0;
		background: var(--muted);
		color: var(--foreground);
	}

	@media (max-width: 600px) {
		:global([data-sonner-toaster][data-x-position]) {
			left: var(--mobile-offset-left);
			right: var(--mobile-offset-right);
			width: auto;
			transform: none !important;
			transition: none;
		}

		:global([data-sonner-toaster]) :global([data-sonner-toast]) {
			width: 100%;
		}
	}
</style>
