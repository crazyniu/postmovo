<script lang="ts">
	import { createQuery } from '@tanstack/svelte-query';
	import { defaultAppBranding } from '@openpost/query-catalog';
	import { auth } from '#lib/stores/auth.ts';
	import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
	import { workspaceAppBrandingOptions } from '#lib/query/app-branding.ts';
	import { appBranding } from '#lib/app-branding.svelte.ts';
	// The address `app.html` starts with.
	const DEFAULT_ICON = '/assets/brand/icon.svg?v=2';
	let { enabled }: { enabled: boolean } = $props();
	const workspaceID = $derived(workspaceCtx.currentWorkspace?.id ?? '');
	const active = $derived(enabled && $auth.isAuthenticated && Boolean(workspaceID));
	const query = createQuery(() => ({
		...workspaceAppBrandingOptions(workspaceID),
		enabled: active
	}));
	const profile = $derived(
		active ? (query.data?.effective ?? defaultAppBranding) : defaultAppBranding
	);
	$effect(() => appBranding.apply(`${$auth.user?.id ?? ''}:${workspaceID}`, active, profile));
	let failedFavicons = $state<string[]>([]);
	const favicon = $derived(
		[profile.logo?.url, DEFAULT_ICON].find((url) => url && !failedFavicons.includes(url)) ??
			DEFAULT_ICON
	);
	$effect(() => {
		if (favicon === DEFAULT_ICON) return;
		let current = true;
		const image = new Image();
		image.onerror = () => {
			if (current) failedFavicons = [...failedFavicons, favicon];
		};
		image.src = favicon;
		return () => {
			current = false;
			image.onerror = null;
		};
	});
	$effect(() => {
		const link = document.querySelector<HTMLLinkElement>('link[rel="icon"]');
		if (!link) return;
		link.href = favicon;
		link.type =
			favicon === DEFAULT_ICON || favicon.endsWith('.svg') ? 'image/svg+xml' : 'image/png';
		return () => {
			link.href = DEFAULT_ICON;
			link.type = 'image/svg+xml';
		};
	});
</script>
