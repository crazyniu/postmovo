<script lang="ts">
	// Every connected account: searched and filtered above, opened by a click.
	// Connecting, groups and an account's details open in drawers beside the list.
	import CellButton from '#lib/postmovo/kit/cell-button.svelte';
	import { createQuery } from '@tanstack/svelte-query';
	import { workspaceAccountsQueryOptions } from '@openpost/query-catalog';
	import { Button } from '@openpost/ui/components/button';
	import * as DropdownMenu from '@openpost/ui/components/dropdown-menu';
	import * as Toolbar from '@openpost/ui/components/toolbar';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { client, type SocialAccount } from '#lib/api/client.ts';
	import { resolveAppPath } from '#lib/app-path.ts';
	import DestructiveConfirmDialog from '#lib/components/destructive-confirm-dialog.svelte';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import ListSearch from '#lib/components/list-search.svelte';
	import PageContainer from '#lib/components/page-container.svelte';
	import type { DestructiveActionOutcome } from '#lib/destructive-action-outcome.ts';
	import { apiProblem, toUserMessage } from '#lib/errors.ts';
	import { commaList, getLocaleTag } from '#lib/i18n.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { invalidateAccountMutationDependencies } from '#lib/query/accounts.ts';
	import { queryAPI } from '#lib/query/api.ts';
	import { queryClient } from '#lib/query/client.ts';
	import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
	import { showToast } from '#lib/toast.ts';
	import { getPlatformName, socialAccountName } from '#lib/utils.ts';
	import { planDialog } from '../billing/plan-dialog-state.svelte.ts';
	import { createPlanStanding } from '../billing/plan-standing.svelte.ts';
	import AddToGroupDrawer from '../channel-groups/add-to-group-drawer.svelte';
	import { channelGroupsQueryOptions } from '../channel-groups/api.ts';
	import GroupDrawer from '../channel-groups/group-drawer.svelte';
	import { groupAccountIds } from '../channel-groups/groups.ts';
	import ConnectLinksDrawer from '../connect-link/connect-links-drawer.svelte';
	import { connectLinksQueryOptions, createConnectLink } from '../connect-link/links.ts';
	import { connectDialog } from '../channels/connect-dialog.svelte.ts';
	import ConnectHere from '../channels/connect-here.svelte';
	import ConnectionReturn from '../channels/connection-return.svelte';
	import FirstChannel from '../channels/first-channel.svelte';
	import QueuePauseConfirm from '../channels/queue-pause-confirm.svelte';
	import { resumeQueue } from '../channels/queue-pause.ts';
	import AccountLine from '../kit/account-line.svelte';
	import type { MoreAction } from '../kit/actions.ts';
	import { addressList, setAddress } from '../kit/address.ts';
	import { createAddressSearch } from '../kit/address-search.svelte.ts';
	import DataTable from '../kit/data-table.svelte';
	import FilterMenu from '../kit/filter-menu.svelte';
	import type { FilterGroup, PickOption } from '../kit/options.ts';
	import ListHeading from '../kit/list-heading.svelte';
	import PickMenu from '../kit/pick-menu.svelte';
	import SelectionBar from '../kit/selection-bar.svelte';
	import ShortId from '../kit/short-id.svelte';
	import type { TableOrder } from '../kit/sort-rows.ts';
	import { timeOf, type TableColumn } from '../kit/table.ts';
	import { followLinkWorkspace } from '../link-workspace.svelte.ts';
	import { channelQueueCountsQueryOptions, queuePausesQueryOptions } from '../shell.ts';
	import ConnectionDrawer from './connection-drawer.svelte';
	import ConnectionStatus from './connection-status.svelte';
	import {
		accountGroups,
		connectionStatus,
		filterConnections,
		type ConnectionFilter
	} from './connections.ts';
	import { networkType, networkTypeLabel, networkTypes } from './network-types.ts';

	followLinkWorkspace();
	const workspace = $derived(workspaceCtx.currentWorkspace);
	const workspaceId = $derived(workspace?.id ?? '');
	const canConnect = $derived(workspace?.can_connect === true);
	const canEdit = $derived(workspace?.can_edit === true);

	const accountsQuery = createQuery(() => ({
		...workspaceAccountsQueryOptions(queryAPI, workspaceId),
		enabled: Boolean(workspaceId)
	}));
	const groupsQuery = createQuery(() => ({
		...channelGroupsQueryOptions(workspaceId),
		enabled: Boolean(workspaceId) && canEdit
	}));
	const pauses = createQuery(() => ({
		...queuePausesQueryOptions(workspaceId),
		enabled: Boolean(workspaceId)
	}));
	const accounts = $derived(accountsQuery.data ?? []);
	const groups = $derived(groupsQuery.data ?? []);
	const paused = $derived(new Set((pauses.data ?? []).map((pause) => pause.social_account_id)));

	// The address keeps the search, the filters and the order.
	const search = createAddressSearch();
	const params = $derived(page.url.searchParams);
	const filter = $derived<ConnectionFilter>({
		search: search.words,
		group: params.get('group') ?? '',
		statuses: addressList('status'),
		types: addressList('type'),
		platforms: addressList('platform')
	});
	const narrowed = $derived(
		[search.words.trim(), filter.group, filter.statuses, filter.types, filter.platforms].some(
			(part) => part.length > 0
		)
	);
	const order = $derived.by((): TableOrder | undefined => {
		const kept = params.get('sort') ?? '';
		const down = kept.startsWith('-');
		return kept ? { id: down ? kept.slice(1) : kept, down } : undefined;
	});
	const setOrder = (next: TableOrder | undefined) =>
		void setAddress({ sort: next ? `${next.down ? '-' : ''}${next.id}` : '' });
	const shown = $derived(filterConnections(accounts, groups, paused, filter));
	let selected = $state<string[]>([]);
	const chosen = $derived(accounts.filter((account) => selected.includes(account.id)));

	// As before: a workspace on the plan without groups is shown the plans.
	const plan = createPlanStanding(() => workspaceId);
	const groupsLocked = $derived(plan.enabled && plan.plan === 'free');
	let groupOpen = $state(false);
	let groupStart = $state<string[]>([]);
	function newGroup(startWith: string[] = []) {
		if (groupsLocked) return planDialog.show();
		groupStart = startWith;
		groupOpen = true;
	}
	let adding = $state.raw<SocialAccount[]>([]);
	let addOpen = $state(false);
	function addToGroup(list: SocialAccount[]) {
		adding = list;
		addOpen = true;
	}

	// The open account; a link from a post or a page names it in the address.
	let openId = $state('');
	let detailsOpen = $state(false);
	const opened = $derived(accounts.find((account) => account.id === openId));
	let linkedId = '';
	$effect(() => {
		const id = page.url.searchParams.get('account_id') ?? '';
		if (!id || id === linkedId || !accounts.some((account) => account.id === id)) return;
		linkedId = id;
		openDetails(id);
	});
	function openDetails(id: string) {
		openId = id;
		detailsOpen = true;
	}

	let pausing = $state.raw<SocialAccount>();
	let pauseOpen = $state(false);
	let removing = $state.raw<SocialAccount[]>([]);
	let removeOpen = $state(false);
	function disconnect(list: SocialAccount[]) {
		removing = list;
		removeOpen = true;
	}

	// A sign-in shared with other accounts stays; otherwise disconnecting removes it.
	const sharesSignIn = (account: SocialAccount) => (account.grant_destination_count ?? 0) > 1;
	// Their planned posts stay, so the question says how many are left hanging.
	const queueCounts = createQuery(() => ({
		...channelQueueCountsQueryOptions(workspaceId),
		enabled: removeOpen && Boolean(workspaceId)
	}));
	const waitingPosts = $derived.by(() => {
		const count = (queueCounts.data ?? [])
			.filter((item) => removing.some(({ id }) => id === item.social_account_id))
			.reduce((sum, item) => sum + item.queued, 0);
		if (!count) return '';
		return count === 1
			? m.postmovo_connections_disconnect_posts_one()
			: m.postmovo_connections_disconnect_posts({ count });
	});
	const removal = $derived.by(() => {
		const [account] = removing;
		if (!account) return { title: '', body: '' };
		if (removing.length > 1)
			return {
				title: m.postmovo_connections_disconnect_many_title({ count: removing.length }),
				body: m.postmovo_connections_disconnect_many_body()
			};
		const name = socialAccountName(account);
		return {
			title: m.accounts_disconnect_destination_title({ account: name }),
			body: sharesSignIn(account)
				? m.accounts_disconnect_destination_body({
						count: account.grant_destination_count ?? 0,
						account: name
					})
				: m.accounts_remove_connection_body({
						account: name,
						platform: getPlatformName(account.platform)
					})
		};
	});

	async function disconnectAccount(account: SocialAccount) {
		const path = { params: { path: { account_id: account.id } } };
		if (sharesSignIn(account)) {
			const result = await client.DELETE('/accounts/{account_id}', path);
			// The last account of a shared sign-in takes the sign-in along.
			if (result.response.status !== 409) return result;
		}
		return client.DELETE('/accounts/{account_id}/grant', path);
	}

	async function confirmRemove(): Promise<DestructiveActionOutcome> {
		try {
			for (const account of removing) {
				const result = await disconnectAccount(account);
				if (result.error)
					return {
						ok: false,
						message: toUserMessage(apiProblem(result), m.accounts_disconnect_failed())
					};
				selected = selected.filter((id) => id !== account.id);
				if (openId === account.id) detailsOpen = false;
			}
		} finally {
			void invalidateAccountMutationDependencies(queryClient, workspaceId);
		}
		showToast(m.postmovo_integrations_disconnected(), 'success');
		return { ok: true };
	}

	const statusOf = (account: SocialAccount) => connectionStatus(account, paused);
	let linksOpen = $state(false);
	// Whoever owns a signed-out account can sign it in from a link, where its
	// network signs in on its own page.
	const links = createQuery(() => ({
		...connectLinksQueryOptions(workspaceId),
		enabled:
			canConnect && Boolean(workspaceId) && accounts.some((item) => statusOf(item) === 'reconnect')
	}));
	const reconnectsByLink = (account: SocialAccount) =>
		canConnect &&
		statusOf(account) === 'reconnect' &&
		links.data?.platforms?.includes(account.platform) === true;
	function rowActions(account: SocialAccount): MoreAction[] {
		const actions: MoreAction[] = [];
		if (canConnect)
			actions.push({
				id: 'reconnect',
				label:
					statusOf(account) === 'reconnect'
						? m.video_editor_gate_reconnect_cta()
						: m.postmovo_channel_refresh(),
				icon: 'refresh',
				run: () => connectDialog.reconnect(account)
			});
		if (reconnectsByLink(account))
			actions.push({
				id: 'reconnect-link',
				label: m.postmovo_connect_link_reconnect(),
				icon: 'copy',
				run: () => void createConnectLink(workspaceId, [account.platform])
			});
		if (canEdit)
			actions.push(
				paused.has(account.id)
					? {
							id: 'resume',
							label: m.video_editor_queue_resume(),
							icon: 'launch',
							run: () => void resumeQueue(workspaceId, account.id)
						}
					: {
							id: 'pause',
							label: m.video_editor_queue_pause(),
							icon: 'time',
							run: () => {
								pausing = account;
								pauseOpen = true;
							}
						}
			);
		actions.push({
			id: 'schedule',
			label: m.settings_posting_schedule(),
			icon: 'calendar',
			run: () => void goto(resolveAppPath(`/queues?channel=${encodeURIComponent(account.id)}`))
		});
		if (canEdit)
			actions.push(
				{
					id: 'group',
					label: m.postmovo_connections_add_to_group(),
					icon: 'layout',
					run: () => addToGroup([account])
				},
				{
					id: 'disconnect',
					label: m.settings_disconnect(),
					icon: 'unlink',
					destructive: true,
					run: () => disconnect([account])
				}
			);
		return actions;
	}

	const groupOptions = $derived<PickOption[]>([
		{ value: '', label: m.postmovo_connections_all_groups(), count: accounts.length },
		...groups.map((group) => ({
			value: group.id,
			label: group.name,
			count: groupAccountIds(group).length
		}))
	]);
	const platforms = $derived([...new Set(accounts.map((account) => account.platform))]);
	const countOf = (matches: (account: SocialAccount) => boolean) => accounts.filter(matches).length;
	const types = $derived(
		networkTypes.filter((type) => platforms.some((platform) => networkType(platform) === type))
	);
	const filterGroups = $derived<FilterGroup[]>([
		{
			id: 'status',
			label: m.common_status(),
			options: [
				{ value: 'connected', label: m.postmovo_tools_connected() },
				{ value: 'reconnect', label: m.postmovo_connections_needs_reconnect() },
				{ value: 'paused', label: m.postmovo_queue_paused_chip() }
			].map((option) => ({
				...option,
				count: countOf((account) => statusOf(account) === option.value)
			})),
			chosen: filter.statuses,
			onchange: (next) => void setAddress({ status: next })
		},
		{
			id: 'type',
			label: m.common_category(),
			options: types.map((type) => ({
				value: type,
				label: networkTypeLabel(type),
				count: countOf((account) => networkType(account.platform) === type)
			})),
			chosen: filter.types,
			onchange: (next) => void setAddress({ type: next })
		},
		{
			id: 'platform',
			label: m.analytics_export_group_platform(),
			options: platforms.map((platform) => ({
				value: platform,
				label: getPlatformName(platform),
				platform,
				count: countOf((account) => account.platform === platform)
			})),
			chosen: filter.platforms,
			onchange: (next) => void setAddress({ platform: next })
		}
	]);

	const groupNames = (account: SocialAccount) =>
		commaList(accountGroups(groups, account.id).map((group) => group.name));
	const columns: TableColumn<SocialAccount>[] = $derived([
		{
			id: 'account',
			label: m.common_channel(),
			cell: accountCell,
			fill: true,
			by: socialAccountName
		},
		...(canEdit
			? [{ id: 'groups', label: m.postmovo_connections_groups(), cell: groupsCell, by: groupNames }]
			: []),
		{ id: 'id', label: m.postmovo_connections_account_id(), cell: idCell },
		{ id: 'status', label: m.common_status(), cell: statusCell, by: statusOf },
		{
			id: 'connected',
			label: m.postmovo_tools_connected(),
			cell: connectedCell,
			by: (account) => timeOf(account.connected_at)
		}
	]);
	const day = (value: string) =>
		new Intl.DateTimeFormat(getLocaleTag(), { dateStyle: 'medium' }).format(new Date(value));
