<script lang="ts">
	// Settings › General: the workspace itself, for its admins to change.
	import { createQuery } from '@tanstack/svelte-query';
	import { workspaceDeletionPreviewQueryOptions } from '@openpost/query-catalog';
	import * as Avatar from '@openpost/ui/components/avatar';
	import { Button } from '@openpost/ui/components/button';
	import { Switch } from '@openpost/ui/components/switch';
	import { resolveAppPath } from '#lib/app-path.ts';
	import MediaPicker from '#lib/components/media-picker.svelte';
	import { toUserMessage } from '#lib/errors.ts';
	import { getAuthenticatedMediaURL } from '#lib/media-url.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { workspaceSettingsQueryAPI } from '#lib/query/workspace-settings.ts';
	import { getSettingsAutosave } from '#lib/settings-autosave.svelte.ts';
	import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
	import { showToast } from '#lib/toast.ts';
	import { workspaceInitials } from '../account/workspace-initials.ts';
	import { createPlanStanding } from '../billing/plan-standing.svelte.ts';
	import { hasTeam } from '../billing/plans.ts';
	import PageNote from '../kit/page-note.svelte';
	import SettingField from '../kit/setting-field.svelte';
	import SettingRow from '../kit/setting-row.svelte';
	import SettingSection from '../kit/setting-section.svelte';
	import ShortId from '../kit/short-id.svelte';
	import { settingsSectionShown } from '../settings-areas.ts';
	import { featureVisibilityQueryOptions } from '../shell.ts';

	let { onDelete }: { onDelete: () => void } = $props();

	const autosave = getSettingsAutosave();
	const workspace = $derived(workspaceCtx.currentWorkspace);
	const isAdmin = $derived(workspace?.role === 'admin');
	const saved = $derived(workspaceCtx.savedSettings);

	async function save(change: Parameters<typeof workspaceCtx.saveSettings>[0]) {
		await workspaceCtx.saveSettings(change);
		autosave?.markSaved();
	}
	let saving = $state(false);
	/** For a control that applies at once: it goes back when the server refuses. */
	async function apply(change: Parameters<typeof workspaceCtx.saveSettings>[0]) {
		if (saving) return;
		saving = true;
		try {
			await save(change);
		} catch (cause) {
			workspaceCtx.discardSettings();
			showToast(toUserMessage(cause, m.workspace_settings_save_failed()), 'error');
		} finally {
			saving = false;
		}
	}

	let pickerOpen = $state(false);
	function pick(mediaIDs: string[]): boolean {
		const [id] = mediaIDs;
		if (!id) return false;
		void apply({ avatar_url: `/media/${id}` });
		return true;
	}

	const featureVisibility = createQuery(() => featureVisibilityQueryOptions());
	const domainsShown = $derived(
		settingsSectionShown('link_domains', featureVisibility.data?.hidden ?? undefined)
	);

	const plan = createPlanStanding(() => workspace?.id ?? '');
	// Approval needs a plan with a team. A switch that is already on stays, so it can be turned off.
	const approvalShown = $derived(
		isAdmin &&
			((Boolean(workspace?.client_reviews_enabled) &&
				plan.loaded &&
				(!plan.enabled || hasTeam(plan.plan))) ||
				saved.require_client_review ||
				saved.approver_review_only)
	);

	const deletionQuery = createQuery(() => ({
		...workspaceDeletionPreviewQueryOptions(workspaceSettingsQueryAPI, workspace?.id ?? ''),
		enabled: isAdmin && Boolean(workspace?.id)
	}));
	const blockers = $derived(
		(isAdmin ? (deletionQuery.data?.blockers ?? []) : []).map((blocker) => {
			switch (blocker.code) {
				case 'final_workspace':
					return m.workspace_delete_blocker_final_workspace();
				case 'active_billing':
					return m.workspace_delete_blocker_active_billing();
				case 'pending_external_writes':
					return m.workspace_delete_blocker_pending_external_writes();
				default:
					return m.workspace_delete_blocker_pending_cleanup();
			}
		})
	);
</script>

