<script lang="ts">
	// The person's own API keys, and below them the clients they register so that
	// other people can sign in to their app.
	import { createQuery } from '@tanstack/svelte-query';
	import { apiTokensQueryOptions } from '@openpost/query-catalog';
	import { Badge } from '@openpost/ui/components/badge';
	import { Button } from '@openpost/ui/components/button';
	import { Skeleton } from '@openpost/ui/components/skeleton';
	import * as Toolbar from '@openpost/ui/components/toolbar';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import DestructiveConfirmDialog from '#lib/components/destructive-confirm-dialog.svelte';
	import EmptyState from '#lib/components/empty-state.svelte';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import ListSearch from '#lib/components/list-search.svelte';
	import PageContainer from '#lib/components/page-container.svelte';
	import type { DestructiveActionOutcome } from '#lib/destructive-action-outcome.ts';
	import { toUserMessage } from '#lib/errors.ts';
	import { getLocaleTag } from '#lib/i18n.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { developerQueryAPI } from '#lib/query/developer.ts';
	import type { APITokenSummary } from '#lib/settings/settings-data.ts';
	import { auth } from '#lib/stores/auth.ts';
	import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
	import { planDialog } from '../billing/plan-dialog-state.svelte.ts';
	import type { MoreAction } from '../kit/actions.ts';
	import CellButton from '../kit/cell-button.svelte';
	import DataTable from '../kit/data-table.svelte';
	import PageNote from '../kit/page-note.svelte';
	import PickMenu from '../kit/pick-menu.svelte';
	import { openNewFromAddress } from '../kit/open-new.svelte.ts';
	import type { PickOption } from '../kit/options.ts';
	import { timeOf, type TableColumn } from '../kit/table.ts';
	import { followLinkWorkspace } from '../link-workspace.svelte.ts';
	import {
		apiUsageQueryOptions,
		memberKeysQueryOptions,
		revokeAPIToken,
		revokeMemberKey
	} from './api-access.ts';
	import AccessPanels from './access-panels.svelte';
	import AppClients from './app-clients.svelte';
	import {
		filterKeys,
		hasRoom,
		keyState,
		personalKeys,
		type KeyFilter,
		type ListedKey
	} from './api.ts';
	import KeyDetails from './key-details.svelte';
	import KeyDrawer from './key-drawer.svelte';
	import { keyScopes, scopeLabel } from './scopes.ts';

	followLinkWorkspace();

	const tokensQuery = createQuery(() => apiTokensQueryOptions(developerQueryAPI));
	const usageQuery = createQuery(() => apiUsageQueryOptions());
	const mine = $derived(personalKeys(tokensQuery.data ?? []));
	const workspaceId = $derived(workspaceCtx.currentWorkspace?.id ?? '');
	const isAdmin = $derived(workspaceCtx.currentWorkspace?.role === 'admin');
	const userId = $derived($auth.user?.id ?? '');
	/** An admin also sees which keys of other people reach this workspace. */
	let whose = $state<'mine' | 'team'>('mine');
	const team = $derived(isAdmin && whose === 'team');
	const teamQuery = createQuery(() => memberKeysQueryOptions(workspaceId, team));
	const listQuery = $derived(team ? teamQuery : tokensQuery);
	const keys = $derived<ListedKey[]>(team ? (teamQuery.data ?? []) : mine);
	const limit = $derived(usageQuery.data?.api_keys);
	const working = $derived(mine.filter((key) => key.status === 'active').length);
	const room = $derived(hasRoom(working, limit));

	const filter = $state<KeyFilter>({ search: '', status: '', scope: '' });
	const shown = $derived(filterKeys(keys, filter));
	const statusOptions: PickOption<KeyFilter['status']>[] = [
		{ value: '', label: m.postmovo_api_active_and_expired() },
		{ value: 'active', label: m.workflows_active() },
		{ value: 'expired', label: m.settings_token_status_expired() },
		{ value: 'revoked', label: m.postmovo_api_revoked() }
	];
	const whoseOptions: PickOption<typeof whose>[] = [
		{ value: 'mine', label: m.postmovo_api_mine() },
		{ value: 'team', label: m.postmovo_api_team() }
	];
	const scopeOptions: PickOption[] = [
		{ value: '', label: m.postmovo_api_all_permissions() },
		...keyScopes.map((scope) => ({ value: scope.value, label: scope.label() }))
	];

	let keyLike = $state.raw<APITokenSummary>();
	function makeKey(like?: APITokenSummary) {
		keyLike = like;
		keyOpen = true;
	}
	let keyOpen = $state(false);
	openNewFromAddress(
		() => !tokensQuery.isPending && !usageQuery.isPending,
		() => {
			if (room) makeKey();
		}
	);
	let pending = $state.raw<ListedKey>();
	let confirmOpen = $state(false);
	function askToRevoke(key: ListedKey) {
		pending = key;
		confirmOpen = true;
	}
	const isMine = (key: ListedKey) => !key.user_id || key.user_id === userId;
	async function revoke(): Promise<DestructiveActionOutcome> {
		if (!pending) return { ok: false };
		try {
			if (isMine(pending)) await revokeAPIToken(pending.id);
			else await revokeMemberKey(workspaceId, pending.id);
			if (team) void teamQuery.refetch();
			// The drawer of its successor has nothing left to ask.
			if (keyLike?.id === pending.id) keyLike = undefined;
			return { ok: true };
		} catch (cause) {
			return { ok: false, message: toUserMessage(cause, m.postmovo_api_revoke_failed()) };
		}
	}

	const day = $derived(new Intl.DateTimeFormat(getLocaleTag(), { dateStyle: 'medium' }));
	const date = (value: string | null | undefined) => (value ? day.format(new Date(value)) : '');
	function workspaceName(id: string | undefined): string {
		if (!id) return m.common_all_workspaces();
		return workspaceCtx.workspaces.find((workspace) => workspace.id === id)?.name ?? id;
	}

	let opened = $state.raw<ListedKey>();
	let detailsOpen = $state(false);
	function show(key: ListedKey) {
		opened = key;
		detailsOpen = true;
	}
	function keyActions(key: ListedKey): MoreAction[] {
		const actions: MoreAction[] = [];
		if (isMine(key))
			actions.push({
				id: 'duplicate',
				label: m.common_duplicate(),
				icon: 'copy',
				reason: room ? undefined : m.postmovo_api_limit_reached(),
				run: () => {
					detailsOpen = false;
					makeKey(key);
				}
			});
		if (key.status !== 'revoked')
			actions.push({
				id: 'revoke',
				label: m.postmovo_api_revoke(),
				icon: 'delete',
				destructive: true,
				reason:
					isMine(key) || key.workspace_id
						? undefined
						: m.postmovo_api_theirs_everywhere({ name: key.owner_name ?? '' }),
				run: () => {
					detailsOpen = false;
					askToRevoke(key);
				}
			});
		return actions;
	}

	const columns = $derived<TableColumn<ListedKey>[]>([
		{ id: 'name', label: m.media_sort_name(), cell: nameCell, fill: true, by: (key) => key.name },
		...(team
			? [
					{
						id: 'member',
						label: m.postmovo_api_member(),
						cell: memberCell,
						by: (key: ListedKey) => key.owner_name ?? ''
					}
				]
			: []),
		{ id: 'key', label: m.postmovo_api_key(), cell: keyCell },
		{
			id: 'workspace',
			label: m.settings_workspace(),
			cell: workspaceCell,
			by: (key) => workspaceName(key.workspace_id)
		},
		{
			id: 'created',
			label: m.media_created(),
			cell: createdCell,
			by: (key) => timeOf(key.created_at)
		},
		{
			id: 'used',
			label: m.settings_last_used(),
			cell: usedCell,
			by: (key) => timeOf(key.last_used_at)
		},
		{
			id: 'expires',
			label: m.settings_expires(),
			cell: expiresCell,
			by: (key) => timeOf(key.expires_at)
		},
		{
			id: 'permission',
			label: m.postmovo_api_permission(),
			cell: permissionCell,
			by: (key) => scopeLabel(key.scope)
		},
		{ id: 'status', label: m.common_status(), cell: statusCell, by: (key) => key.status }
	]);
