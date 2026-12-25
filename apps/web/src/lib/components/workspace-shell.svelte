<script lang="ts">
	import { untrack, type Snippet } from 'svelte';
	import * as Sidebar from '@openpost/ui/components/sidebar';
	import PostMovoSidebar from './postmovo-sidebar.svelte';
	import MobileBottomNav from './mobile-bottom-nav.svelte';
	import PostMovoMobileNav from './postmovo-mobile-nav.svelte';
	import { resolve } from '$app/paths';
	import { ui } from '#lib/stores/ui.svelte.ts';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import NotificationBell from './notification-bell.svelte';
	import MobileWorkspaceSwitcher from './mobile-workspace-switcher.svelte';
	import IdeateHost from './post-builder/ideate-host.svelte';
	import ComposerModal from '#lib/postmovo/composer/composer-modal.svelte';
	import { createChannelStanding } from '#lib/postmovo/channels/channel-standing.svelte.ts';
	import ConnectDialogHost from '#lib/postmovo/channels/connect-dialog-host.svelte';
	import ConnectionArrival from '#lib/postmovo/channels/connection-arrival.svelte';
	import { watchWorkspaceAccess } from '#lib/postmovo/frame/access-watch.ts';
	import AppStrip, { appStripHeight } from '#lib/postmovo/frame/app-strip.svelte';
	import TopBar from '#lib/postmovo/frame/top-bar.svelte';
	import { notificationInbox } from '#lib/stores/notifications.svelte.ts';
	import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
	import { trackOnScreenKeyboard } from '#lib/on-screen-keyboard.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { isConfinedApprover } from '#lib/app-navigation.ts';

	let { children }: { children: Snippet } = $props();
	const confined = $derived(isConfinedApprover(workspaceCtx.currentWorkspace));
	const standing = createChannelStanding(() =>
		confined ? '' : (workspaceCtx.currentWorkspace?.id ?? '')
	);

	let stripShown = $state(false);

	$effect(() => trackOnScreenKeyboard());
	$effect(() => watchWorkspaceAccess());

	function startNewPost(event: MouseEvent) {
		if (!ui.startNewPost()) event.preventDefault();
	}

	$effect(() => {
		const workspaceId = workspaceCtx.currentWorkspace?.id ?? '';
		if (!workspaceId) return;
		untrack(() => void notificationInbox.ensureLoaded(workspaceId));
		return notificationInbox.startAutoRefresh(workspaceId);
	});
</script>

<a
	href="#main-content"
	class="fixed start-2 top-2 z-[100] -translate-y-24 rounded-md bg-background px-3 py-2 text-sm font-medium shadow-lg transition-transform focus:translate-y-0 focus:ring-2 focus:ring-ring focus:outline-none"
>
	{m.common_skip_to_content()}
</a>
{#if workspaceCtx.currentWorkspace && !confined}
	<AppStrip
		workspaceId={workspaceCtx.currentWorkspace.id}
		canConnect={workspaceCtx.currentWorkspace.can_connect}
		bind:shown={stripShown}
	/>
{/if}
<!-- Phones scroll the document so pull to refresh, tap to top and collapsing browser bars work;
	from md up the shell keeps a fixed frame and the content scrolls inside it. -->
<Sidebar.Provider
	data-document-scroll
	class="max-md:h-auto md:h-[calc(100svh-var(--frame-banner-height))] md:min-h-0 md:pt-[env(safe-area-inset-top)]"
	style="--sidebar-width-icon: 3.5rem; --frame-banner-height: {stripShown
		? appStripHeight
		: '0px'}; --mobile-bottom-nav-height: 3.5rem; --mobile-bottom-nav-clearance: calc(var(--mobile-bottom-nav-height) + env(safe-area-inset-bottom));"
>
	<PostMovoSidebar />
	<Sidebar.Inset
		id="main-content"
		tabindex={-1}
		class="pb-[var(--mobile-bottom-nav-clearance)] md:overflow-hidden md:pb-0"
	>
		<div
			data-keyboard-collapse
			class="sticky top-0 z-30 flex min-h-12 shrink-0 items-center justify-between gap-3 border-b bg-background/96 px-4 pt-[env(safe-area-inset-top)] backdrop-blur-md md:hidden"
		>
			<MobileWorkspaceSwitcher />
			<div class="flex items-center gap-1">
				{#if workspaceCtx.currentWorkspace?.can_edit && standing.some}
					<!-- PostMovo fork: New lives in the phone top bar, once there is a
						channel to post to. -->
					<a
						href={resolve('/')}
						class="relative flex h-9 min-h-0! items-center gap-1.5 rounded-md bg-primary px-3 text-sm font-semibold text-primary-foreground outline-none after:absolute after:-inset-1 hover:bg-primary/90 focus-visible:ring-3 focus-visible:ring-ring/50"
						aria-label={m.common_new_post()}
						data-testid="mobile-new-post"
						onclick={startNewPost}
					>
						<ThemeIcon role="add" class="size-4" />
						{m.common_create()}
					</a>
				{/if}
				<NotificationBell />
			</div>
		</div>
		<TopBar />
		<div class="flex min-h-0 flex-1 flex-col md:overflow-auto">
			{@render children()}
		</div>
		{#if confined}<MobileBottomNav />{:else}<PostMovoMobileNav />{/if}
		{#if !confined}<IdeateHost />{/if}
		{#if workspaceCtx.currentWorkspace?.can_edit}<ComposerModal />{/if}
		{#if workspaceCtx.currentWorkspace?.can_connect}<ConnectDialogHost />{/if}
		{#if !confined}<ConnectionArrival />{/if}
	</Sidebar.Inset>
</Sidebar.Provider>