{#if !isAdmin}<PageNote>{m.settings_workspace_admin_only()}</PageNote>{/if}

<SettingSection id="workspace-name" title={m.settings_workspace()}>
	<SettingRow label={m.common_image()} testId="workspace-picture">
		{#snippet lead()}
			<Avatar.Root class="size-10">
				{#if saved.avatar_url}
					<Avatar.Image
						src={getAuthenticatedMediaURL(saved.avatar_url)}
						alt=""
						class="object-cover"
					/>
				{/if}
				<Avatar.Fallback>{workspaceInitials(saved.name)}</Avatar.Fallback>
			</Avatar.Root>
		{/snippet}
		{#if isAdmin}
			{#if saved.avatar_url}
				<Button
					variant="ghost"
					class="text-destructive"
					disabled={saving}
					onclick={() => void apply({ avatar_url: '' })}>{m.common_remove()}</Button
				>
			{/if}
			<Button variant="outline" disabled={saving} onclick={() => (pickerOpen = true)}
				>{saved.avatar_url ? m.postmovo_schedule_change_zone() : m.common_upload()}</Button
			>
		{/if}
	</SettingRow>
	<SettingField
		id="workspace-name-input"
		label={m.media_sort_name()}
		value={saved.name}
		maxlength={100}
		disabled={!isAdmin}
		problem={(name) => (name.trim() ? '' : m.settings_workspace_name_required())}
		saveFailed={m.workspace_settings_save_failed()}
		onsave={(name) => save({ name: name.trim() })}
	/>
	{#if workspace}
		<SettingRow
			label={m.postmovo_settings_workspace_id()}
			description={m.postmovo_settings_workspace_id_hint()}
		>
			<ShortId id={workspace.id} />
		</SettingRow>
	{/if}
	{#if domainsShown}
		<SettingRow label={m.links_domains()}>
			<Button variant="outline" href={resolveAppPath('/analytics/links?domains')}
				>{m.links_manage()}</Button
			>
		</SettingRow>
	{/if}
</SettingSection>

{#if approvalShown}
	<SettingSection id="client-review" title={m.common_client_review()}>
		<SettingRow
			label={m.settings_require_client_review()}
			for="require-client-review"
			description={m.settings_require_client_review_description()}
			descriptionId="require-client-review-description"
		>
			<Switch
				id="require-client-review"
				disabled={saving}
				bind:checked={
					() => workspaceCtx.settings.require_client_review,
					(on) => {
						workspaceCtx.settings.require_client_review = on;
						void apply({ require_client_review: on });
					}
				}
				aria-describedby="require-client-review-description"
			/>
		</SettingRow>
		<SettingRow
			label={m.settings_approver_review_only()}
			for="approver-review-only"
			description={m.settings_approver_review_only_description()}
			descriptionId="approver-review-only-description"
		>
			<Switch
				id="approver-review-only"
				disabled={saving}
				bind:checked={
					() => workspaceCtx.settings.approver_review_only,
					(on) => {
						workspaceCtx.settings.approver_review_only = on;
						void apply({ approver_review_only: on });
					}
				}
				aria-describedby="approver-review-only-description"
			/>
		</SettingRow>
	</SettingSection>
{/if}

{#if isAdmin}
	<SettingSection
		id="workspace-danger"
		title={m.workspace_delete_confirm()}
		tone="danger"
		testId="workspace-danger"
	>
		<SettingRow label={m.workspace_delete_confirm()} description={m.workspace_delete_description()}>
			<Button
				variant="destructive"
				disabled={blockers.length > 0}
				aria-describedby={blockers.length ? 'workspace-delete-blockers' : undefined}
				onclick={onDelete}>{m.workspace_delete_confirm()}</Button
			>
			{#snippet below()}
				{#if blockers.length}
					<ul id="workspace-delete-blockers" class="text-muted-foreground">
						{#each blockers as blocker (blocker)}<li>{blocker}</li>{/each}
					</ul>
				{/if}
			{/snippet}
		</SettingRow>
	</SettingSection>
{/if}

{#if pickerOpen}
	<MediaPicker
		bind:open={pickerOpen}
		workspaceId={workspace?.id ?? ''}
		accept={['image/*']}
		maxSelection={1}
		multiple={false}
		initialMode="upload"
		autoConfirmUploads={true}
		title={m.settings_workspace_image_url()}
		onConfirm={pick}
	/>
{/if}