</script>

{#snippet nameCell(key: ListedKey)}
	<CellButton onclick={() => show(key)}>{key.name}</CellButton>
{/snippet}
{#snippet memberCell(key: ListedKey)}
	<span class="block max-w-40 truncate">{key.owner_name}</span>
{/snippet}
{#snippet keyCell(key: ListedKey)}
	<span class="font-mono text-muted-foreground">{key.token_prefix}…</span>
{/snippet}
{#snippet workspaceCell(key: ListedKey)}
	<span class="block max-w-40 truncate">{workspaceName(key.workspace_id)}</span>
{/snippet}
{#snippet createdCell(key: ListedKey)}{date(key.created_at)}{/snippet}
{#snippet usedCell(key: ListedKey)}{date(key.last_used_at) || m.postmovo_api_never_used()}{/snippet}
{#snippet expiresCell(key: ListedKey)}{date(key.expires_at) || m.settings_never()}{/snippet}
{#snippet permissionCell(key: ListedKey)}{scopeLabel(key.scope)}{/snippet}
{#snippet statusCell(key: ListedKey)}
	{@const state = keyState(key.status)}
	<Badge variant={state.tone}>{state.label}</Badge>
{/snippet}

<svelte:head>
	<title>{m.postmovo_apps_api()} - PostMovo</title>
</svelte:head>

<PageContainer
	title={m.postmovo_apps_api()}
	count={tokensQuery.data && mine.filter((key) => key.status !== 'revoked').length}
	themeIconRole="key"
	loading={tokensQuery.isPending}
	loadingLayout="list"
>
	<div data-slot="page-stack" data-testid="api-keys">
		<PageNote>
			{team ? m.postmovo_api_team_note() : m.postmovo_api_key_note()}
			{#if limit !== undefined && !team}
				<span data-testid="api-keys-count"
					>{m.postmovo_api_keys_limit({ used: working, limit })}</span
				>
			{/if}
		</PageNote>
		{#if !room}
			<InlineNotice tone="warning" message={m.postmovo_api_limit_reached()}>
				{#snippet actions()}
					<Button variant="outline" onclick={() => planDialog.show()}
						>{m.settings_instance_change_plan()}</Button
					>
				{/snippet}
			</InlineNotice>
		{/if}
		<Toolbar.Root>
			<Toolbar.Fill>
				<ListSearch
					label={m.postmovo_api_search_keys()}
					clearLabel={m.posts_clear_search()}
					bind:value={filter.search}
					onclear={() => (filter.search = '')}
				/>
			</Toolbar.Fill>
			{#if isAdmin}
				<PickMenu
					label={m.postmovo_api_whose()}
					value={whose}
					options={whoseOptions}
					onpick={(value) => (whose = value)}
					testId="api-keys-whose"
				/>
			{/if}
			<PickMenu
				label={m.common_status()}
				value={filter.status}
				options={statusOptions}
				onpick={(value) => (filter.status = value)}
				testId="api-keys-status"
			/>
			<PickMenu
				label={m.postmovo_api_permission()}
				value={filter.scope}
				options={scopeOptions}
				onpick={(value) => (filter.scope = value)}
				testId="api-keys-permission"
			/>
			<Button disabled={!room} onclick={() => makeKey()} data-testid="api-new-key">
				<ThemeIcon role="add" class="size-4" />{m.postmovo_home_create_key()}
			</Button>
		</Toolbar.Root>
		{#if listQuery.error && !listQuery.data}
			<InlineNotice
				tone="error"
				message={toUserMessage(listQuery.error, m.settings_tokens_load_failed())}
			>
				{#snippet actions()}
					<Button variant="outline" onclick={() => listQuery.refetch()}>{m.common_retry()}</Button>
				{/snippet}
			</InlineNotice>
		{:else if listQuery.isPending}
			<Skeleton class="h-40 w-full" />
		{:else if !keys.length}
			<EmptyState
				themeIconRole="key"
				title={team ? m.postmovo_api_team_none() : m.postmovo_api_keys_none()}
				description={team ? undefined : m.postmovo_api_keys_empty()}
				variant="muted"
				testid="api-keys-empty"
			/>
		{:else}
			<DataTable
				label={m.postmovo_apps_api()}
				rows={shown}
				{columns}
				rowId={(key) => key.id}
				rowName={(key) => key.name}
				onopen={show}
				actions={keyActions}
				empty={m.stock_media_empty()}
				rowTestId="api-key"
			/>
		{/if}
		<AppClients limit={usageQuery.data?.app_clients} />
		<AccessPanels />
	</div>
</PageContainer>

<KeyDrawer bind:open={keyOpen} like={keyLike} {workspaceId} onreplace={askToRevoke} />
{#if opened}
	<KeyDetails
		bind:open={detailsOpen}
		key={opened}
		workspace={workspaceName(opened.workspace_id)}
		time={date}
		choices={keyActions(opened)}
	/>
{/if}
<DestructiveConfirmDialog
	bind:open={confirmOpen}
	title={m.postmovo_api_revoke_title({ name: pending?.name ?? '' })}
	description={m.postmovo_api_revoke_body()}
	confirmLabel={m.postmovo_api_revoke()}
	onConfirm={revoke}
/>
