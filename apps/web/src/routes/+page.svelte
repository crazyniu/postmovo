<script lang="ts">
	// PostMovo fork: the way into the app, never a page of its own. It leads to
	// the person's landing page. The composer opens over that page when the
	// address describes a post, when it was open before a reload, or when it is
	// what the person starts with.
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { resolveAppPath } from '#lib/app-path.ts';
	import { appEntryPath } from '#lib/app-navigation.ts';
	import { hasNoChannel } from '#lib/postmovo/channels/channel-standing.svelte.ts';
	import { describesPost, openComposerDialog } from '#lib/postmovo/composer/composer-modal.ts';
	import { personalPreferences } from '#lib/postmovo/preferences/personal.svelte.ts';
	import { sidebarPreferences } from '#lib/stores/sidebar-preferences.svelte.ts';
	import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';

	onMount(async () => {
		const workspace = workspaceCtx.currentWorkspace;
		const hasPost = describesPost(page.url.searchParams);
		const composerHref = resolveAppPath(`/${hasPost ? page.url.search : ''}`);
		const entry = appEntryPath(workspace);
		await goto(resolveAppPath(entry === '/home' ? personalPreferences.landingPath : entry), {
			replace: true
		});
		if (!workspace?.can_edit || !sidebarPreferences.shouldOpenComposer(hasPost)) return;
		// Without a channel an empty post leads nowhere; the landing page says what does.
		if (!hasPost && (await hasNoChannel(workspace.id))) {
			sidebarPreferences.leaveComposer();
			return;
		}
		sidebarPreferences.requestComposer();
		await openComposerDialog(composerHref);
	});
</script>

<svelte:head>
	<title>PostMovo</title>
</svelte:head>
