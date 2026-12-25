<script lang="ts">
	// OAuth clients a developer registers so that other people can connect their
	// PostMovo accounts to the developer's app. The plan decides how many.
	import CellButton from '#lib/postmovo/kit/cell-button.svelte';
	import { createQuery } from '@tanstack/svelte-query';
	import { Button } from '@openpost/ui/components/button';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import DestructiveConfirmDialog from '#lib/components/destructive-confirm-dialog.svelte';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import type { DestructiveActionOutcome } from '#lib/destructive-action-outcome.ts';
	import { toUserMessage } from '#lib/errors.ts';
	import { getLocaleTag } from '#lib/i18n.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { planDialog } from '../billing/plan-dialog-state.svelte.ts';
	import type { MoreAction } from '../kit/actions.ts';
	import DataTable from '../kit/data-table.svelte';
	import ListHeading from '../kit/list-heading.svelte';
	import ShortId from '../kit/short-id.svelte';
	import { timeOf, type TableColumn } from '../kit/table.ts';
	import {
		appClientsQueryOptions,
		deleteAppClient,
		rotateAppClientSecret,
		type AppClient
	} from './api-access.ts';
	import { hasRoom } from './api.ts';
	import ClientDrawer, { type IssuedClient } from './client-drawer.svelte';

	let {
		limit
	}: {
		/** App clients the plan allows; absent when there is no limit. */
		limit?: number;
	} = $props();

	const query = createQuery(() => appClientsQueryOptions());
	const clients = $derived(query.data?.clients ?? []);
	const room = $derived(hasRoom(clients.length, limit));
	const day = $derived(new Intl.DateTimeFormat(getLocaleTag(), { dateStyle: 'medium' }));

	let drawerOpen = $state(false);
	let opened = $state.raw<AppClient>();
	let issued = $state.raw<IssuedClient>();
	function show(client?: AppClient, secret?: IssuedClient) {
		opened = client;
		issued = secret;
		drawerOpen = true;
	}

	let pending = $state.raw<{ client: AppClient; action: 'delete' | 'rotate' }>();
	let confirmOpen = $state(false);
	function ask(client: AppClient, action: 'delete' | 'rotate') {
		pending = { client, action };
		confirmOpen = true;
	}
	async function confirm(): Promise<DestructiveActionOutcome> {
		if (!pending) return { ok: false };
		const { client, action } = pending;
		try {
			if (action === 'delete') {
				await deleteAppClient(client.id);
				if (opened?.id === client.id) drawerOpen = false;
			} else {
				const secret = await rotateAppClientSecret(client.id);
				show(client, {
					title: m.postmovo_api_client_new_secret(),
					clientId: client.client_id,
					secret
				});
			}
			return { ok: true };
		} catch (cause) {
			return { ok: false, message: toUserMessage(cause, m.postmovo_api_client_action_failed()) };
		}
	}

	function clientActions(client: AppClient): MoreAction[] {
		const actions: MoreAction[] = [];
		if (client.client_type === 'confidential')
			actions.push({
				id: 'rotate',
				label: m.workflows_rotate_secret(),
				icon: 'refresh',
				run: () => ask(client, 'rotate')
			});
		actions.push({
			id: 'delete',
			label: m.common_delete(),
			icon: 'delete',
			destructive: true,
			run: () => ask(client, 'delete')
		});
		return actions;
	}

	const columns: TableColumn<AppClient>[] = [
		{
			id: 'name',
			label: m.media_sort_name(),
			cell: nameCell,
			fill: true,
			by: (client) => client.name
		},
		{ id: 'client', label: m.settings_sso_client_id(), cell: idCell },
		{ id: 'type', label: m.media_type(), cell: typeCell },
		{ id: 'permissions', label: m.postmovo_connections_permissions(), cell: scopesCell, end: true },
		{
			id: 'created',
			label: m.media_created(),
			cell: createdCell,
			by: (client) => timeOf(client.created_at)
		}
	];
</script>

{#snippet nameCell(client: AppClient)}
	<CellButton onclick={() => show(client)}>{client.name}</CellButton>
{/snippet}
{#snippet idCell(client: AppClient)}
	<ShortId id={client.client_id} label={m.settings_sso_client_id()} />
{/snippet}
{#snippet typeCell(client: AppClient)}
	{client.client_type === 'public' ? m.preview_public() : m.postmovo_api_client_type_confidential()}
{/snippet}
{#snippet scopesCell(client: AppClient)}{client.allowed_scopes?.length ?? 0}{/snippet}
{#snippet createdCell(client: AppClient)}{day.format(new Date(client.created_at))}{/snippet}

<ListHeading
	id="app-clients"
	title={m.postmovo_api_tab_clients()}
	description={m.postmovo_api_clients_body()}
>
	{#if query.isSuccess}
		<span class="flex shrink-0 items-center gap-2" data-testid="api-clients">
			{#if limit !== undefined}
				<span class="text-muted-foreground" data-testid="api-clients-count"
					>{m.postmovo_api_keys_limit({ used: clients.length, limit })}</span
				>
			{/if}
			{#if room}
				<Button variant="outline" onclick={() => show()} data-testid="api-new-client">
					<ThemeIcon role="add" class="size-4" />{m.postmovo_api_new_client()}
				</Button>
			{:else}
				<Button variant="outline" onclick={() => planDialog.show()}
					>{m.settings_instance_change_plan()}</Button
				>
			{/if}
		</span>
	{/if}
</ListHeading>
{#if query.error}
	<InlineNotice tone="error" message={toUserMessage(query.error, m.postmovo_api_clients_failed())}>
		{#snippet actions()}
			<Button variant="outline" onclick={() => query.refetch()}>{m.common_retry()}</Button>
		{/snippet}
	</InlineNotice>
{:else if clients.length}
	<DataTable
		label={m.postmovo_api_tab_clients()}
		rows={clients}
		{columns}
		rowId={(client) => client.id}
		rowName={(client) => client.name}
		onopen={(client) => show(client)}
		actions={clientActions}
		rowTestId="api-client"
	/>
{/if}

<ClientDrawer
	bind:open={drawerOpen}
	client={opened}
	bind:issued
	scopes={query.data?.scopes ?? []}
	actions={opened ? clientActions(opened) : []}
/>
<DestructiveConfirmDialog
	bind:open={confirmOpen}
	title={pending?.action === 'rotate'
		? m.postmovo_api_client_rotate_title({ name: pending.client.name })
		: m.postmovo_tags_delete_title({ name: pending?.client.name ?? '' })}
	description={pending?.action === 'rotate'
		? m.postmovo_api_client_rotate_body()
		: m.postmovo_api_client_delete_body()}
	confirmLabel={pending?.action === 'rotate' ? m.workflows_rotate_secret() : m.common_delete()}
	onConfirm={confirm}
/>
