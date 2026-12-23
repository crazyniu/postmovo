<script lang="ts">
	import ReauthDeleteDialog, {
		type ReauthDeletePreviewSummary
	} from '#lib/components/reauth-delete-dialog.svelte';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import { client } from '#lib/api/client.ts';
	import { m } from '#lib/paraglide/messages.js';
	import type { components } from '#lib/api/types.js';

	type Preview = components['schemas']['OrganizationDeletionPreview'];
	type Blocker = components['schemas']['WorkspaceDeletionBlocker'];

	interface Props {
		open?: boolean;
		organizationID: string;
		organizationName: string;
		hasPassword: boolean;
		onConfirm: (
			organizationID: string,
			confirmation: {
				confirmName: string;
				currentPassword: string;
				reauthGrant?: string;
			}
		) => void | boolean | Promise<void | boolean>;
	}

	let {
		open = $bindable(false),
		organizationID,
		organizationName,
		hasPassword,
		onConfirm
	}: Props = $props();
	let deletionPreview = $state<Preview | null>(null);

	function blockerMessage(blocker: Blocker): string {
		switch (blocker.code) {
			case 'active_billing':
				return m.organization_delete_blocker_active_billing();
			case 'pending_ownership_transfer':
				return m.organization_delete_blocker_ownership_transfer();
			case 'pending_external_writes':
				return m.organization_delete_blocker_pending_external_writes();
			case 'pending_cleanup':
				return m.organization_delete_blocker_pending_cleanup();
			default:
				return blocker.message;
		}
	}

	function impactMessage(item: string): string {
		switch (item) {
			case 'organization_memberships':
				return m.organization_delete_access_organization_memberships();
			case 'workspace_memberships':
				return m.organization_delete_access_workspace_memberships();
			case 'organization_credentials':
				return m.organization_delete_access_credentials();
			case 'required_audit_evidence':
				return m.organization_delete_retained_audit();
			case 'required_billing_evidence':
				return m.organization_delete_retained_billing();
			case 'workspaces':
				return m.organization_delete_loss_workspaces();
			case 'content':
				return m.organization_delete_loss_content();
			case 'connected_accounts':
				return m.organization_delete_loss_accounts();
			case 'media':
				return m.organization_delete_loss_media();
			case 'settings':
				return m.organization_delete_loss_settings();
			default:
				return item;
		}
	}

	function billingStateLabel(state: string): string {
		return state === 'active'
			? m.settings_billing_status_active()
			: m.settings_billing_status_none();
	}

	async function loadOrganizationPreview(
		targetOrganizationID: string,
		isCurrent: () => boolean
	): Promise<ReauthDeletePreviewSummary> {
		deletionPreview = null;
		const previewResult = await client.GET('/organizations/{id}/deletion-preview', {
			params: { path: { id: targetOrganizationID } }
		});
		if (previewResult.error || !previewResult.data) {
			throw new Error(previewResult.error?.detail ?? m.organization_delete_preview_failed());
		}
		if (!isCurrent()) return { blockers: [], expectedConfirm: '' };
		deletionPreview = previewResult.data;
		return {
			blockers: (previewResult.data.blockers ?? []).map((blocker) => ({
				key: blocker.code,
				message: blockerMessage(blocker)
			})),
			expectedConfirm: previewResult.data.organization_name
		};
	}
</script>

<ReauthDeleteDialog
	bind:open
	entityID={organizationID}
	title={m.organization_delete_title()}
	description={m.organization_delete_dialog_description()}
	confirmInputID="organization-delete-name"
	confirmLabelFor={(name) => m.common_enter_exactly({ name: name || organizationName })}
	passwordInputID="organization-delete-password"
	{hasPassword}
	reauthAction="organization.delete"
	previewLoader={loadOrganizationPreview}
	blockerTitle={m.workspace_delete_blockers_title()}
	confirmButtonLabel={m.organization_delete_confirm()}
	fallbackPreviewError={m.organization_delete_preview_failed()}
	fallbackDeleteError={m.organization_delete_failed()}
	contentClass="max-h-[90dvh] overflow-y-auto sm:max-w-xl"
	onDelete={(payload) =>
		onConfirm(organizationID, {
			confirmName: payload.confirmText,
			currentPassword: payload.currentPassword,
			reauthGrant: payload.reauthGrant
		})}
>
	{#snippet preview()}
		{#if deletionPreview}
			<section class="rounded-md border p-3">
				<p class="text-sm font-medium">
					{m.organization_delete_workspaces_title()}
				</p>
				<ul class="mt-2 list-disc space-y-1 ps-5 text-sm text-muted-foreground">
					{#each deletionPreview.workspaces ?? [] as workspace (workspace.workspace_id)}<li>
							{workspace.workspace_name}
						</li>{/each}
				</ul>
			</section>
			<div class="grid gap-3 sm:grid-cols-2">
				<section class="rounded-md border p-3">
					<p class="text-sm font-medium">
						{m.organization_delete_state_title()}
					</p>
					<p class="mt-2 text-sm text-muted-foreground">
						{m.organization_delete_billing_state({
							state: billingStateLabel(deletionPreview.billing_state)
						})}
					</p>
					<ul class="mt-1 list-disc space-y-1 ps-5 text-sm text-muted-foreground">
						<li>
							{m.organization_delete_pending_provider_writes({
								count: deletionPreview.pending_work.pending_provider_writes ?? 0
							})}
						</li>
						<li>
							{m.organization_delete_pending_jobs({
								count: deletionPreview.pending_work.pending_jobs ?? 0
							})}
						</li>
						<li>
							{m.organization_delete_pending_cleanup_jobs({
								count: deletionPreview.pending_work.pending_cleanup_jobs ?? 0
							})}
						</li>
					</ul>
				</section>
				<section class="rounded-md border p-3">
					<p class="text-sm font-medium">
						{m.organization_delete_access_title()}
					</p>
					<ul class="mt-2 list-disc space-y-1 ps-5 text-sm text-muted-foreground">
						{#each deletionPreview.access_effects ?? [] as item (item)}<li>
								{impactMessage(item)}
							</li>{/each}
					</ul>
				</section>
				<section class="rounded-md border p-3">
					<p class="text-sm font-medium">
						{m.workspace_delete_removed_title()}
					</p>
					<ul class="mt-2 list-disc space-y-1 ps-5 text-sm text-muted-foreground">
						{#each deletionPreview.irreversible_loss ?? [] as item (item)}<li>
								{impactMessage(item)}
							</li>{/each}
					</ul>
				</section>
				<section class="rounded-md border p-3">
					<p class="text-sm font-medium">
						{m.workspace_delete_retained_title()}
					</p>
					<ul class="mt-2 list-disc space-y-1 ps-5 text-sm text-muted-foreground">
						{#each deletionPreview.retained ?? [] as item (item)}<li>
								{impactMessage(item)}
							</li>{/each}
					</ul>
				</section>
			</div>
			<InlineNotice tone="warning" message={m.organization_delete_no_recovery()} />
		{/if}
	{/snippet}
</ReauthDeleteDialog>
