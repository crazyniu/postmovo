<script lang="ts">
	// PostMovo fork: /calendar shows Buffer's Publish calendar instead of
	// upstream's, which stays in +page.svelte untouched for upstream syncs.
	// Review-only clients keep upstream's calendar, and so do instance admins at
	// ?classic (drag to reschedule, notes and draft planning live there).
	import type { Snippet } from 'svelte';
	import { page } from '$app/state';
	import { isConfinedApprover } from '#lib/app-navigation.ts';
	import PublishPage from '#lib/postmovo/publish/publish-page.svelte';
	import { auth } from '#lib/stores/auth.ts';
	import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';

	let { children }: { children: Snippet } = $props();

	const publishCalendar = $derived(
		page.route.id === '/calendar' &&
			!isConfinedApprover(workspaceCtx.currentWorkspace) &&
			!(page.url.searchParams.has('classic') && Boolean($auth.user?.is_admin))
	);
</script>

{#if publishCalendar}
	<PublishPage view="calendar" />
{:else}
	{@render children()}
{/if}
