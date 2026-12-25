<script lang="ts">
	// The sections of Settings. Members, API keys and Webhooks are pages of
	// their own.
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
		type SettingsAccess,
		type SettingsPanelID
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
	import { createSettingsAccess } from '#lib/postmovo/settings-access.svelte.ts';
	import { followLinkWorkspace } from '#lib/postmovo/link-workspace.svelte.ts';

	followLinkWorkspace();

	const settingsPanelLoaders = {
		profile: () => import('#lib/postmovo/account/profile-panel.svelte'),
		preferences: () => import('#lib/postmovo/preferences/preferences-panel.svelte'),
		notifications: () => import('#lib/components/notification-preferences.svelte'),
		security: () => import('#lib/postmovo/account/security-panel.svelte'),
		integrations: () => import('#lib/postmovo/integrations/integrations-panel.svelte'),
		refer: () => import('#lib/postmovo/referral/referral-panel.svelte'),
		general: () => import('#lib/postmovo/settings/general-panel.svelte'),
		'channel-groups': () => import('#lib/postmovo/channel-groups/channel-groups-panel.svelte'),
		tags: () => import('#lib/postmovo/tags/tags-panel.svelte'),
		'saved-replies': () => import('#lib/postmovo/replies/saved-replies-panel.svelte'),
		snippets: () => import('#lib/postmovo/snippets/snippets-panel.svelte'),
		plans: () => import('#lib/postmovo/billing/billing-panel.svelte')
	} satisfies Record<SettingsPanelID, () => Promise<object>>;

	type SettingsPanels = {
		[Key in keyof typeof settingsPanelLoaders]?: Awaited<
			ReturnType<(typeof settingsPanelLoaders)[Key]>
		>;
	};
	let panels = $state.raw<SettingsPanels>({});
	let panelFailure = $state<{ tab: SettingsPanelID; message: string } | null>(null);
	const pendingPanels = new Set<SettingsPanelID>();
	const authState = $derived($auth);
	// One access rule for this page and the Settings menu in the sidebar.
	const settingsAccessState = createSettingsAccess();
	const settingsAccess: SettingsAccess = $derived(settingsAccessState.current);
	const requestedTab = $derived(
		page.url.searchParams.get('tab') || page.url.hash.replace(/^#/, '') || null
	);
	const activeSettingsTab = $derived(normalizeSettingsTab(requestedTab, settingsAccess));
	// Phones have no Settings sidebar: /settings is the menu, and each page leads back to it.
	const phone = new MediaQuery('max-width: 767px', false);
	const menuShown = $derived(phone.current && !requestedTab);
	const panelError = $derived(panelFailure?.tab === activeSettingsTab ? panelFailure.message : '');

	$effect(() => {
		const tab = activeSettingsTab;
		if (menuShown) return;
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
	const workspaceSettingsRequired = $derived(activeSettingsTab === 'general');
	const settingsInitialLoadPlan = $derived(
		getSettingsInitialLoadPlan(activeSettingsTab, {
			userID: authState.user?.id ?? '',
			workspaceID: workspaceCtx.currentWorkspace?.id ?? '',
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
		>{menuShown
			? m.common_settings()
			: m.settings_section_page_title({ section: activeSettingsDestination.label })}</title
	>
</svelte:head>

{#snippet backToMenu()}
	<Button
		variant="ghost"
		size="icon"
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
	<div class="settings-page relative">
		<!-- Over the page's corner, so saving never moves what is being edited. -->
		<SaveIndicator
			saving={autosave.saving}
			saved={autosave.saved}
			savingLabel={m.common_saving()}
			savedLabel={m.image_editor_saved()}
			class="absolute end-3 top-3 z-10 h-8"
			testId="settings-autosave-status"
		/>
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
			leading={phone.current ? backToMenu : undefined}
		>
			<!-- Lists take the page's width, everything else Settings' column. -->
			<div data-slot={settingsLoadingVariant === 'list' ? 'page-stack' : 'setting-stack'}>
				{#if panelError}
					<InlineNotice tone="error" message={panelError}>
						{#snippet actions()}
							<Button variant="outline" onclick={() => window.location.reload()}
								>{m.common_refresh()}</Button
							>
						{/snippet}
					</InlineNotice>
				{:else if workspaceSettingsRequired && workspaceCtx.settingsError}
					<InlineNotice tone="error" message={m.settings_workspace_load_failed()}>
						{#snippet actions()}
							<Button variant="outline" onclick={() => void workspaceCtx.loadSettings()}>
								{m.common_retry()}</Button
							>
						{/snippet}
					</InlineNotice>
				{:else}
					{#if workspaceSettingsRequired && workspaceCtx.settingsBackgroundError}
						<InlineNotice tone="warning" message={m.settings_workspace_load_failed()}>
							{#snippet actions()}
								<Button variant="outline" onclick={() => void workspaceCtx.loadSettings()}>
									{m.common_retry()}
								</Button>
							{/snippet}
						</InlineNotice>
					{/if}

					{#if activeSettingsTab === 'profile'}
						{#if panels['profile']}
							{@const ProfilePanel = panels['profile'].default}
							<ProfilePanel />
						{/if}
					{:else if activeSettingsTab === 'preferences'}
						{#if panels['preferences']}
							{@const PreferencesPanel = panels['preferences'].default}
							<PreferencesPanel />
						{/if}
					{:else if activeSettingsTab === 'notifications'}
						{#if panels['notifications']}
							{@const NotificationsPanel = panels['notifications'].default}
							<NotificationsPanel
								workspaceID={workspaceCtx.currentWorkspace?.id ?? ''}
								workspaceName={workspaceCtx.currentWorkspace?.name ?? ''}
							/>
						{/if}
					{:else if activeSettingsTab === 'security'}
						{#if panels['security']}
							{@const SecurityPanel = panels['security'].default}
							<SecurityPanel />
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
					{:else if activeSettingsTab === 'general'}
						{#if panels['general']}
							{@const GeneralPanel = panels['general'].default}
							<GeneralPanel onDelete={() => (destructiveDialogOpen = true)} />
						{/if}
					{:else if activeSettingsTab === 'plans'}
						{#if panels['plans']}
							{@const PlansPanel = panels['plans'].default}
							<PlansPanel />
						{/if}
					{/if}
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
