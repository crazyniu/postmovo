<script lang="ts">
	// PostMovo fork: the app's sidebar. The main pages, the developer pages,
	// Members and Settings at the bottom, and the account below them. A section
	// with several pages, and Settings, put their own menu in the main one's place.
	import { ChevronsUpDown } from '@lucide/svelte';
	import { page } from '$app/state';
	import { resolve } from '$app/paths';
	import * as Avatar from '@openpost/ui/components/avatar';
	import * as DropdownMenu from '@openpost/ui/components/dropdown-menu';
	import PostmovoWordmark from '@openpost/ui/components/postmovo-wordmark.svelte';
	import * as Sidebar from '@openpost/ui/components/sidebar';
	import {
		publicationReviewInboxQueryOptions,
		workspaceTeamQueryOptions
	} from '@openpost/query-catalog';
	import { createQuery } from '@tanstack/svelte-query';
	import { isBrowserHandledClick, isConfinedApprover } from '#lib/app-navigation.ts';
	import { resolveAppPath } from '#lib/app-path.ts';
	import { getAuthenticatedMediaURL } from '#lib/media-url.ts';
	import { m } from '#lib/paraglide/messages.js';
	import AccountMenu from '#lib/postmovo/account/account-menu.svelte';
	import { workspaceInitials } from '#lib/postmovo/account/workspace-initials.ts';
	import { planDialog } from '#lib/postmovo/billing/plan-dialog-state.svelte.ts';
	import PlanDialog from '#lib/postmovo/billing/plan-dialog.svelte';
	import {
		bottomEntries,
		developerEntries,
		frameEntryOf,
		frameEntryShown,
		framePages,
		inSettingsMenu,
		mainEntries,
		type FrameEntry
	} from '#lib/postmovo/frame/navigation.ts';
	import SectionMenu from '#lib/postmovo/frame/section-menu.svelte';
	import { claimPendingReferral } from '#lib/postmovo/referral/referral.ts';
	import SettingsSidebarNav from '#lib/postmovo/settings-sidebar-nav.svelte';
	import { featureVisibilityQueryOptions } from '#lib/postmovo/shell.ts';
	import SidebarViews from '#lib/postmovo/views/sidebar-views.svelte';
	import {
		formatUnreadBadge,
		inboxUnreadQueryOptions,
		inboxUnreadTotal
	} from '#lib/query/inbox.ts';
	import { publicationReviewQueryAPI } from '#lib/query/publication-reviews.ts';
	import { workspaceSettingsQueryAPI } from '#lib/query/workspace-settings.ts';
	import { auth } from '#lib/stores/auth.ts';
	import { notificationInbox } from '#lib/stores/notifications.svelte.ts';
	import { publicationView } from '#lib/stores/publication-view.svelte.ts';
	import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
	import CreateWorkspaceDialog from './create-workspace-dialog.svelte';
	import Logo from './Logo.svelte';

	const sidebar = Sidebar.useSidebar();
	let createWorkspaceOpen = $state(false);
	let accountMenuOpen = $state(false);

	const workspace = $derived(workspaceCtx.currentWorkspace);
	const workspaceId = $derived(workspace?.id ?? '');
	const pathname = $derived(page.url.pathname);
	const confined = $derived(isConfinedApprover(workspace));

	// The arrow of the Settings menu returns to the last page outside Settings.
	const settingsMenu = $derived(inSettingsMenu(pathname));
	let settingsBackHref = $state('/home');
	$effect(() => {
		if (!settingsMenu) settingsBackHref = `${pathname}${page.url.search}`;
	});
	// A person who signed up through a Refer a Friend link is counted for it
	// the first time the app opens; a failed request waits for the next visit.
	$effect(() => {
		void claimPendingReferral().catch(() => {});
	});

	const visibility = createQuery(() => ({
		...featureVisibilityQueryOptions(),
		enabled: !confined
	}));
	const linksHidden = $derived((visibility.data?.hidden ?? []).includes('links'));
	// An admin approves posts as well, once there is somebody to send them.
	const team = createQuery(() => ({
		...workspaceTeamQueryOptions(workspaceSettingsQueryAPI, workspaceId),
		enabled:
			Boolean(workspaceId && workspace?.client_reviews_enabled) && workspace?.role === 'admin'
	}));
	const hasTeam = $derived(
		(team.data?.members ?? []).filter((member) => member.status === 'active').length > 1
	);
	const shown = (entry: FrameEntry) =>
		frameEntryShown(entry.id, workspace, { linksHidden, hasTeam });
	const main = $derived(mainEntries.filter(shown));
	const developers = $derived(developerEntries.filter(shown));
	const bottom = $derived(bottomEntries.filter(shown));
	const section = $derived(frameEntryOf(pathname));
	const activeEntry = $derived(section?.id);
	const sectionPages = $derived(framePages(section, workspace));
	// The section's arrow shows the main menu until the next page opens.
	let mainMenuAt = $state('');
	const sectionOpen = $derived(sectionPages.length > 0 && mainMenuAt !== pathname);

	const approvals = createQuery(() => ({
		...publicationReviewInboxQueryOptions(publicationReviewQueryAPI, workspaceId),
		enabled: Boolean(workspaceId) && main.some(({ id }) => id === 'approvals')
	}));
	const inbox = createQuery(() => ({
		...inboxUnreadQueryOptions(workspaceId),
		enabled: Boolean(workspaceId) && !confined
	}));
	// Posts waiting for this approver, and comments nobody has read.
	const waiting = $derived<Partial<Record<FrameEntry['id'], number>>>({
		approvals: approvals.data?.items.length ?? 0,
		inbox: inboxUnreadTotal(inbox.data)
	});

	// Notifications open from the account menu, so its button carries a dot
	// while any are unread.
	const unreadNotifications = $derived(notificationInbox.snapshot(workspaceId).unreadCount);
	const workspaceName = $derived(workspace?.name ?? m.common_select_workspace());
	const workspaceAvatar = $derived(getAuthenticatedMediaURL(workspace?.avatar_url.trim() ?? ''));

	function closeOnPhone(event: MouseEvent) {
		if (isBrowserHandledClick(event)) return;
		mainMenuAt = '';
		sidebar.setOpenMobile(false);
	}
