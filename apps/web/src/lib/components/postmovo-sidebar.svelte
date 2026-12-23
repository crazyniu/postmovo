<script lang="ts">
	// PostMovo fork: Buffer's sidebar. New, the main areas, the workspace's
	// channels with their queue counts, and the areas hidden from customers
	// in a box only the instance admin sees.
	import { appBranding } from '#lib/app-branding.svelte.ts';
	import { page } from '$app/state';
	import { resolve } from '$app/paths';
	import { resolveAppPath } from '#lib/app-path.ts';
	import { auth } from '#lib/stores/auth.ts';
	import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
	import { getAuthenticatedMediaURL } from '#lib/media-url.ts';
	import { ui } from '#lib/stores/ui.svelte.ts';
	import { publicationView } from '#lib/stores/publication-view.svelte.ts';
	import { m } from '#lib/paraglide/messages.js';
	import {
		isBrowserHandledClick,
		isConfinedApprover,
		isNavigationItemActive,
		isNavigationItemAvailable,
		primaryNavigation,
		type PrimaryNavigationItem
	} from '#lib/app-navigation.ts';
	import { PanelLeft } from '@lucide/svelte';
	import * as Sidebar from '@openpost/ui/components/sidebar';
	import * as DropdownMenu from '@openpost/ui/components/dropdown-menu';
	import * as Avatar from '@openpost/ui/components/avatar';
	import { ProtectedIcon, ThemeIcon } from '@openpost/ui/themes/icons/index';
	import type { ThemeIconRole } from '@openpost/ui/themes/index';
	import { createQuery } from '@tanstack/svelte-query';
	import type { Component } from 'svelte';
	import {
		accountProvidersQueryOptions,
		publicationReviewInboxQueryOptions,
		workspaceAccountsQueryOptions
	} from '@openpost/query-catalog';
	import { publicationReviewQueryAPI } from '#lib/query/publication-reviews.ts';
	import { accountCatalogQueryAPI } from '#lib/query/accounts.ts';
	import { providerNeedsAdminSetup } from './account-presentation.ts';
	import { queryAPI } from '#lib/query/api.ts';
	import {
		formatUnreadBadge,
		inboxUnreadQueryOptions,
		inboxUnreadTotal
	} from '#lib/query/inbox.ts';
	import Logo from './Logo.svelte';
	import { workspaceInitials } from '#lib/postmovo/account/workspace-initials.ts';
	import BrandName from '#lib/postmovo/brand-name.svelte';
	import { notificationInbox } from '#lib/stores/notifications.svelte.ts';
	import SocialAccountAvatar from './social-account-avatar.svelte';
	import NetworkMark from '#lib/postmovo/network-mark.svelte';
	import { getPlatformName } from '#lib/utils.ts';
	import ReorderList from './reorder-list.svelte';
	import SidebarViews from '#lib/postmovo/views/sidebar-views.svelte';
	import { saveChannelOrder } from '#lib/postmovo/channels/channel-order.ts';
	import AccountMenu from '#lib/postmovo/account/account-menu.svelte';
	import ChannelUsageCard from '#lib/postmovo/billing/channel-usage-card.svelte';
	import PlanDialog from '#lib/postmovo/billing/plan-dialog.svelte';
	import { claimPendingReferral } from '#lib/postmovo/referral/referral.ts';
	import { createPlanStanding, planName } from '#lib/postmovo/billing/plan-standing.svelte.ts';
	import SettingsSidebarNav from '#lib/postmovo/settings-sidebar-nav.svelte';
	import CreateWorkspaceDialog from './create-workspace-dialog.svelte';
	import {
		channelNeedsReconnect,
		channelQueueCountsQueryOptions,
		queuePausesQueryOptions,
		featureVisibilityQueryOptions,
		channelAreaOf,
		channelAreaPath,
		optionalAreas,
		postmovoNavigationPath,
		type ChannelArea,
		suggestedChannelPlatforms,
		type OptionalArea
	} from '#lib/postmovo/shell.ts';

	const sidebar = Sidebar.useSidebar();
	let createWorkspaceOpen = $state(false);
	let footerMenuOpen = $state(false);

	const authState = $derived($auth);
	const workspace = $derived(workspaceCtx.currentWorkspace);
	const workspaceId = $derived(workspace?.id ?? '');
	const pathname = $derived(page.url.pathname);
	// PostMovo fork: as in Buffer, Settings swaps the app navigation for its own
	// menu; its arrow returns to the last page outside Settings.
	const inSettings = $derived(pathname === '/settings' || pathname.startsWith('/settings/'));
	let settingsBackHref = $state('/home');
	$effect(() => {
		if (!inSettings) settingsBackHref = `${pathname}${page.url.search}`;
	});
	// A person who signed up through a Refer a Friend link is counted for it
	// the first time the app opens; a failed request waits for the next visit.
	$effect(() => {
		void claimPendingReferral().catch(() => {});
	});
	const confined = $derived(isConfinedApprover(workspace));
	const isInstanceAdmin = $derived(Boolean(authState.user?.is_admin));

	type NavItem = { id: PrimaryNavigationItem['id']; label: string; icon: ThemeIconRole };
	const mainAreas: NavItem[] = [
		{ id: 'ideate', label: m.common_create(), icon: 'idea' },
		{ id: 'publications', label: m.postmovo_nav_publish(), icon: 'calendar' },
		{ id: 'review', label: m.postmovo_publish_approvals(), icon: 'check' },
		{ id: 'communications', label: m.postmovo_nav_community(), icon: 'communications' },
		{ id: 'analytics', label: m.postmovo_nav_insights(), icon: 'analytics' }
	];
	const navigation = $derived(
		mainAreas
			.map((area) => ({ ...area, item: primaryNavigation.find((item) => item.id === area.id)! }))
			.filter(({ id }) => id !== 'ideate' || workspace?.can_edit)
			.filter(({ item }) => isNavigationItemAvailable(item, workspace))
	);

	// Posts waiting for this approver.
	const approvals = createQuery(() => ({
		...publicationReviewInboxQueryOptions(publicationReviewQueryAPI, workspaceId),
		enabled: Boolean(workspaceId) && navigation.some(({ id }) => id === 'review')
	}));
	const approvalsWaiting = $derived(approvals.data?.items.length ?? 0);

	const accounts = createQuery(() => ({
		...workspaceAccountsQueryOptions(queryAPI, workspaceId),
		enabled: Boolean(workspaceId) && !confined
	}));
	const channels = $derived(accounts.data ?? []);
	const channelEntries = $derived(channels.map((channel) => ({ key: channel.id, channel })));
	const canReorder = $derived(Boolean(workspace?.can_edit) && channels.length > 1);
	const queueCounts = createQuery(() => ({
		...channelQueueCountsQueryOptions(workspaceId),
		enabled: Boolean(workspaceId) && !confined
	}));
	const queued = $derived(
		new Map((queueCounts.data ?? []).map((count) => [count.social_account_id, count.queued]))
	);
	// Buffer counts every channel's queue, 0 included, once the counts are in.
	const countsLoaded = $derived(queueCounts.data !== undefined);
	const pauses = createQuery(() => ({
		...queuePausesQueryOptions(workspaceId),
		enabled: Boolean(workspaceId) && !confined
	}));
	const paused = $derived(new Set((pauses.data ?? []).map((pause) => pause.social_account_id)));
	// Channels the plan locks: over its count, or X on Free.
	const plan = createPlanStanding(() => workspaceId);
	// Notifications open from the account menu, and the workspace button
	// carries a dot while any are unread.
	const unreadNotifications = $derived(notificationInbox.snapshot(workspaceId).unreadCount);
	// Buffer names the plan under the organization.
	const footerLabel = $derived(
		!plan.enabled
			? isInstanceAdmin
				? m.settings_instance_user_admin()
				: m.settings_workspace()
			: plan.trialActive
				? m.postmovo_plan_trial_label()
				: m.postmovo_plan_named({ plan: planName(plan.plan) })
	);
	const queuedTotal = $derived(
		channels.reduce((total, channel) => total + (queued.get(channel.id) ?? 0), 0)
	);
	// Only networks the operator has set up, so a suggestion never dead-ends.
	const providers = createQuery(() => ({
		...accountProvidersQueryOptions(accountCatalogQueryAPI, workspaceId),
		enabled: Boolean(workspaceId) && !confined && Boolean(workspace?.can_connect)
	}));
	const suggested = $derived(
		suggestedChannelPlatforms(
			channels.map((channel) => channel.platform),
			(providers.data ?? [])
				.filter((provider) => !providerNeedsAdminSetup(provider))
				.map((provider) => provider.platform)
		)
	);
	const activeArea = $derived(channelAreaOf(pathname));
	const activeChannel = $derived(activeArea ? page.url.searchParams.get('channel') : null);

	// A channel opens into its Publish, Community and Insights. The channel in
	// view stays open unless it is closed by hand.
	let openedChannels = $state<string[]>([]);
	let closedChannels = $state<string[]>([]);
	const channelOpen = (id: string) =>
		openedChannels.includes(id) || (activeChannel === id && !closedChannels.includes(id));
	function toggleChannel(id: string) {
		const open = channelOpen(id);
		openedChannels = open
			? openedChannels.filter((other) => other !== id)
			: [...openedChannels, id];
		closedChannels = open
			? [...closedChannels, id]
			: closedChannels.filter((other) => other !== id);
	}
	const channelAreas: { area: ChannelArea; id: NavItem['id'] }[] = [
		{ area: 'publish', id: 'publications' },
		{ area: 'community', id: 'communications' },
		{ area: 'insights', id: 'analytics' }
	];
	const channelLinks = $derived(
		channelAreas.flatMap(({ area, id }) => {
			const entry = navigation.find((nav) => nav.id === id);
			return entry ? [{ area, label: entry.label, icon: entry.icon }] : [];
		})
	);
	function channelHref(area: ChannelArea, id: string) {
		return resolveAppPath(channelAreaPath(area, id, publicationView.href));
	}
	function newChannelPost(event: MouseEvent) {
		if (isBrowserHandledClick(event)) return;
		if (!ui.startNewPost()) event.preventDefault();
		else sidebar.setOpenMobile(false);
	}

	const inboxSummary = createQuery(() => ({
		...inboxUnreadQueryOptions(workspaceId),
		enabled: Boolean(workspaceId) && !confined
	}));
	const communityUnread = $derived(inboxUnreadTotal(inboxSummary.data));

	const visibility = createQuery(() => ({
		...featureVisibilityQueryOptions(),
		enabled: !confined
	}));
	const areas = $derived(
		visibility.data
			? optionalAreas(visibility.data.admin_only ?? [])
			: { released: [], adminOnly: [] }
	);
	const adminAreas = $derived(isInstanceAdmin ? areas.adminOnly : []);

	const workspaceName = $derived(workspace?.name ?? m.common_select_workspace());
	const workspaceAvatar = $derived(getAuthenticatedMediaURL(workspace?.avatar_url.trim() ?? ''));
	const initials = $derived(workspaceInitials(workspace?.name));

	function channelName(channel: (typeof channels)[number]) {
		return channel.alias || channel.account_username || channel.platform;
	}

	function navigationHref(item: PrimaryNavigationItem) {
		return resolveAppPath(postmovoNavigationPath(item.id, item.href, publicationView.href));
	}

	function closeOnPhone(event: MouseEvent) {
		if (isBrowserHandledClick(event)) return;
		sidebar.setOpenMobile(false);
	}

	type ConnectDialogProps = { open?: boolean; onConnected: (accountIDs: string[]) => void };

	// Connect a channel opens Buffer's connect dialog in place; a modified click
	// still opens the Accounts page. The dialog loads on first use.
	let ConnectDialog = $state.raw<Component<ConnectDialogProps, object, 'open'>>();
	let connectOpen = $state(false);
	async function openConnect(event: MouseEvent) {
		if (isBrowserHandledClick(event)) return;
		event.preventDefault();
		sidebar.setOpenMobile(false);
		ConnectDialog ??= (await import('./compose/composer-connect-dialog.svelte')).default;
		connectOpen = true;
	}

	function startNewPost(event: MouseEvent) {
		sidebar.setOpenMobile(false);
		if (!ui.startNewPost() || pathname === '/') event.preventDefault();
	}
