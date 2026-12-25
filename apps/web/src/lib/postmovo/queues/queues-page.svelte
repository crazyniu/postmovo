<script lang="ts">
	// Every account's queue: its posting times, its next free one, what waits
	// in it, and whether it runs. "Configure" opens the times of one account.
	import { createQuery } from '@tanstack/svelte-query';
	import { page } from '$app/state';
	import { workspaceAccountsQueryOptions } from '@openpost/query-catalog';
	import { Badge } from '@openpost/ui/components/badge';
	import { Button } from '@openpost/ui/components/button';
	import * as Toolbar from '@openpost/ui/components/toolbar';
	import type { SocialAccount } from '#lib/api/client.ts';
	import { resolveAppPath } from '#lib/app-path.ts';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import ListSearch from '#lib/components/list-search.svelte';
	import PageContainer from '#lib/components/page-container.svelte';
	import { toUserMessage } from '#lib/errors.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { queryAPI } from '#lib/query/api.ts';
	import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
	import { getPlatformName, socialAccountName } from '#lib/utils.ts';
	import ApiButton from '../api/api-button.svelte';
	import { channelGroupsQueryOptions } from '../channel-groups/api.ts';
	import { groupAccountIds } from '../channel-groups/groups.ts';
	import FirstChannel from '../channels/first-channel.svelte';
	import AccountLine from '../kit/account-line.svelte';
	import DataTable from '../kit/data-table.svelte';
	import type { PickOption } from '../kit/options.ts';
	import PickMenu from '../kit/pick-menu.svelte';
	import { timeOf, type TableColumn } from '../kit/table.ts';
	import { channelFreeSlotsQueryOptions } from '../publish/api.ts';
	import { createPostDates } from '../publish/post-dates.ts';
	import { channelQueueCountsQueryOptions, queuePausesQueryOptions } from '../shell.ts';
	import QueueDrawer from './queue-drawer.svelte';
	import QueueTimes from './queue-times.svelte';

	const workspace = $derived(workspaceCtx.currentWorkspace);
	const workspaceId = $derived(workspace?.id ?? '');
	const canEdit = $derived(workspace?.can_edit === true);
	const dates = $derived(createPostDates(workspaceCtx.settings.timezone || 'UTC'));

	const accountsQuery = createQuery(() => ({
		...workspaceAccountsQueryOptions(queryAPI, workspaceId),
		enabled: Boolean(workspaceId)
	}));
	const accounts = $derived(accountsQuery.data ?? []);
	const groupsQuery = createQuery(() => ({
		...channelGroupsQueryOptions(workspaceId),
		enabled: Boolean(workspaceId) && canEdit
	}));
	const groups = $derived(groupsQuery.data ?? []);
	const pauses = createQuery(() => queuePausesQueryOptions(workspaceId));
	const paused = $derived(new Set((pauses.data ?? []).map((pause) => pause.social_account_id)));
	const countsQuery = createQuery(() => ({
		...channelQueueCountsQueryOptions(workspaceId),
		enabled: Boolean(workspaceId)
	}));
	const counts = $derived(
		new Map((countsQuery.data ?? []).map((item) => [item.social_account_id, item.queued]))
	);

	// The two weeks ahead, from the hour that runs.
	const hour = 3_600_000;
	const from = Math.floor(Date.now() / hour) * hour;
	const slotsQuery = createQuery(() => ({
		...channelFreeSlotsQueryOptions(
			workspaceId,
			new Date(from).toISOString(),
			new Date(from + 14 * 24 * hour).toISOString()
		),
		enabled: Boolean(workspaceId) && canEdit
	}));
	const nextFree = $derived.by(() => {
		const next = new Map<string, string>();
		for (const { social_account_id: id, at } of slotsQuery.data ?? []) {
			const known = next.get(id);
			if (Date.parse(at) > Date.now() && (!known || at < known)) next.set(id, at);
		}
		return next;
	});

	let search = $state('');
	let group = $state('');
	let standing = $state<'' | 'active' | 'paused'>('');
	const shown = $derived.by(() => {
		const words = search.trim().toLowerCase();
		const picked = groups.find((item) => item.id === group);
		const members = picked && new Set(groupAccountIds(picked));
		return accounts.filter(
			(account) =>
				(!members || members.has(account.id)) &&
				(!standing || paused.has(account.id) === (standing === 'paused')) &&
				`${socialAccountName(account)} ${getPlatformName(account.platform)}`
					.toLowerCase()
					.includes(words)
		);
	});
	const groupOptions = $derived<PickOption[]>([
		{ value: '', label: m.postmovo_connections_all_groups() },
		...groups.map((item) => ({ value: item.id, label: item.name }))
	]);
	const stateOptions = [
		{ value: '', label: m.common_all() },
		{ value: 'active', label: m.workflows_active() },
		{ value: 'paused', label: m.postmovo_queue_paused_chip() }
	] satisfies PickOption<typeof standing>[];

	// The open account; a link from another page names it in the address.
	let openId = $state('');
	let drawerOpen = $state(false);
	const opened = $derived(accounts.find((account) => account.id === openId));
	let linkedId = '';
	$effect(() => {
		const id = page.url.searchParams.get('channel') ?? '';
		if (!id || id === linkedId || !accounts.some((account) => account.id === id)) return;
		linkedId = id;
		configureQueue(id);
	});
	function configureQueue(id: string) {
		openId = id;
		drawerOpen = true;
	}

	const waitingHref = (account: SocialAccount) =>
		resolveAppPath(`/publications?status=scheduled&channel=${encodeURIComponent(account.id)}`);
	const next = (account: SocialAccount) => dates.moment(nextFree.get(account.id)) || '–';
	const columns: TableColumn<SocialAccount>[] = $derived([
		{
			id: 'account',
			label: m.common_channel(),
			cell: accountCell,
			fill: true,
			by: socialAccountName
		},
		{ id: 'times', label: m.postmovo_queues_slots(), cell: times },
		...(canEdit
			? [
					{
						id: 'next',
						label: m.postmovo_queues_next(),
						text: next,
						by: (account: SocialAccount) => timeOf(nextFree.get(account.id))
					}
				]
			: []),
		{
			id: 'waiting',
			label: m.common_queued(),
			cell: waiting,
			by: (account) => counts.get(account.id) ?? 0
		},
		{
			id: 'status',
			label: m.common_status(),
			cell: status,
			by: (account) => Number(paused.has(account.id))
		},
		{ id: 'configure', label: '', cell: configure, end: true }
	]);
