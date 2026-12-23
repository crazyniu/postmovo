<script lang="ts">
	// PostMovo fork: Buffer's Create page. Upstream's Scratchpad stays at /ideate.
	import { goto } from '$app/navigation';
	import { untrack } from 'svelte';
	import { appBranding } from '#lib/app-branding.svelte.ts';
	import { resolveAppPath } from '#lib/app-path.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { page } from '$app/state';
	import CreatePage from '#lib/postmovo/create/create-page.svelte';
	import FeedsPage from '#lib/postmovo/feeds/feeds-page.svelte';
	import TemplatesPage from '#lib/postmovo/templates/templates-page.svelte';
	import { auth } from '#lib/stores/auth.ts';
	import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';

	const workspace = $derived(workspaceCtx.currentWorkspace);
	const tab = $derived(page.url.searchParams.get('tab'));
	$effect(() => {
		if (!workspace || workspace.can_edit) return;
		untrack(() => void goto(resolveAppPath('/publications'), { replaceState: true }));
	});
</script>

<svelte:head>
	<title>{m.common_create()} - {appBranding.profile.display_name}</title>
</svelte:head>

{#if workspace?.can_edit}
	{#key `${$auth.user?.id}:${workspace.id}`}
		{#if tab === 'templates'}
			<TemplatesPage workspaceId={workspace.id} />
		{:else if tab === 'feeds'}
			<FeedsPage workspaceId={workspace.id} />
		{:else}
			<CreatePage workspaceId={workspace.id} />
		{/if}
	{/key}
{/if}
