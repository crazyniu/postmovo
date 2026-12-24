<script lang="ts">
	// Settings › Channel groups: named sets of channels that the composer picks
	// in one step.
	import { createQuery } from '@tanstack/svelte-query';
	import { workspaceAccountsQueryOptions } from '@openpost/query-catalog';
	import { destinationAccountLabel } from '#lib/components/account-presentation.ts';
	import SocialAccountAvatar from '#lib/components/social-account-avatar.svelte';
	import { m } from '#lib/paraglide/messages.js';
	import { queryAPI } from '#lib/query/api.ts';
	import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
	import { socialAccountName } from '#lib/utils.ts';
	import PaidFeatureNotice from '../billing/paid-feature-notice.svelte';
	import { planDialog } from '../billing/plan-dialog-state.svelte.ts';
	import { createPlanStanding } from '../billing/plan-standing.svelte.ts';
	import ListPanel from '../kit/list-panel.svelte';
	import type { TableColumn } from '../kit/table.ts';
	import { channelGroupsQueryOptions, deleteChannelGroup } from './api.ts';
	import GroupDrawer from './group-drawer.svelte';
	import { groupAccountIds, type ChannelGroup } from './groups.ts';

	const workspaceId = $derived(workspaceCtx.currentWorkspace?.id ?? '');
	const canEdit = $derived(workspaceCtx.currentWorkspace?.can_edit === true);
	const groups = createQuery(() => channelGroupsQueryOptions(workspaceId));
	const accountsQuery = createQuery(() => workspaceAccountsQueryOptions(queryAPI, workspaceId));
	const accounts = $derived(
		(accountsQuery.data ?? []).filter((account) => account.platform !== 'whatsapp')
	);
	const accountById = $derived(new Map(accounts.map((account) => [account.id, account])));
	const members = (group: ChannelGroup) =>
		groupAccountIds(group).flatMap((id) => accountById.get(id) ?? []);

	// Without a plan the groups there are stay, and new ones come with a plan.
	const plan = createPlanStanding(() => workspaceId);
	const paidOnly = $derived(plan.enabled && plan.plan === 'free');

	let drawerOpen = $state(false);
	let editing = $state.raw<ChannelGroup>();
	function edit(group?: ChannelGroup) {
		editing = group;
		drawerOpen = true;
	}
	function add() {
		if (paidOnly) planDialog.show();
		else edit();
	}

	const columns: TableColumn<ChannelGroup>[] = [
		{ id: 'name', label: m.media_sort_name(), cell: nameCell },
		{ id: 'channels', label: m.postmovo_sidebar_channels(), cell: channelsCell, fill: true }
	];
</script>

{#snippet nameCell(group: ChannelGroup)}
	<span class="block max-w-60 truncate font-medium">{group.name}</span>
{/snippet}
{#snippet channelsCell(group: ChannelGroup)}
	<span class="flex flex-wrap items-center gap-1.5">
		{#each members(group) as account (account.id)}
			<span title={destinationAccountLabel(account)}>
				<SocialAccountAvatar
					name={socialAccountName(account)}
					platform={account.platform}
					avatarUrl={account.account_avatar_url}
					size="sm"
				/>
			</span>
		{/each}
	</span>
{/snippet}

<ListPanel
	label={m.postmovo_groups_title()}
	note={m.postmovo_groups_intro()}
	icon="layout"
	rows={groups.data && !accountsQuery.isPending ? groups.data : undefined}
	failed={groups.error}
	loadFailed={m.postmovo_groups_load_failed()}
	onretry={() => void groups.refetch()}
	{columns}
	rowId={(group) => group.id}
	rowName={(group) => group.name}
	matches={(group, search) =>
		[group.name, ...members(group).map(socialAccountName)].some((text) =>
			text.toLowerCase().includes(search)
		)}
	newLabel={m.postmovo_ideas_new_group()}
	onnew={canEdit && accounts.length ? add : undefined}
	onedit={canEdit ? edit : undefined}
	onremove={(group) => deleteChannelGroup(workspaceId, group.id)}
	removeHint={m.postmovo_groups_delete_description()}
	removeFailed={m.postmovo_groups_save_failed()}
	emptyTitle={m.postmovo_groups_empty()}
	emptyHint={m.postmovo_groups_empty_hint()}
	testId="channel-groups"
>
	{#snippet notice()}
		{#if paidOnly}
			<PaidFeatureNotice
				title={m.postmovo_paid_groups_title()}
				body={m.postmovo_paid_groups_body()}
				trialAvailable={plan.trialAvailable}
				canManage={plan.canManage}
			/>
		{/if}
	{/snippet}
</ListPanel>

<GroupDrawer bind:open={drawerOpen} {workspaceId} {accounts} group={editing} />
