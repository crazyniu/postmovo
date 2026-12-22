<script lang="ts">
	import { appBranding } from '#lib/app-branding.svelte.ts';
	import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
	import { goto, onNavigate } from '$app/navigation';
	import { page } from '$app/state';
	import { resolveAppPath } from '#lib/app-path.ts';
	import ComposeShell from '#lib/components/compose-shell.svelte';
	import ComposerFrame from '#lib/postmovo/composer/composer-frame.svelte';
	import { m } from '#lib/paraglide/messages.js';
	import { sidebarPreferences } from '#lib/stores/sidebar-preferences.svelte.ts';
	import { appEntryPath } from '#lib/app-navigation.ts';
	import { personalPreferences } from '#lib/postmovo/preferences/personal.svelte.ts';

	function entryPath(entry: ReturnType<typeof appEntryPath>) {
		return entry === '/home' ? personalPreferences.landingPath : entry;
	}

	const openComposer = sidebarPreferences.shouldOpenComposer(page.url.search !== '');
	if (openComposer) sidebarPreferences.requestComposer();

	onNavigate(({ to, shallow, type }) => {
		if (shallow && type === 'goto') return;
		if (to?.url.pathname !== '/') sidebarPreferences.leaveComposer();
	});

	$effect(() => {
		const workspace = workspaceCtx.currentWorkspace;
		if (!openComposer || (workspace && !workspace.can_edit))
			// PostMovo fork: Home gives way to the person's landing page.
			void goto(resolveAppPath(entryPath(appEntryPath(workspace))), { replaceState: true });
	});
</script>

<svelte:head>
	<title>{appBranding.profile.display_name}</title>
</svelte:head>

<div class="flex flex-1 flex-col overflow-hidden">
	{#if openComposer && workspaceCtx.currentWorkspace?.can_edit}
		<ComposerFrame title={m.common_create_post()}>
			<ComposeShell />
		</ComposerFrame>
	{/if}
</div>