</script>

{#snippet areaLink(area: OptionalArea, size: string)}
	{@const active = pathname === area.href || pathname.startsWith(`${area.href}/`)}
	<Sidebar.MenuItem>
		<Sidebar.MenuButton
			isActive={active}
			class="{size} [@media(pointer:coarse)]:h-11"
			tooltipContent={area.label()}
			onclick={closeOnPhone}
		>
			{#snippet child({ props })}
				<a {...props} href={resolveAppPath(area.href)} aria-current={active ? 'page' : undefined}>
					<ThemeIcon role={area.icon} class="size-4" />
					<span>{area.label()}</span>
				</a>
			{/snippet}
		</Sidebar.MenuButton>
	</Sidebar.MenuItem>
{/snippet}

<Sidebar.Root collapsible="icon" variant="inset" class="pt-[env(safe-area-inset-top)]">
	{#if inSettings}
		<Sidebar.Content class="gap-0 overflow-y-auto px-3 py-3">
			<SettingsSidebarNav
				backHref={settingsBackHref}
				onNavigate={() => sidebar.setOpenMobile(false)}
			/>
		</Sidebar.Content>
	{:else}
		<Sidebar.Header class="gap-4 px-3 pt-4 pb-3" data-testid="app-sidebar">
			<!-- The logo alone, its mark on the column of the menu's icons. -->
			<div class="flex items-center justify-between gap-2 group-data-[collapsible=icon]:flex-col">
				<a
					href={resolve('/home')}
					class="flex min-h-9 min-w-0 items-center gap-2 rounded-md px-2 text-lg font-bold tracking-tight group-data-[collapsible=icon]:px-0 focus-visible:ring-2 focus-visible:ring-sidebar-ring focus-visible:outline-none"
					aria-label={m.app_branding_home({ name: appBranding.profile.display_name })}
					data-testid="sidebar-home-brand"
				>
					<Logo width={26} height={26} decorative />
					<BrandName class="group-data-[collapsible=icon]:hidden" />
				</a>
				{#if !sidebar.isMobile}
					<button
						type="button"
						class="grid size-8 shrink-0 place-items-center rounded-md text-muted-foreground hover:bg-sidebar-accent hover:text-foreground focus-visible:ring-2 focus-visible:ring-sidebar-ring focus-visible:outline-none"
						aria-label={m.common_toggle_sidebar()}
						aria-expanded={sidebar.open}
						title={m.common_toggle_sidebar()}
						data-testid="sidebar-collapse"
						onclick={() => sidebar.toggle()}
					>
						<PanelLeft class="size-4 rtl:-scale-x-100" aria-hidden="true" />
					</button>
				{/if}
			</div>
			{#if workspace?.can_edit}
				<a
					href={resolve('/')}
					class="flex h-10 items-center justify-center gap-1.5 rounded-md bg-primary font-semibold text-primary-foreground transition-colors group-data-[collapsible=icon]:size-9 group-data-[collapsible=icon]:self-center hover:bg-primary/90 focus-visible:ring-2 focus-visible:ring-sidebar-ring focus-visible:ring-offset-2 focus-visible:ring-offset-sidebar focus-visible:outline-none [@media(pointer:coarse)]:h-11"
					aria-label={m.common_new_post()}
					data-testid="sidebar-new-post"
					onclick={startNewPost}
				>
					<ThemeIcon role="add" class="size-4" />
					<span class="group-data-[collapsible=icon]:hidden">{m.sidebar_new()}</span>
				</a>
			{/if}
		</Sidebar.Header>

		<Sidebar.Content class="gap-0 overflow-y-auto px-3 pb-3">
			<Sidebar.Menu class="gap-0.5" data-testid="sidebar-workspace-navigation">
				{#if !confined}
					{@const active = pathname === '/home'}
					<Sidebar.MenuItem>
						<Sidebar.MenuButton
							isActive={active}
							class="h-9 text-sm [@media(pointer:coarse)]:h-11"
							tooltipContent={m.preview_home()}
							onclick={closeOnPhone}
						>
							{#snippet child({ props })}
								<a {...props} href={resolve('/home')} aria-current={active ? 'page' : undefined}>
									<ThemeIcon role="home" class="size-4" />
									<span>{m.preview_home()}</span>
								</a>
							{/snippet}
						</Sidebar.MenuButton>
					</Sidebar.MenuItem>
				{/if}
				{#each navigation as { id, label, icon, item } (id)}
					{@const active = isNavigationItemActive(item, pathname) && !activeChannel}
					{@const badge =
						id === 'communications' ? communityUnread : id === 'review' ? approvalsWaiting : 0}
					<Sidebar.MenuItem>
						<Sidebar.MenuButton
							isActive={active}
							class="h-9 text-sm [@media(pointer:coarse)]:h-11"
							tooltipContent={label}
							onclick={closeOnPhone}
						>
							{#snippet child({ props })}
								<a
									{...props}
									href={navigationHref(item)}
									aria-current={active ? 'page' : undefined}
									aria-label={badge > 0 ? m.nav_unread_label({ label, count: badge }) : undefined}
								>
									<ThemeIcon role={icon} class="size-4" />
									<span>{label}</span>
								</a>
							{/snippet}
						</Sidebar.MenuButton>
						{#if id === 'publications' && countsLoaded}
							<Sidebar.MenuBadge
								class="end-2 top-1/2! min-w-0 -translate-y-1/2 px-0 font-normal text-muted-foreground"
								aria-hidden="true">{queuedTotal}</Sidebar.MenuBadge
							>
						{:else if badge > 0}
							<Sidebar.MenuBadge
								class="top-1/2! -translate-y-1/2 rounded-full bg-primary text-[11px] font-semibold text-primary-foreground!"
								aria-hidden="true">{formatUnreadBadge(badge)}</Sidebar.MenuBadge
							>
						{/if}
					</Sidebar.MenuItem>
				{/each}
				{#each areas.released as area (area.id)}
					{@render areaLink(area, 'h-9 text-sm')}
				{/each}
			</Sidebar.Menu>

			{#if !confined}
				<SidebarViews {workspaceId} onnavigate={() => sidebar.setOpenMobile(false)} />
				<Sidebar.Group class="mt-3 p-0 group-data-[collapsible=icon]:hidden">
					<div class="flex items-center justify-between px-2 pt-2 pb-1.5">
						<Sidebar.GroupLabel class="h-auto p-0 text-xs font-normal text-muted-foreground"
							>{m.postmovo_sidebar_channels()}</Sidebar.GroupLabel
						>
						<div class="flex items-center">
							<a
								href={resolveAppPath('/settings?tab=channels')}
								class="flex size-7 items-center justify-center rounded-md text-muted-foreground hover:bg-navigation-hover hover:text-foreground focus-visible:ring-2 focus-visible:ring-sidebar-ring focus-visible:outline-none [@media(pointer:coarse)]:size-11"
								aria-label={m.postmovo_sidebar_channel_settings()}
								title={m.postmovo_sidebar_channel_settings()}
								onclick={closeOnPhone}
							>
								<ThemeIcon role="settings" class="size-4" />
							</a>
							{#if workspace?.can_connect}
								<a
									href={resolveAppPath('/accounts')}
									class="flex size-7 items-center justify-center rounded-md text-muted-foreground hover:bg-navigation-hover hover:text-foreground focus-visible:ring-2 focus-visible:ring-sidebar-ring focus-visible:outline-none [@media(pointer:coarse)]:size-11"
									aria-label={m.postmovo_sidebar_connect_channel()}
									title={m.postmovo_sidebar_connect_channel()}
									onclick={openConnect}
								>
									<ThemeIcon role="add" class="size-4" />
								</a>
							{/if}
						</div>
					</div>
					<div data-testid="sidebar-channels">
						<ReorderList
							items={channelEntries}
							scope={workspaceId}
							label={m.postmovo_sidebar_channels()}
							onReorder={(entries) =>
								saveChannelOrder(
									workspaceId,
									entries.map((entry) => entry.key)
								)}
						>
							{#snippet item({ channel }, _index, handle)}
								{@const active = activeChannel === channel.id}
								{@const open = channelOpen(channel.id)}
								{@const count = queued.get(channel.id) ?? 0}
								{@const name = channelName(channel)}
								<div
									data-testid="sidebar-channel"
									data-sidebar="menu-item"
									class="group/menu-item relative mb-0.5"
								>
									<div class="group/channel relative">
										{#if canReorder}
											<button
												{...handle}
												type="button"
												class="absolute -start-3 top-1/2 z-10 flex h-6 w-3 -translate-y-1/2 cursor-grab items-center justify-center rounded-sm text-muted-foreground opacity-0 group-focus-within/channel:opacity-100 group-hover/channel:opacity-100 hover:text-foreground focus-visible:opacity-100 focus-visible:ring-2 focus-visible:ring-sidebar-ring focus-visible:outline-none [@media(pointer:coarse)]:hidden"
												aria-label={m.image_editor_reorder_layer({ name })}
												title={m.common_drag_to_reorder()}
												data-testid="sidebar-channel-reorder"
											>
												<ThemeIcon role="drag" class="size-3.5" />
											</button>
										{/if}
										<Sidebar.MenuButton
											isActive={active && !open}
											class={[
												'h-10 text-sm [@media(pointer:coarse)]:h-11',
												open
													? 'pe-16'
													: 'pe-9 group-focus-within/channel:pe-16 group-hover/channel:pe-16 [@media(pointer:coarse)]:pe-16'
											]}
											onclick={closeOnPhone}
										>
											{#snippet child({ props })}
												<a
													{...props}
													href={channelHref('publish', channel.id)}
													aria-current={active && activeArea === 'publish' && !open
														? 'page'
														: undefined}
												>
													<SocialAccountAvatar
														{name}
														platform={channel.platform}
														avatarUrl={channel.account_avatar_url}
														size="sm"
													/>
													<span class="min-w-0 flex-1 truncate">{name}</span>
												</a>
											{/snippet}
										</Sidebar.MenuButton>
										<span
											class={[
												'pointer-events-none absolute end-2 top-1/2 -translate-y-1/2 text-xs',
												'group-focus-within/channel:hidden group-hover/channel:hidden',
												open && 'hidden',
												'[@media(pointer:coarse)]:hidden'
											]}
										>
											{#if channelNeedsReconnect(channel)}
												<span
													class="flex size-5 items-center justify-center rounded-full bg-destructive/10 text-destructive"
													title={m.postmovo_sidebar_channel_problem()}
												>
													<ProtectedIcon icon="warning" class="size-3.5" />
													<span class="sr-only">{m.postmovo_sidebar_channel_problem()}</span>
												</span>
											{:else if plan.locked.has(channel.id)}
												<span
													class="text-muted-foreground"
													title={m.postmovo_plan_locked_channel()}
													data-testid="sidebar-channel-locked"
												>
													<ThemeIcon role="lock" class="size-4" />
													<span class="sr-only">{m.postmovo_plan_locked_channel()}</span>
												</span>
											{:else if paused.has(channel.id)}
												<span
													class="text-warning-foreground"
													title={m.postmovo_queue_paused_chip()}
												>
													<ProtectedIcon icon="pause" class="size-4" />
													<span class="sr-only">{m.postmovo_queue_paused_chip()}</span>
												</span>
											{:else if countsLoaded}
												<span class="text-muted-foreground tabular-nums">{count}</span>
											{/if}
										</span>
										<div
											class={[
												'absolute end-1 top-1/2 flex -translate-y-1/2 items-center gap-0.5',
												!open &&
													'opacity-0 group-focus-within/channel:opacity-100 group-hover/channel:opacity-100 [@media(pointer:coarse)]:opacity-100'
											]}
										>
											{#if workspace?.can_edit && channel.is_active && !plan.locked.has(channel.id)}
												<a
													href={resolveAppPath(`/?account_ids=${encodeURIComponent(channel.id)}`)}
													class="flex size-6 items-center justify-center rounded-md text-muted-foreground hover:bg-navigation-hover hover:text-foreground focus-visible:ring-2 focus-visible:ring-sidebar-ring focus-visible:outline-none [@media(pointer:coarse)]:size-9"
													aria-label={m.postmovo_sidebar_new_post_for({ channel: name })}
													title={m.postmovo_sidebar_new_post_for({ channel: name })}
													onclick={newChannelPost}
													data-testid="sidebar-channel-new-post"
												>
													<ThemeIcon role="add" class="size-4" />
												</a>
											{/if}
											<button
												type="button"
												class="flex size-6 items-center justify-center rounded-md text-muted-foreground hover:bg-navigation-hover hover:text-foreground focus-visible:ring-2 focus-visible:ring-sidebar-ring focus-visible:outline-none [@media(pointer:coarse)]:size-9"
												aria-expanded={open}
												aria-label={m.postmovo_sidebar_channel_pages({ channel: name })}
												onclick={() => toggleChannel(channel.id)}
												data-testid="sidebar-channel-toggle"
											>
												<ThemeIcon role={open ? 'chevron-up' : 'chevron-down'} class="size-4" />
											</button>
										</div>
									</div>
									{#if open}
										<Sidebar.MenuSub
											class="mx-4 mt-0.5 mb-1 gap-0.5"
											data-testid="sidebar-channel-pages"
										>
											{#each channelLinks as link (link.area)}
												{@const here = active && activeArea === link.area}
												<Sidebar.MenuSubItem>
													<Sidebar.MenuSubButton
														isActive={here}
														class="h-8 text-[13px] [@media(pointer:coarse)]:h-11"
														href={channelHref(link.area, channel.id)}
														aria-current={here ? 'page' : undefined}
														onclick={closeOnPhone}
													>
														<ThemeIcon role={link.icon} class="size-4" />
														<span>{link.label}</span>
														{#if link.area === 'publish' && channelNeedsReconnect(channel)}
															<span
																class="ms-auto text-destructive"
																title={m.postmovo_sidebar_channel_problem()}
															>
																<ProtectedIcon icon="warning" class="size-3.5" />
															</span>
														{:else if link.area === 'publish' && countsLoaded}
															<span class="ms-auto text-xs text-muted-foreground tabular-nums"
																>{count}</span
															>
														{/if}
													</Sidebar.MenuSubButton>
												</Sidebar.MenuSubItem>
											{/each}
										</Sidebar.MenuSub>
									{/if}
								</div>
							{/snippet}
						</ReorderList>
					</div>
					{#if workspace?.can_connect}
						<p class="px-2 pt-4 pb-1.5 text-xs text-muted-foreground">
							{m.postmovo_sidebar_connect_more()}
						</p>
						<div class="flex flex-wrap items-center gap-1.5 px-2">
							{#each suggested as platform (platform)}
								<a
									href={resolveAppPath('/accounts')}
									class="flex size-7 items-center justify-center rounded-md border bg-background focus-visible:ring-2 focus-visible:ring-sidebar-ring focus-visible:outline-none [@media(pointer:coarse)]:size-11"
									aria-label={`${m.common_connect()} ${getPlatformName(platform)}`}
									onclick={openConnect}
								>
									<NetworkMark {platform} class="size-4" />
								</a>
							{/each}
							<a
								href={resolveAppPath('/accounts')}
								class="flex size-7 items-center justify-center rounded-md border bg-background text-muted-foreground hover:text-foreground focus-visible:ring-2 focus-visible:ring-sidebar-ring focus-visible:outline-none [@media(pointer:coarse)]:size-11"
								aria-label={m.postmovo_sidebar_more_channels()}
								title={m.postmovo_sidebar_more_channels()}
								onclick={openConnect}
							>
								<ThemeIcon role="add" class="size-4" />
							</a>
						</div>
					{/if}
				</Sidebar.Group>
			{/if}

			{#if adminAreas.length > 0}
				<div
					class="mt-4 rounded-lg border border-dashed px-1 py-1.5 group-data-[collapsible=icon]:hidden"
					data-testid="sidebar-admin-only"
				>
					<div class="px-2 pt-1 pb-1.5">
						<p class="text-xs font-semibold">{m.postmovo_admin_only()}</p>
						<p class="text-[11px] text-muted-foreground">{m.postmovo_admin_hidden()}</p>
					</div>
					<Sidebar.Menu class="gap-0.5">
						{#each adminAreas as area (area.id)}
							{@render areaLink(area, 'h-8 text-[13px]')}
						{/each}
						<Sidebar.MenuItem>
							<Sidebar.MenuButton
								class="h-8 text-[13px] [@media(pointer:coarse)]:h-11"
								onclick={closeOnPhone}
							>
								{#snippet child({ props })}
									<a {...props} href={resolveAppPath('/settings?tab=instance')}>
										<ThemeIcon role="security" class="size-4" />
										<span>{m.postmovo_admin_instance_settings()}</span>
									</a>
								{/snippet}
							</Sidebar.MenuButton>
						</Sidebar.MenuItem>
					</Sidebar.Menu>
				</div>
			{/if}
		</Sidebar.Content>

		<ChannelUsageCard />
	{/if}
	<Sidebar.Footer
		class="flex-row items-center gap-1 p-3 group-data-[collapsible=icon]:flex-col"
		data-testid="sidebar-workspace-footer"
	>
		<Sidebar.Menu class="min-w-0 flex-1">
			<Sidebar.MenuItem>
				<DropdownMenu.Root bind:open={footerMenuOpen}>
					<DropdownMenu.Trigger>
						{#snippet child({ props })}
							<Sidebar.MenuButton
								{...props}
								size="lg"
								class="data-[state=open]:bg-sidebar-accent"
								tooltipContent={workspaceName}
								aria-label={unreadNotifications > 0
									? `${m.sidebar_switch_workspace()}: ${workspaceName}. ${m.notifications_bell_label({ count: unreadNotifications })}`
									: `${m.sidebar_switch_workspace()}: ${workspaceName}`}
								data-testid="workspace-menu-trigger"
							>
								<span class="relative shrink-0">
									<Avatar.Root class="size-8 rounded-lg after:rounded-lg">
										{#if workspaceAvatar}<Avatar.Image src={workspaceAvatar} alt="" />{/if}
										<Avatar.Fallback
											class="rounded-lg bg-foreground text-xs font-bold text-background"
										>
											{initials}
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
								<div class="grid min-w-0 flex-1 text-start leading-tight">
									<span class="truncate text-sm font-semibold">{workspaceName}</span>
									<span
										class="truncate text-xs text-muted-foreground"
										data-testid="sidebar-plan-label">{footerLabel}</span
									>
								</div>
								<ThemeIcon role="chevron-down" class="ms-auto size-4 text-muted-foreground" />
							</Sidebar.MenuButton>
						{/snippet}
					</DropdownMenu.Trigger>
					<DropdownMenu.Content class="w-72 p-1.5" side="top" align="start" sideOffset={6}>
						<AccountMenu
							onNavigate={() => {
								footerMenuOpen = false;
								sidebar.setOpenMobile(false);
							}}
							onCreateWorkspace={() => {
								footerMenuOpen = false;
								sidebar.setOpenMobile(false);
								createWorkspaceOpen = true;
							}}
						/>
					</DropdownMenu.Content>
				</DropdownMenu.Root>
			</Sidebar.MenuItem>
		</Sidebar.Menu>
	</Sidebar.Footer>
	<Sidebar.Rail />
</Sidebar.Root>

<CreateWorkspaceDialog bind:open={createWorkspaceOpen} />
<!-- Settings pages open the plans too, so the dialog lives outside the navigation. -->
<PlanDialog />
{#if ConnectDialog}
	<ConnectDialog bind:open={connectOpen} onConnected={() => ui.refreshWorkspaceSetup()} />
{/if}
