<script lang="ts">
	// PostMovo fork: Settings › Channel groups, Buffer's named sets of channels
	// that the composer picks in one step. They are upstream Social Sets; a
	// group's saved formats and settings stay with the channels that remain.
	import { createQuery } from '@tanstack/svelte-query';
	import { workspaceAccountsQueryOptions } from '@openpost/query-catalog';
	import { Button } from '@openpost/ui/components/button';
	import { Skeleton } from '@openpost/ui/components/skeleton';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { destinationAccountLabel } from '#lib/components/account-presentation.ts';
	import DestructiveConfirmDialog from '#lib/components/destructive-confirm-dialog.svelte';
	import EmptyState from '#lib/components/empty-state.svelte';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import SocialAccountAvatar from '#lib/components/social-account-avatar.svelte';
	import type { DestructiveActionOutcome } from '#lib/destructive-action-outcome.ts';
	import { toUserMessage } from '#lib/errors.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { queryAPI } from '#lib/query/api.ts';
	import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
	import PaidFeatureNotice from '../billing/paid-feature-notice.svelte';
	import { planDialog } from '../billing/plan-dialog-state.svelte.ts';
	import { createPlanStanding } from '../billing/plan-standing.svelte.ts';
	import { channelGroupsQueryOptions, deleteChannelGroup } from './api.ts';
	import GroupDrawer from './group-drawer.svelte';
	import { groupAccountIds, type ChannelGroup } from './groups.ts';
	import SettingsHeading from '../settings/settings-heading.svelte';
	import { socialAccountName } from '#lib/utils.ts';

	const workspaceId = $derived(workspaceCtx.currentWorkspace?.id ?? '');
	const canEdit = $derived(workspaceCtx.currentWorkspace?.can_edit === true);
	// As Buffer: the Free plan keeps the groups it has, and new ones come with
	// a paid plan or the trial.
	const plan = createPlanStanding(() => workspaceId);
	const paidOnly = $derived(plan.enabled && plan.plan === 'free');
	function newGroup() {
		if (paidOnly) planDialog.show();
		else openEditor();
	}
	const groups = createQuery(() => channelGroupsQueryOptions(workspaceId));
	const accountsQuery = createQuery(() => workspaceAccountsQueryOptions(queryAPI, workspaceId));
	const list = $derived(groups.data ?? []);
	const accounts = $derived(
		(accountsQuery.data ?? []).filter((account) => account.platform !== 'whatsapp')
	);
	const accountById = $derived(new Map(accounts.map((account) => [account.id, account])));

	let editorOpen = $state(false);
	let editing = $state.raw<ChannelGroup>();
	let deleting = $state.raw<ChannelGroup>();
	let deleteOpen = $state(false);

	function members(group: ChannelGroup) {
		return groupAccountIds(group).flatMap((id) => accountById.get(id) ?? []);
	}

	function openEditor(group?: ChannelGroup) {
		editing = group;
		editorOpen = true;
	}

	async function confirmDelete(): Promise<DestructiveActionOutcome> {
		const group = deleting;
		if (!group) return { ok: false };
		try {
			await deleteChannelGroup(workspaceId, group.id);
			return { ok: true };
		} catch (cause) {
			return { ok: false, message: toUserMessage(cause, m.postmovo_groups_save_failed()) };
		}
	}
</script>

{#if paidOnly}
	<PaidFeatureNotice
		title={m.postmovo_paid_groups_title()}
		body={m.postmovo_paid_groups_body()}
		trialAvailable={plan.trialAvailable}
		canManage={plan.canManage}
	/>
{/if}
<SettingsHeading intro={m.postmovo_groups_intro()}>
	{#snippet actions()}
		{#if canEdit && list.length && accounts.length}
			<Button variant="focal" onclick={newGroup}>
				<ThemeIcon role="add" class="size-4" />{m.postmovo_ideas_new_group()}
			</Button>
		{/if}
	{/snippet}
</SettingsHeading>

{#if groups.isPending || accountsQuery.isPending}
	<div class="grid gap-2">
		{#each [0, 1, 2] as row (row)}<Skeleton class="h-16 w-full" />{/each}
	</div>
{:else if groups.error}
	<InlineNotice
		tone="error"
		message={toUserMessage(groups.error, m.postmovo_groups_load_failed())}
	/>
{:else if !list.length}
	<EmptyState
		themeIconRole="layout"
		title={m.postmovo_groups_empty()}
		description={m.postmovo_groups_empty_hint()}
		actionLabel={canEdit && accounts.length ? m.postmovo_ideas_new_group() : undefined}
		onAction={newGroup}
		primary
	/>
{:else}
	<ul class="divide-y rounded-xl border" data-testid="channel-groups">
		{#each list as group (group.id)}
			{@const channels = members(group)}
			<li class="flex items-center gap-3 px-4 py-3">
				<div class="min-w-0 flex-1">
					<p class="font-medium break-words">{group.name}</p>
					<div class="mt-1.5 flex flex-wrap items-center gap-1.5">
						{#each channels as account (account.id)}
							<span title={destinationAccountLabel(account)}>
								<SocialAccountAvatar
									name={socialAccountName(account)}
									platform={account.platform}
									avatarUrl={account.account_avatar_url}
									size="sm"
								/>
							</span>
						{/each}
					</div>
				</div>
				{#if canEdit}
					<Button
						size="icon-sm"
						variant="ghost"
						class="[@media(pointer:coarse)]:size-11"
						aria-label={m.activity_edit_post({ title: group.name })}
						title={m.common_edit()}
						onclick={() => openEditor(group)}><ThemeIcon role="edit" class="size-4" /></Button
					>
					<Button
						size="icon-sm"
						variant="ghost"
						class="text-destructive [@media(pointer:coarse)]:size-11"
						aria-label={m.image_editor_public_delete_design({ title: group.name })}
						title={m.common_delete()}
						onclick={() => {
							deleting = group;
							deleteOpen = true;
						}}><ThemeIcon role="delete" class="size-4" /></Button
					>
				{/if}
			</li>
		{/each}
	</ul>
{/if}

<GroupDrawer bind:open={editorOpen} {workspaceId} {accounts} group={editing} />

<DestructiveConfirmDialog
	bind:open={deleteOpen}
	title={m.postmovo_tags_delete_title({ name: deleting?.name ?? '' })}
	description={m.postmovo_groups_delete_description()}
	confirmLabel={m.common_delete()}
	onConfirm={confirmDelete}
/>
