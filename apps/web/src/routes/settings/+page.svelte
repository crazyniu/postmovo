<script lang="ts">
	import { appBranding } from '#lib/app-branding.svelte.ts';
	import { onDestroy } from 'svelte';
	import { get } from 'svelte/store';
	import { MediaQuery } from 'svelte/reactivity';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { resolve } from '$app/paths';
	import { resolveAppPath } from '#lib/app-path.ts';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import PageContainer from '#lib/components/page-container.svelte';
	import SettingsNavigation from '#lib/components/settings-navigation.svelte';
	import WorkspaceDeleteDialog from '#lib/components/workspace-delete-dialog.svelte';
	import { Button } from '@openpost/ui/components/button';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { m } from '#lib/paraglide/messages.js';
	import {
		getSettingsDestination,
		normalizeSettingsTab,
		settingsDestinationIcons,
		settingsTabRedirect,
		type SettingsAccess,
		type SettingsTabID
	} from '#lib/settings-navigation.ts';
	import {
		getSettingsInitialLoadPlan,
		provideSettingsInitialLoadBoundary
	} from '#lib/settings-initial-load.svelte.ts';
	import { auth } from '#lib/stores/auth.ts';
	import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
	import { showToast } from '#lib/toast.ts';
	import SaveIndicator from '#lib/components/save-indicator.svelte';
	import { SettingsAutosave, setSettingsAutosave } from '#lib/settings-autosave.svelte.ts';
	import { provideSettingsHeading } from '#lib/postmovo/settings/heading-slot.svelte.ts';
	import { createSettingsAccess } from '#lib/postmovo/settings-access.svelte.ts';

	const settingsPanelLoaders = {
		profile: () => import('#lib/components/settings/ProfileSettingsTab.svelte'),
		// PostMovo fork: Buffer's Preferences layout and settings.
		preferences: () => import('#lib/postmovo/preferences/preferences-panel.svelte'),
		notifications: () => import('#lib/components/notification-preferences.svelte'),
		security: () => import('#lib/components/settings/SecuritySettingsTab.svelte'),
		// PostMovo fork: Buffer's API page replaces the developer tab's token form.
		developer: () => import('#lib/postmovo/api/api-panel.svelte'),
		integrations: () => import('#lib/postmovo/integrations/integrations-panel.svelte'),
		refer: () => import('#lib/postmovo/referral/referral-panel.svelte'),
		apps: () => import('#lib/postmovo/apps/apps-panel.svelte'),
		general: () => import('#lib/components/settings/WorkspacePreferencesSettings.svelte'),
		appearance: () => import('#lib/components/themes/theme-appearance-settings.svelte'),
		accounts: () => import('#lib/components/account-management.svelte'),
		reposts: () => import('#lib/components/repost-automation-settings.svelte'),
		schedule: () => import('#lib/components/settings/ScheduleSettingsTab.svelte'),
		members: () => import('#lib/components/workspace-team-settings.svelte'),
		channels: () => import('#lib/postmovo/channels/channels-panel.svelte'),
		'channel-groups': () => import('#lib/postmovo/channel-groups/channel-groups-panel.svelte'),
		tags: () => import('#lib/postmovo/tags/tags-panel.svelte'),
		'saved-replies': () => import('#lib/postmovo/replies/saved-replies-panel.svelte'),
		snippets: () => import('#lib/postmovo/snippets/snippets-panel.svelte'),
		webhooks: () => import('#lib/postmovo/webhooks/webhooks-panel.svelte'),
		people: () => import('#lib/components/organization-people-settings.svelte'),
		branding: () => import('#lib/components/settings/OrganizationBrandingSettings.svelte'),
		plans: () => import('#lib/postmovo/billing/billing-panel.svelte'),
		plan: () => import('#lib/components/settings/BillingSettingsTab.svelte'),
		sso: () => import('#lib/components/organization-sso-settings.svelte'),
		audit: () => import('#lib/components/organization-audit-settings.svelte'),
		ownership: () => import('#lib/components/organization-ownership-settings.svelte'),
		instance: () => import('#lib/components/settings/InstanceSettingsTab.svelte'),
		configuration: () => import('#lib/components/instance-configuration.svelte'),
		'ai-prompts': () => import('#lib/components/instance-ai-prompts.svelte'),
		users: () => import('#lib/components/instance-admin-users.svelte'),
		'instance-audit': () => import('#lib/components/organization-audit-settings.svelte')
	} satisfies Record<SettingsTabID, () => Promise<object>>;

	type SettingsPanels = {
		[Key in keyof typeof settingsPanelLoaders]?: Awaited<
			ReturnType<(typeof settingsPanelLoaders)[Key]>
		>;
	};
	let panels = $state.raw<SettingsPanels>({});
	let panelFailure = $state<{ tab: SettingsTabID; message: string } | null>(null);
	const pendingPanels = new Set<SettingsTabID>();
	const authState = $derived($auth);
	// PostMovo fork: one access rule for this page and the Settings menu in the sidebar.
	const settingsAccessState = createSettingsAccess();
	const settingsAccess: SettingsAccess = $derived(settingsAccessState.current);
	const requestedTab = $derived(
		page.url.searchParams.get('tab') || page.url.hash.replace(/^#/, '') || null
	);
	const activeSettingsTab = $derived(normalizeSettingsTab(requestedTab, settingsAccess));
	// Phones have no Settings sidebar: /settings is the menu, and each page leads back to it.
	const phone = new MediaQuery('max-width: 767px', false);
	const menuShown = $derived(phone.current && !requestedTab);
	// Accounts and Reposts live outside Settings now; old links redirect.
	const activeTabRedirect = $derived(settingsTabRedirect(activeSettingsTab, page.url));
	$effect(() => {
		if (activeTabRedirect) void goto(resolveAppPath(activeTabRedirect), { replaceState: true });
	});
	const panelError = $derived(panelFailure?.tab === activeSettingsTab ? panelFailure.message : '');

	$effect(() => {
		const tab = activeSettingsTab;
		if (activeTabRedirect || menuShown) return;
		for (const entry of [tab]) {
			if (panels[entry] || pendingPanels.has(entry) || panelError) continue;
			pendingPanels.add(entry);
			void settingsPanelLoaders[entry]()
				.then((module) => {
					if (active) panels = { ...panels, [entry]: module };
				})
				.catch(() => {
					if (active) panelFailure = { tab, message: m.settings_panel_load_failed() };
				})
				.finally(() => {
					pendingPanels.delete(entry);
				});
		}
	});

	const autosave = setSettingsAutosave(new SettingsAutosave());
	// PostMovo fork: the open panel's introduction and main action sit in the title bar.
	const heading = provideSettingsHeading();

	let destructiveDialogOpen = $state(false);
	let workspaceDeletionRequestSequence = 0;
	let active = true;

	onDestroy(() => {
		autosave.dispose();
		active = false;
		workspaceDeletionRequestSequence += 1;
	});

	const activeSettingsDestination = $derived(getSettingsDestination(activeSettingsTab));
	const settingsLoadingVariant = $derived(activeSettingsDestination.loadingVariant);
	const workspaceSettingsRequired = $derived(
		activeSettingsTab === 'general' || activeSettingsTab === 'schedule'
	);
	const settingsInitialLoadPlan = $derived(
		getSettingsInitialLoadPlan(activeSettingsTab, {
			userID: authState.user?.id ?? '',
			workspaceID: workspaceCtx.currentWorkspace?.id ?? '',
			organizationID: workspaceCtx.currentWorkspace?.organization_id ?? '',
			preferredOrganizationID: page.url.searchParams.get('organization') ?? '',
			canEditQueue: workspaceCtx.currentWorkspace?.can_edit ?? false
		})
	);
	const settingsInitialLoad = provideSettingsInitialLoadBoundary(() => settingsInitialLoadPlan);
	const workspaceSettingsInitialLoading = $derived(
		workspaceSettingsRequired &&
			!workspaceCtx.settingsError &&
			(!workspaceCtx.currentWorkspace || workspaceCtx.settingsLoading)
	);
	const settingsLoading = $derived(
		!panelError &&
			(!panels[activeSettingsTab] || workspaceSettingsInitialLoading || settingsInitialLoad.loading)
	);

	$effect.pre(() => settingsInitialLoad.activate(settingsInitialLoadPlan));

	async function refreshMembershipBootstrap() {
		const actorID = authState.user?.id ?? '';
		const projection = auth.captureUserProjection(actorID);
		if (!projection) return;
		const bootstrap = await workspaceCtx.loadWorkspaces();
		if (authState.user?.id === actorID) auth.projectBootstrap(bootstrap, projection);
	}

	async function deleteCurrentWorkspace(
		workspaceID: string,
		confirmation: {
			confirmName: string;
			currentPassword: string;
			reauthGrant?: string;
		}
	) {
		const actorID = get(auth).user?.id ?? '';
		if (!actorID) return false;
		const requestSequence = ++workspaceDeletionRequestSequence;
		const isCurrentRequest = () =>
			active &&
			requestSequence === workspaceDeletionRequestSequence &&
			get(auth).user?.id === actorID;
		const projected = await workspaceCtx.deleteWorkspace(workspaceID, confirmation);
		if (!projected) return false;
		showToast(m.workspace_delete_success(), 'success');
		// Deleting the current workspace shrinks the workspace list, which flips the
		// layout's workspace access key and remounts this page through its onboarding
		// loading gate before this continuation resumes. The remount clears `active`,
		// so a remounted page that still shows the deleted workspace must navigate
		// home. A user who navigated elsewhere mid-flight is left alone.
		const showingDeletedWorkspace =
			page.url.pathname === resolveAppPath('/settings') &&
			page.url.searchParams.get('workspace') === workspaceID;
		if (!isCurrentRequest() && !showingDeletedWorkspace) return false;
		await goto(resolve('/'));
		return true;
	}
</script>

<svelte:head>
	<title
		>{appBranding.title(
			menuShown
				? m.common_settings()
				: m.settings_section_page_title({ section: activeSettingsDestination.label })
		)}</title
	>
</svelte:head>

{#snippet backToMenu()}
	<Button
		variant="ghost"
		size="icon-sm"
		class="-ms-2 -me-1"
		aria-label={m.common_settings()}
		href={resolveAppPath('/settings')}
	>
		<ThemeIcon role="arrow-left" class="size-5" />
	</Button>
{/snippet}

{#if menuShown}
	<PageContainer title={m.common_settings()} themeIconRole="settings">
		<SettingsNavigation access={settingsAccess} />
	</PageContainer>
{:else}
	<div class="settings-page">
		<PageContainer
			title={activeSettingsDestination.label}
			themeIconRole={settingsDestinationIcons[activeSettingsTab]}
			loading={settingsLoading}
			loadingMessage={workspaceSettingsInitialLoading
				? m.settings_loading_workspace()
				: m.common_loading()}
			loadingLayout="settings"
			loadingVariant={settingsLoadingVariant}
			loadingItems={8}
			mountWhileLoading
			headerActionLayout="inline"
			description={heading.parts?.meta ? undefined : heading.parts?.intro}
			meta={heading.parts?.meta}
			leading={phone.current ? backToMenu : undefined}
		>
			{#snippet actions()}
				<SaveIndicator
					saving={autosave.saving}
					saved={autosave.saved}
					savingLabel={m.common_saving()}
					savedLabel={m.image_editor_saved()}
					testId="settings-autosave-status"
				/>
				{@render heading.parts?.actions?.()}
			{/snippet}
			<div class="min-w-0 space-y-8">
				{#if panelError}
					<InlineNotice tone="error" message={panelError}>
						{#snippet actions()}
							<Button variant="outline" size="sm" onclick={() => window.location.reload()}
								>{m.common_refresh()}</Button
							>
						{/snippet}
					</InlineNotice>
				{:else if workspaceSettingsRequired && workspaceCtx.settingsError && activeSettingsTab !== 'audit'}
					<InlineNotice tone="error" message={m.settings_workspace_load_failed()}>
						{#snippet actions()}
							<Button variant="outline" size="sm" onclick={() => void workspaceCtx.loadSettings()}>
								{m.common_retry()}</Button
							>
						{/snippet}
					</InlineNotice>
				{:else}
					<div class="min-w-0 space-y-8">
						{#if workspaceSettingsRequired && workspaceCtx.settingsBackgroundError}
							<InlineNotice tone="warning" message={m.settings_workspace_load_failed()}>
								{#snippet actions()}
									<Button
										variant="outline"
										size="sm"
										onclick={() => void workspaceCtx.loadSettings()}
									>
										{m.common_retry()}
									</Button>
								{/snippet}
							</InlineNotice>
						{/if}

						<div class="min-w-0 space-y-6" data-postmovo-reading-width>
							{#if activeSettingsTab === 'profile'}
								{#if panels['profile']}
									{@const ProfileSettingsTab = panels['profile'].default}
									<ProfileSettingsTab />
								{/if}
							{:else if activeSettingsTab === 'preferences'}
								{#if panels['preferences']}
									{@const PreferencesSettingsTab = panels['preferences'].default}
									<PreferencesSettingsTab />
								{/if}
							{:else if activeSettingsTab === 'notifications'}
								{#if panels['notifications']}
									{@const NotificationPreferences = panels['notifications'].default}
									<NotificationPreferences
										workspaceID={workspaceCtx.currentWorkspace?.id ?? ''}
										workspaceName={workspaceCtx.currentWorkspace?.name ?? ''}
									/>
								{/if}
							{:else if activeSettingsTab === 'security'}
								{#if panels['security']}
									{@const SecuritySettingsTab = panels['security'].default}
									<SecuritySettingsTab />
								{/if}
							{:else if activeSettingsTab === 'developer'}
								{#if panels['developer']}
									{@const DeveloperSettingsTab = panels['developer'].default}
									<DeveloperSettingsTab />
								{/if}
							{:else if activeSettingsTab === 'channels'}
								{#if panels['channels']}
									{@const ChannelsPanel = panels['channels'].default}
									<ChannelsPanel />
								{/if}
							{:else if activeSettingsTab === 'channel-groups'}
								{#if panels['channel-groups']}
									{@const ChannelGroupsPanel = panels['channel-groups'].default}
									<ChannelGroupsPanel />
								{/if}
							{:else if activeSettingsTab === 'tags'}
								{#if panels['tags']}
									{@const TagsPanel = panels['tags'].default}
									<TagsPanel />
								{/if}
							{:else if activeSettingsTab === 'saved-replies'}
								{#if panels['saved-replies']}
									{@const SavedRepliesPanel = panels['saved-replies'].default}
									<SavedRepliesPanel />
								{/if}
							{:else if activeSettingsTab === 'snippets'}
								{#if panels['snippets']}
									{@const SnippetsPanel = panels['snippets'].default}
									<SnippetsPanel />
								{/if}
							{:else if activeSettingsTab === 'webhooks'}
								{#if panels['webhooks']}
									{@const WebhooksPanel = panels['webhooks'].default}
									<WebhooksPanel />
								{/if}
							{:else if activeSettingsTab === 'integrations'}
								{#if panels['integrations']}
									{@const IntegrationsPanel = panels['integrations'].default}
									<IntegrationsPanel />
								{/if}
							{:else if activeSettingsTab === 'refer'}
								{#if panels['refer']}
									{@const ReferralPanel = panels['refer'].default}
									<ReferralPanel />
								{/if}
							{:else if activeSettingsTab === 'apps'}
								{#if panels['apps']}
									{@const AppsPanel = panels['apps'].default}
									<AppsPanel />
								{/if}
							{:else if activeSettingsTab === 'general'}
								{#if panels['general']}
									{@const WorkspacePreferencesSettings = panels['general'].default}
									<WorkspacePreferencesSettings onDelete={() => (destructiveDialogOpen = true)} />
								{/if}
							{:else if activeSettingsTab === 'appearance'}
								{#if panels['appearance']}
									{@const ThemeAppearanceSettings = panels['appearance'].default}
									<ThemeAppearanceSettings />
								{/if}
							{:else if activeSettingsTab === 'schedule'}
								{#if panels['schedule']}
									{@const ScheduleSettingsTab = panels['schedule'].default}
									<ScheduleSettingsTab />
								{/if}
							{:else if activeSettingsTab === 'members'}
								{#if panels['members']}
									{@const WorkspaceTeamSettings = panels['members'].default}
									<WorkspaceTeamSettings
										workspaceID={workspaceCtx.currentWorkspace?.id ?? ''}
										organizationID={workspaceCtx.currentWorkspace?.organization_id ?? ''}
										currentUserID={authState.user?.id ?? ''}
										active
										onMembershipChanged={refreshMembershipBootstrap}
									/>
								{/if}
							{:else if activeSettingsTab === 'people'}
								{#if panels['people']}
									{@const OrganizationPeopleSettings = panels['people'].default}
									<OrganizationPeopleSettings
										organizationID={workspaceCtx.currentWorkspace?.organization_id ?? ''}
										currentUserID={authState.user?.id ?? ''}
										active
									/>
								{/if}
							{:else if activeSettingsTab === 'branding'}
								{#if panels['branding']}
									{@const OrganizationBrandingSettings = panels['branding'].default}
									<OrganizationBrandingSettings />
								{/if}
							{:else if activeSettingsTab === 'plans'}
								{#if panels['plans']}
									{@const PlansPanel = panels['plans'].default}
									<PlansPanel />
								{/if}
							{:else if activeSettingsTab === 'plan'}
								{#if panels['plan']}
									{@const BillingSettingsTab = panels['plan'].default}
									<BillingSettingsTab />
								{/if}
							{:else if activeSettingsTab === 'sso'}
								{#if panels['sso']}
									{@const OrganizationSSOSettings = panels['sso'].default}
									<OrganizationSSOSettings
										organizationID={workspaceCtx.currentWorkspace?.organization_id ?? ''}
										active
									/>
								{/if}
							{:else if activeSettingsTab === 'audit'}
								{#if panels['audit']}
									{@const OrganizationAuditSettings = panels['audit'].default}
									<OrganizationAuditSettings
										organizationID={workspaceCtx.currentWorkspace?.organization_id ?? ''}
										active
									/>
								{/if}
							{:else if activeSettingsTab === 'ownership'}
								{#if panels['ownership']}
									{@const OrganizationOwnershipSettings = panels['ownership'].default}
									<OrganizationOwnershipSettings
										preferredOrganizationID={page.url.searchParams.get('organization') ?? ''}
										currentUserID={authState.user?.id ?? ''}
										active
										onDeleted={() => goto(resolve('/'))}
									/>
								{/if}
							{:else if authState.user?.is_admin && activeSettingsTab === 'instance'}
								{#if panels['instance']}
									{@const InstanceSettingsTab = panels['instance'].default}
									<InstanceSettingsTab userID={authState.user?.id ?? ''} active />
								{/if}
							{:else if authState.user?.is_admin && activeSettingsTab === 'configuration'}
								{#if panels['configuration']}
									{@const InstanceConfiguration = panels['configuration'].default}
									<InstanceConfiguration active />
								{/if}
							{:else if authState.user?.is_admin && activeSettingsTab === 'ai-prompts'}
								{#if panels['ai-prompts']}
									{@const InstanceAIPrompts = panels['ai-prompts'].default}
									<InstanceAIPrompts active />
								{/if}
							{:else if authState.user?.is_admin && activeSettingsTab === 'users'}
								{#if panels['users']}
									{@const InstanceAdminUsers = panels['users'].default}
									<InstanceAdminUsers />
								{/if}
							{:else if authState.user?.is_admin && activeSettingsTab === 'instance-audit'}
								{#if panels['instance-audit']}
									{@const OrganizationAuditSettings = panels['instance-audit'].default}
									<OrganizationAuditSettings organizationID="" active instanceWide />
								{/if}
							{/if}
						</div>
					</div>
				{/if}
			</div>
		</PageContainer>
	</div>
{/if}

<WorkspaceDeleteDialog
	bind:open={destructiveDialogOpen}
	workspaceID={workspaceCtx.currentWorkspace?.id ?? ''}
	workspaceName={workspaceCtx.currentWorkspace?.name ?? ''}
	hasPassword={Boolean(authState.user?.password_usable)}
	onConfirm={deleteCurrentWorkspace}
/>