</script>

{#snippet entryLink(entry: FrameEntry)}
	{@const active = activeEntry === entry.id}
	{@const label = entry.label()}
	{@const badge = waiting[entry.id] ?? 0}
	<Sidebar.MenuItem>
		<Sidebar.MenuButton
			isActive={active}
			class="text-sm [@media(pointer:coarse)]:h-11"
			tooltipContent={label}
			onclick={closeOnPhone}
		>
			{#snippet child({ props })}
				<a
					{...props}
					href={resolveAppPath(entry.id === 'posts' ? publicationView.href : entry.href)}
					aria-current={active ? 'page' : undefined}
					aria-label={badge > 0 ? m.nav_unread_label({ label, count: badge }) : undefined}
				>
					<entry.icon aria-hidden="true" />
					<span>{label}</span>
				</a>
			{/snippet}
		</Sidebar.MenuButton>
		{#if badge > 0}
			<Sidebar.MenuBadge
				class="top-1/2! -translate-y-1/2 rounded-full bg-primary text-[11px] font-semibold text-primary-foreground!"
				aria-hidden="true">{formatUnreadBadge(badge)}</Sidebar.MenuBadge
			>
		{/if}
	</Sidebar.MenuItem>
{/snippet}

<Sidebar.Root
	collapsible="icon"
	class="pt-[env(safe-area-inset-top)] md:top-(--frame-banner-height) md:h-[calc(100svh-var(--frame-banner-height))]"
>
	<Sidebar.Header
		class="h-14 shrink-0 flex-row items-center border-b px-3 py-0"
		data-testid="app-sidebar"
	>
		<a
			href={resolve('/home')}
			class="flex h-8 min-w-0 items-center gap-2 rounded-[4px] px-1 text-lg font-bold tracking-tight outline-none focus-visible:ring-3 focus-visible:ring-sidebar-ring/50"
			aria-label={m.app_branding_home({ name: 'PostMovo' })}
			data-testid="sidebar-home-brand"
		>
			<Logo width={24} height={24} decorative />
			<PostmovoWordmark class="group-data-[collapsible=icon]:hidden" />
		</a>
	</Sidebar.Header>

	<!-- Folded, every entry keeps a 32px square in the middle of the rail. -->
	<Sidebar.Content class="overflow-y-auto py-3 ps-3 pe-[11px]">
		{#if settingsMenu}
			<SettingsSidebarNav
				backHref={settingsBackHref}
				onNavigate={() => sidebar.setOpenMobile(false)}
			/>
		{:else if section && sectionOpen}
			<SectionMenu
				entry={section}
				pages={sectionPages}
				hrefOf={(item) => (item.href === '/publications' ? publicationView.href : item.href)}
				onback={() => (mainMenuAt = pathname)}
				onnavigate={() => sidebar.setOpenMobile(false)}
			/>
			{#if section.id === 'posts'}
				<SidebarViews {workspaceId} onnavigate={() => sidebar.setOpenMobile(false)} />
			{/if}
		{:else}
			<Sidebar.Menu class="gap-0.5" data-testid="sidebar-workspace-navigation">
				{#each main as entry (entry.id)}{@render entryLink(entry)}{/each}
			</Sidebar.Menu>
			{#if developers.length > 0}
				<Sidebar.Group class="mt-3 p-0">
					<Sidebar.GroupLabel
						class="font-medium text-muted-foreground group-data-[collapsible=icon]:hidden"
						>{m.postmovo_nav_developers()}</Sidebar.GroupLabel
					>
					<Sidebar.Menu class="gap-0.5">
						{#each developers as entry (entry.id)}{@render entryLink(entry)}{/each}
					</Sidebar.Menu>
				</Sidebar.Group>
			{/if}
		{/if}
		<Sidebar.Menu class="mt-auto gap-0.5 pt-3" data-testid="sidebar-bottom-navigation">
			{#each bottom as entry (entry.id)}{@render entryLink(entry)}{/each}
		</Sidebar.Menu>
	</Sidebar.Content>

	<Sidebar.Footer
		class="border-t px-3 py-2 group-data-[collapsible=icon]:pe-[11px]"
		data-testid="sidebar-workspace-footer"
	>
		<DropdownMenu.Root bind:open={accountMenuOpen}>
			<DropdownMenu.Trigger>
				{#snippet child({ props })}
					<Sidebar.MenuButton
						{...props}
						size="lg"
						class="h-11 gap-3 py-0.5 ps-1 pe-2 group-data-[collapsible=icon]:justify-center data-[state=open]:bg-sidebar-accent"
						tooltipContent={workspaceName}
						aria-label={unreadNotifications > 0
							? `${m.sidebar_switch_workspace()}: ${workspaceName}. ${m.notifications_bell_label({ count: unreadNotifications })}`
							: `${m.sidebar_switch_workspace()}: ${workspaceName}`}
						data-testid="workspace-menu-trigger"
					>
						<span class="relative shrink-0">
							<Avatar.Root class="size-6 rounded-[6px] after:rounded-[6px]">
								{#if workspaceAvatar}<Avatar.Image
										src={workspaceAvatar}
										alt=""
										class="rounded-[6px]"
									/>{/if}
								<Avatar.Fallback
									class="rounded-[6px] bg-foreground text-[10px] font-semibold text-background"
								>
									{workspaceInitials(workspace?.name)}
								</Avatar.Fallback>
							</Avatar.Root>
							{#if unreadNotifications > 0}
								<span
									class="absolute -end-1 -top-1 size-2.5 rounded-full bg-primary ring-2 ring-sidebar"
									aria-hidden="true"
									data-testid="sidebar-unread-dot"
								></span>
							{/if}
						</span>
						<span
							class="grid min-w-0 flex-1 text-start text-sm leading-5 group-data-[collapsible=icon]:hidden"
						>
							<span class="truncate">{workspaceName}</span>
							<span class="truncate text-muted-foreground">{$auth.user?.email}</span>
						</span>
						<ChevronsUpDown
							class="ms-auto size-4 text-muted-foreground group-data-[collapsible=icon]:hidden"
							aria-hidden="true"
						/>
					</Sidebar.MenuButton>
				{/snippet}
			</DropdownMenu.Trigger>
			<DropdownMenu.Content class="w-72" side="top" align="start" sideOffset={6}>
				<AccountMenu
					onNavigate={() => {
						accountMenuOpen = false;
						sidebar.setOpenMobile(false);
					}}
					onCreateWorkspace={() => {
						accountMenuOpen = false;
						sidebar.setOpenMobile(false);
						createWorkspaceOpen = true;
					}}
				/>
			</DropdownMenu.Content>
		</DropdownMenu.Root>
	</Sidebar.Footer>
</Sidebar.Root>

<CreateWorkspaceDialog bind:open={createWorkspaceOpen} />
<!-- Settings pages open the plans too, so the dialog lives outside the navigation.
     Mounted anew for each opening, it lies above the dialog it was opened from. -->
{#key planDialog.openings}<PlanDialog />{/key}