</script>

{#snippet accountCell(account: SocialAccount)}
	<AccountLine {account} />
{/snippet}
{#snippet times(account: SocialAccount)}<QueueTimes
		{workspaceId}
		accountId={account.id}
	/>{/snippet}
{#snippet waiting(account: SocialAccount)}
	{@const count = counts.get(account.id) ?? 0}
	{#if count}
		<a href={waitingHref(account)} class="tabular-nums underline-offset-4 hover:underline"
			>{count}</a
		>
	{:else}–{/if}
{/snippet}
{#snippet status(account: SocialAccount)}
	{#if paused.has(account.id)}
		<Badge variant="secondary">{m.postmovo_queue_paused_chip()}</Badge>
	{:else}
		<Badge variant="success">{m.workflows_active()}</Badge>
	{/if}
{/snippet}
{#snippet configure(account: SocialAccount)}
	<Button variant="outline" onclick={() => configureQueue(account.id)}
		>{m.postmovo_queues_configure()}</Button
	>
{/snippet}

<svelte:head>
	<title>{m.postmovo_queues()} - PostMovo</title>
</svelte:head>

<PageContainer
	title={m.postmovo_queues()}
	themeIconRole="time"
	loading={accountsQuery.isPending}
	loadingLayout="list"
>
	{#if accountsQuery.error && !accounts.length}
		<InlineNotice
			tone="error"
			message={toUserMessage(accountsQuery.error, m.postmovo_channels_load_failed())}
		/>
	{:else if !accounts.length}
		<FirstChannel text={m.postmovo_first_channel_publish()} />
	{:else}
		<div data-slot="page-stack">
			<Toolbar.Root>
				<Toolbar.Fill>
					<ListSearch
						label={m.common_search()}
						clearLabel={m.posts_clear_search()}
						bind:value={search}
						onclear={() => (search = '')}
					/>
				</Toolbar.Fill>
				{#if groups.length}
					<PickMenu
						label={m.postmovo_connections_groups()}
						value={group}
						options={groupOptions}
						onpick={(value) => (group = value)}
						testId="queues-group"
					/>
				{/if}
				<PickMenu
					label={m.common_status()}
					value={standing}
					options={stateOptions}
					onpick={(value) => (standing = value)}
					testId="queues-status"
				/>
				<ApiButton page="queues" />
			</Toolbar.Root>
			<DataTable
				label={m.postmovo_queues()}
				rows={shown}
				{columns}
				rowId={(account) => account.id}
				rowName={(account) => socialAccountName(account)}
				onopen={(account) => configureQueue(account.id)}
				empty={m.account_picker_no_matches()}
				testId="queues"
				rowTestId="queue"
			/>
			<p class="text-muted-foreground">{m.postmovo_queues_hint()}</p>
		</div>
	{/if}
</PageContainer>
{#if opened}
	<QueueDrawer bind:open={drawerOpen} {workspaceId} account={opened} />
{/if}