</script>

<svelte:head><title>{m.postmovo_nav_connections()} - PostMovo</title></svelte:head>

{#snippet accountCell(account: SocialAccount)}
	<CellButton class="block" onclick={() => openDetails(account.id)}>
		<AccountLine {account} />
	</CellButton>
{/snippet}
{#snippet groupsCell(account: SocialAccount)}
	<span class="block max-w-48 truncate">{groupNames(account) || '–'}</span>
{/snippet}
{#snippet idCell(account: SocialAccount)}<ShortId id={account.id} />{/snippet}
{#snippet statusCell(account: SocialAccount)}
	<span class="flex items-center gap-2">
		<ConnectionStatus status={statusOf(account)} />
		{#if canConnect && statusOf(account) === 'reconnect'}
			<Button variant="outline" onclick={() => connectDialog.reconnect(account)}
				>{m.video_editor_gate_reconnect_cta()}</Button
			>
		{/if}
	</span>
{/snippet}
{#snippet connectedCell(account: SocialAccount)}
	{account.connected_at ? day(account.connected_at) : '–'}
{/snippet}

<PageContainer
	title={m.postmovo_nav_connections()}
	themeIconRole="plugin"
	loading={accountsQuery.isPending}
	loadingLayout="list"
>
	<ConnectionReturn />
	{#if accountsQuery.error && !accounts.length}
		<InlineNotice
			tone="error"
			message={toUserMessage(accountsQuery.error, m.postmovo_channels_load_failed())}
		/>
	{:else if !accounts.length}
		<FirstChannel text={m.postmovo_first_channel_body()} />
	{:else}
		<div data-slot="page-stack">
			{#if chosen.length}
				<SelectionBar count={chosen.length} onclear={() => (selected = [])}>
					<Button variant="outline" onclick={() => addToGroup(chosen)}>
						<ThemeIcon role="layout" class="size-4" />{m.postmovo_connections_add_to_group()}
					</Button>
					<Button variant="outline" class="text-destructive" onclick={() => disconnect(chosen)}>
						<ThemeIcon role="unlink" class="size-4" />{m.settings_disconnect()}
					</Button>
				</SelectionBar>
			{:else}
				<Toolbar.Root>
					<Toolbar.Fill>
						<ListSearch
							label={m.common_search()}
							clearLabel={m.posts_clear_search()}
							bind:value={search.words}
							onclear={() => (search.words = '')}
						/>
					</Toolbar.Fill>
					{#if canEdit}
						<PickMenu
							icon="layout"
							heading={m.postmovo_connections_groups()}
							label={m.postmovo_groups_title()}
							value={filter.group}
							options={groupOptions}
							onpick={(value) => void setAddress({ group: value })}
							testId="connections-group"
						>
							{#snippet footer()}
								<DropdownMenu.Item onSelect={() => newGroup()}>
									<ThemeIcon role="add" class="size-4" />{m.postmovo_ideas_new_group()}
								</DropdownMenu.Item>
								<DropdownMenu.Item
									onSelect={() => void goto(resolveAppPath('/settings?tab=channel-groups'))}
								>
									<ThemeIcon role="settings" class="size-4" />{m.postmovo_groups_manage()}
								</DropdownMenu.Item>
							{/snippet}
						</PickMenu>
					{/if}
					<FilterMenu groups={filterGroups} testId="connections-filter" />
					{#if canEdit}
						<Button variant="outline" onclick={() => newGroup()}>
							<ThemeIcon role="add" class="size-4" />{m.postmovo_ideas_new_group()}
						</Button>
					{/if}
					{#if canConnect}
						<Button variant="outline" onclick={() => (linksOpen = true)}>
							<ThemeIcon role="link" class="size-4" />{m.postmovo_connect_links()}
						</Button>
						<Button onclick={() => connectDialog.show()}>
							<ThemeIcon role="add" class="size-4" />{m.postmovo_connections_new()}
						</Button>
					{/if}
				</Toolbar.Root>
			{/if}
			<DataTable
				label={m.postmovo_nav_connections()}
				rows={shown}
				{columns}
				rowId={(account) => account.id}
				rowName={(account) => socialAccountName(account)}
				selectable={canEdit}
				bind:selected
				bind:order={() => order, setOrder}
				onopen={(account) => openDetails(account.id)}
				actions={rowActions}
				muted={(account) => statusOf(account) === 'reconnect'}
				empty={m.account_picker_no_matches()}
				testId="connections"
				rowTestId="connection"
			/>
			{#if canConnect && !narrowed && !chosen.length}
				<section data-slot="page-stack" aria-labelledby="connect-networks-title">
					<ListHeading id="connect-networks-title" title={m.postmovo_connections_networks()} />
					<ConnectHere />
				</section>
			{/if}
		</div>
	{/if}
</PageContainer>

{#if opened}
	<ConnectionDrawer
		bind:open={detailsOpen}
		account={opened}
		groups={accountGroups(groups, opened.id)}
		needsReconnect={statusOf(opened) === 'reconnect'}
		actions={rowActions(opened)}
	/>
{/if}
{#if canConnect}<ConnectLinksDrawer bind:open={linksOpen} {workspaceId} />{/if}
<GroupDrawer bind:open={groupOpen} {workspaceId} {accounts} startWith={groupStart} />
<AddToGroupDrawer
	bind:open={addOpen}
	{workspaceId}
	accounts={adding}
	{groups}
	onnew={() => {
		addOpen = false;
		newGroup(adding.map((account) => account.id));
	}}
	onadded={() => (selected = [])}
/>
{#if pausing}
	<QueuePauseConfirm
		bind:open={pauseOpen}
		{workspaceId}
		channelId={pausing.id}
		channelName={socialAccountName(pausing)}
	/>
{/if}
<DestructiveConfirmDialog
	bind:open={removeOpen}
	title={removal.title}
	description={[removal.body, waitingPosts].filter(Boolean).join(' ')}
	confirmLabel={m.settings_disconnect()}
	onConfirm={confirmRemove}
/>
