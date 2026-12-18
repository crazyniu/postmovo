<script lang="ts">
	// PostMovo fork: /publications shows Buffer's Publish page instead of
	// upstream's list, which stays in +page.svelte untouched for upstream syncs.
	// Review-only clients keep upstream's list, and so do instance admins at
	// ?classic (grid view, batch review and the job log are outside Buffer's scope).
	import type { Snippet } from 'svelte';
	import { page } from '$app/state';
	import { isConfinedApprover } from '#lib/app-navigation.ts';
	import PublishPage from '#lib/postmovo/publish/publish-page.svelte';
	import { auth } from '#lib/stores/auth.ts';
	import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';

	let { children }: { children: Snippet } = $props();

	const publishPage = $derived(
		page.route.id === '/publications' &&
			!isConfinedApprover(workspaceCtx.currentWorkspace) &&
			!(page.url.searchParams.has('classic') && Boolean($auth.user?.is_admin))
	);
</script>

{#if publishPage}
	<PublishPage />
{:else}
	{@render children()}
{/if}
