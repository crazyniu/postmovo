<script lang="ts">
	// The person's own API keys, and below them the clients they register so that
	// other people can sign in to their app.
	import { createQuery } from '@tanstack/svelte-query';
	import { apiTokensQueryOptions } from '@openpost/query-catalog';
	import { Badge } from '@openpost/ui/components/badge';
	import { Button } from '@openpost/ui/components/button';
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
	import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
	import { planDialog } from '../billing/plan-dialog-state.svelte.ts';
	import DataTable from '../kit/data-table.svelte';
	import PageNote from '../kit/page-note.svelte';
	import PickMenu from '../kit/pick-menu.svelte';
	import { openNewFromAddress } from '../kit/open-new.svelte.ts';
	import type { PickOption } from '../kit/options.ts';
	import { timeOf, type TableColumn } from '../kit/table.ts';
	import { followLinkWorkspace } from '../link-workspace.svelte.ts';
	import { apiUsageQueryOptions, revokeAPIToken } from './api-access.ts';
	import AccessPanels from './access-panels.svelte';
	import ApiButton from './api-button.svelte';
	import AppClients from './app-clients.svelte';
	import { filterKeys, hasRoom, personalKeys, type KeyFilter } from './api.ts';
	import KeyDrawer from './key-drawer.svelte';
	import { keyScopes, scopeLabel } from './scopes.ts';

	followLinkWorkspace();

	const tokensQuery = createQuery(() => apiTokensQueryOptions(developerQueryAPI));
	const usageQuery = createQuery(() => apiUsageQueryOptions());
	const keys = $derived(personalKeys(tokensQuery.data ?? []));
	const limit = $derived(usageQuery.data?.api_keys);
	const working = $derived(keys.filter((key) => key.status === 'active').length);
	const room = $derived(hasRoom(working, limit));

	const filter = $state<KeyFilter>({ search: '', status: '', scope: '' });
	const shown = $derived(filterKeys(keys, filter));
	const statusOptions: PickOption<KeyFilter['status']>[] = [
		{ value: '', label: m.postmovo_api_active_and_expired() },
		{ value: 'active', label: m.workflows_active() },
		{ value: 'expired', label: m.settings_token_status_expired() }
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
	let pending = $state.raw<APITokenSummary>();
	let confirmOpen = $state(false);
	async function revoke(): Promise<DestructiveActionOutcome> {
		if (!pending) return { ok: false };
		try {
			await revokeAPIToken(pending.id);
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

	const columns: TableColumn<APITokenSummary>[] = [
		{ id: 'name', label: m.media_sort_name(), cell: nameCell, fill: true, by: (key) => key.name },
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
	];
</script>

{#snippet nameCell(key: APITokenSummary)}
	<span class="block truncate font-medium">{key.name}</span>
{/snippet}
{#snippet keyCell(key: APITokenSummary)}
	<span class="font-mono text-muted-foreground">{key.token_prefix}…</span>
{/snippet}
{#snippet workspaceCell(key: APITokenSummary)}
	<span class="block max-w-40 truncate">{workspaceName(key.workspace_id)}</span>
{/snippet}
{#snippet createdCell(key: APITokenSummary)}{date(key.created_at)}{/snippet}
{#snippet usedCell(key: APITokenSummary)}{date(key.last_used_at) ||
		m.postmovo_api_never_used()}{/snippet}
{#snippet expiresCell(key: APITokenSummary)}{date(key.expires_at) || m.settings_never()}{/snippet}
{#snippet permissionCell(key: APITokenSummary)}{scopeLabel(key.scope)}{/snippet}
{#snippet statusCell(key: APITokenSummary)}
	{#if key.status === 'active'}
		<Badge variant="success">{m.workflows_active()}</Badge>
	{:else}
		<Badge variant="warning">{m.settings_token_status_expired()}</Badge>
	{/if}
{/snippet}

<svelte:head>
	<title>{m.postmovo_apps_api()} - PostMovo</title>
</svelte:head>

<PageContainer
	title={m.postmovo_apps_api()}
	count={tokensQuery.data && keys.length}
	themeIconRole="key"
	loading={tokensQuery.isPending}
	loadingLayout="list"
>
	<div data-slot="page-stack" data-testid="api-keys">
		<PageNote>
			{m.postmovo_api_key_note()}
			{#if limit !== undefined}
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
			<ApiButton page="keys"><AccessPanels /></ApiButton>
			<Button disabled={!room} onclick={() => makeKey()} data-testid="api-new-key">
				<ThemeIcon role="add" class="size-4" />{m.postmovo_home_create_key()}
			</Button>
		</Toolbar.Root>
		{#if tokensQuery.error && !tokensQuery.data}
			<InlineNotice
				tone="error"
				message={toUserMessage(tokensQuery.error, m.settings_tokens_load_failed())}
			>
				{#snippet actions()}
					<Button variant="outline" onclick={() => tokensQuery.refetch()}>{m.common_retry()}</Button
					>
				{/snippet}
			</InlineNotice>
		{:else if !keys.length}
			<EmptyState
				themeIconRole="key"
				title={m.postmovo_api_keys_none()}
				description={m.postmovo_api_keys_empty()}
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
				actions={(key) => [
					{
						id: 'duplicate',
						label: m.common_duplicate(),
						icon: 'copy',
						reason: room ? undefined : m.postmovo_api_limit_reached(),
						run: () => makeKey(key)
					},
					{
						id: 'revoke',
						label: m.postmovo_api_revoke(),
						icon: 'delete',
						destructive: true,
						run: () => {
							pending = key;
							confirmOpen = true;
						}
					}
				]}
				empty={m.stock_media_empty()}
				rowTestId="api-key"
			/>
		{/if}
		<AppClients limit={usageQuery.data?.app_clients} />
	</div>
</PageContainer>

<KeyDrawer
	bind:open={keyOpen}
	like={keyLike}
	workspaceId={workspaceCtx.currentWorkspace?.id ?? ''}
/>
<DestructiveConfirmDialog
	bind:open={confirmOpen}
	title={m.postmovo_api_revoke_title({ name: pending?.name ?? '' })}
	description={m.postmovo_api_revoke_body()}
	confirmLabel={m.postmovo_api_revoke()}
	onConfirm={revoke}
/>
