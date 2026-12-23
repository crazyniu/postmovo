<script lang="ts">
	import { appBranding } from '#lib/app-branding.svelte.ts';
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { page } from '$app/state';
	import { resolveAppPath } from '#lib/app-path.ts';
	import AppErrorState from '#lib/components/app-error-state.svelte';
	import AppLoading from '#lib/components/app-loading.svelte';
	import { resolveAppErrorProjection } from '#lib/app-error-presentation.ts';
	import { observeBrowserConnection } from '#lib/browser-connection.ts';
	import { removedRoutePath } from '#lib/postmovo/shell.ts';

	let online = $state(true);
	const error = $derived(resolveAppErrorProjection(page.status, online));
	const title = $derived(error.presentation.title);
	// PostMovo fork: an old bookmark to a removed page goes on to what replaced it.
	const moved = $derived(
		page.status === 404 ? removedRoutePath(page.url.pathname, page.url.search) : null
	);

	$effect(() => {
		if (moved) void goto(resolveAppPath(moved), { replaceState: true });
	});

	onMount(() => {
		return observeBrowserConnection((connected) => (online = connected));
	});

	async function goBack() {
		if (window.history.length > 1) {
			window.history.back();
			return;
		}
		await goto(resolve('/'));
	}

	function retry() {
		window.location.reload();
	}
</script>

<svelte:head>
	<title>{appBranding.title(title)}</title>
</svelte:head>

{#if moved}
	<AppLoading />
{:else}
	<AppErrorState
		status={page.status}
		{online}
		onBack={goBack}
		onRetry={retry}
		homeURL={resolve('/')}
	/>
{/if}
