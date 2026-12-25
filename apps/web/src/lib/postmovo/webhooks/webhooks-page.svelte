<script lang="ts">
	// The workspace's endpoints: signed post events go to each. What was sent to
	// them is in Logs.
	import CellButton from '#lib/postmovo/kit/cell-button.svelte';
	import { createQuery } from '@tanstack/svelte-query';
	import { Button } from '@openpost/ui/components/button';
	import * as Toolbar from '@openpost/ui/components/toolbar';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { goto } from '$app/navigation';
	import { resolveAppPath } from '#lib/app-path.ts';
	import DestructiveConfirmDialog from '#lib/components/destructive-confirm-dialog.svelte';
	import EmptyState from '#lib/components/empty-state.svelte';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import ListSearch from '#lib/components/list-search.svelte';
	import PageContainer from '#lib/components/page-container.svelte';
	import type { DestructiveActionOutcome } from '#lib/destructive-action-outcome.ts';
	import { toUserMessage } from '#lib/errors.ts';
	import { getLocaleTag } from '#lib/i18n.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { formatActivityTime } from '#lib/relative-time.ts';
	import { canOpenSettings } from '#lib/settings-navigation.ts';
	import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
	import { showToast } from '#lib/toast.ts';
	import type { MoreAction } from '../kit/actions.ts';
	import DataTable from '../kit/data-table.svelte';
	import { openNewFromAddress } from '../kit/open-new.svelte.ts';
	import { timeOf, type TableColumn } from '../kit/table.ts';
	import { followLinkWorkspace } from '../link-workspace.svelte.ts';
	import { createSettingsAccess } from '../settings-access.svelte.ts';
	import {
		deleteWebhook,
		renewWebhookSecret,
		testWebhook,
		updateWebhook,
		webhooksQueryOptions,
		type IssuedSecret,
		type ListedWebhook,
		type Webhook
	} from './api.ts';
	import { endpointHost } from './delivery.ts';
	import WebhookDrawer from './webhook-drawer.svelte';
	import WebhookStatus from './webhook-status.svelte';

	const link = followLinkWorkspace();
	const workspaceId = $derived(link.pending ? '' : (workspaceCtx.currentWorkspace?.id ?? ''));
	// Someone who can't change them has no Webhooks in the menu; the address leads home.
	const access = createSettingsAccess();
	const allowed = $derived(canOpenSettings('webhooks', access.current));
	$effect(() => {
		if (workspaceId && !allowed) void goto(resolveAppPath('/home'), { replaceState: true });
	});

	const query = createQuery(() => webhooksQueryOptions(allowed ? workspaceId : ''));
	const webhooks = $derived(query.data?.webhooks ?? []);
	const events = $derived(query.data?.events ?? []);
	let search = $state('');
	const shown = $derived(
		webhooks.filter((webhook) =>
			`${webhook.name} ${webhook.url}`
				.toLocaleLowerCase()
				.includes(search.trim().toLocaleLowerCase())
		)
	);

	let drawerOpen = $state(false);
	let openId = $state('');
	const opened = $derived(webhooks.find((webhook) => webhook.id === openId));
	let issued = $state.raw<IssuedSecret>();
	function show(webhook?: Webhook) {
		issued = undefined;
		openId = webhook?.id ?? '';
		drawerOpen = true;
	}
	openNewFromAddress(() => Boolean(query.data), show);

	let deleting = $state.raw<Webhook>();
	let deleteOpen = $state(false);
	async function confirmDelete(): Promise<DestructiveActionOutcome> {
		if (!deleting) return { ok: false };
		try {
			await deleteWebhook(workspaceId, deleting.id);
			if (openId === deleting.id) drawerOpen = false;
			return { ok: true };
		} catch (cause) {
			return { ok: false, message: toUserMessage(cause, m.postmovo_webhooks_save_failed()) };
		}
	}
	async function setEnabled(webhook: Webhook, enabled: boolean) {
		try {
			await updateWebhook(workspaceId, webhook.id, { enabled });
		} catch (cause) {
			showToast(toUserMessage(cause, m.postmovo_webhooks_save_failed()), 'error');
		}
	}

	function viewLogs(webhook: Webhook) {
		void goto(resolveAppPath(`/logs?webhook=${encodeURIComponent(webhook.id)}`));
	}

	// The endpoint has fifteen seconds to answer; one test at a time.
	let testing = $state(false);
	async function sendTest(webhook: Webhook) {
		if (testing) return;
		testing = true;
		const id = `webhook-test-${webhook.id}`;
		const logs = {
			actionLabel: m.postmovo_webhooks_view_logs(),
			onAction: () => viewLogs(webhook)
		};
		showToast(m.postmovo_webhooks_testing(), 'neutral', { id, duration: Infinity });
		try {
			const answer = await testWebhook(workspaceId, webhook.id);
			const status = answer?.response_status;
			if (answer?.status === 'delivered' && status)
				showToast(m.postmovo_webhooks_test_arrived({ status }), 'success', { id, duration: 6000 });
			else
				showToast(
					status
						? m.postmovo_webhooks_test_refused({ status })
						: m.postmovo_webhooks_test_unanswered(),
					'error',
					{ id, duration: 10_000, ...logs }
				);
		} catch (cause) {
			showToast(toUserMessage(cause, m.postmovo_webhooks_test_failed()), 'error', {
				id,
				duration: 10_000
			});
		} finally {
			testing = false;
		}
	}

	let renewing = $state.raw<Webhook>();
	let renewOpen = $state(false);
	async function confirmRenew(): Promise<DestructiveActionOutcome> {
		if (!renewing) return { ok: false };
		const made = await renewWebhookSecret(workspaceId, renewing.id);
		show(renewing);
		issued = made;
		return { ok: true };
	}

	function webhookActions(webhook: Webhook): MoreAction[] {
		return [
			{
				id: 'test',
				label: m.postmovo_webhooks_test(),
				icon: 'send',
				reason: webhook.enabled ? undefined : m.postmovo_webhooks_test_paused(),
				run: () => void sendTest(webhook)
			},
			{
				id: 'logs',
				label: m.postmovo_webhooks_view_logs(),
				icon: 'history',
				run: () => viewLogs(webhook)
			},
			{
				id: 'secret',
				label: m.postmovo_webhooks_secret_new(),
				icon: 'key',
				run: () => {
					renewing = webhook;
					renewOpen = true;
				}
			},
			webhook.enabled
				? {
						id: 'pause',
						label: m.video_editor_pause(),
						icon: 'time',
						run: () => void setEnabled(webhook, false)
					}
				: {
						id: 'resume',
						label: m.ideate_resume(),
						icon: 'launch',
						run: () => void setEnabled(webhook, true)
					},
			{
				id: 'delete',
				label: m.common_delete(),
				icon: 'delete',
				destructive: true,
				run: () => {
					deleting = webhook;
					deleteOpen = true;
				}
			}
		];
	}

	const stopped = $derived(webhooks.filter((webhook) => webhook.paused_at));

	const percent = new Intl.NumberFormat(getLocaleTag(), {
		style: 'percent',
		maximumFractionDigits: 1
	});
	const sentLately = (webhook: ListedWebhook) => webhook.delivered_7d + webhook.failed_7d;
	const arrivedPart = (webhook: ListedWebhook) =>
		sentLately(webhook) ? webhook.delivered_7d / sentLately(webhook) : undefined;

	const columns: TableColumn<ListedWebhook>[] = [
		{
			id: 'url',
			label: m.postmovo_webhooks_endpoint(),
			cell: urlCell,
			fill: true,
			by: (webhook) => webhook.name || webhook.url
		},
		{
			id: 'events',
			label: m.postmovo_webhooks_events(),
			cell: eventsCell,
			by: (webhook) => webhook.events?.length ?? 0
		},
		{
			id: 'last',
			label: m.postmovo_webhooks_last(),
			cell: lastCell,
			by: (webhook) => timeOf(webhook.last_delivery_at)
		},
		{
			id: 'health',
			label: m.postmovo_logs_last_week(),
			cell: healthCell,
			end: true,
			by: arrivedPart
		},
		{ id: 'status', label: m.common_status(), cell: statusCell }
	];
	function eventCount(webhook: Webhook): string {
		const count = webhook.events?.length ?? 0;
		return count >= events.length ? m.postmovo_webhooks_all_events() : `${count}/${events.length}`;
	}
</script>

{#snippet urlCell(webhook: Webhook)}
	<CellButton title={webhook.url} onclick={() => show(webhook)}
		>{webhook.name || webhook.url}</CellButton
	>
	{#if webhook.name}
		<span class="block truncate text-muted-foreground">{webhook.url}</span>
	{/if}
{/snippet}
{#snippet eventsCell(webhook: Webhook)}
	<span class="tabular-nums" title={(webhook.events ?? []).join(', ')}>{eventCount(webhook)}</span>
{/snippet}
{#snippet lastCell(webhook: Webhook)}{formatActivityTime(webhook.last_delivery_at) || '–'}{/snippet}
{#snippet healthCell(webhook: ListedWebhook)}
	{@const part = arrivedPart(webhook)}
	{#if part === undefined}–{:else}
		<span
			class={webhook.failed_7d ? 'text-destructive' : undefined}
			title={m.postmovo_webhooks_health({
				delivered: webhook.delivered_7d,
				failed: webhook.failed_7d
			})}>{percent.format(part)}</span
		>
	{/if}
{/snippet}
{#snippet statusCell(webhook: Webhook)}<WebhookStatus {webhook} />{/snippet}

<svelte:head>
	<title>{m.postmovo_settings_webhooks()} - PostMovo</title>
</svelte:head>

{#if allowed}
	<PageContainer
		title={m.postmovo_settings_webhooks()}
		count={query.data && webhooks.length}
		themeIconRole="swap"
		loading={query.isPending}
		loadingLayout="list"
	>
		{#if query.error && !query.data}
			<InlineNotice
				tone="error"
				message={toUserMessage(query.error, m.postmovo_webhooks_load_failed())}
			>
				{#snippet actions()}
					<Button variant="outline" onclick={() => query.refetch()}>{m.common_retry()}</Button>
				{/snippet}
			</InlineNotice>
		{:else if !webhooks.length}
			<EmptyState
				themeIconRole="swap"
				title={m.postmovo_webhooks_empty_title()}
				description={m.postmovo_webhooks_empty()}
				actionLabel={m.postmovo_webhooks_add()}
				onAction={() => show()}
				variant="muted"
				size="lg"
				primary
				testid="webhooks-empty"
				actionTestid="webhooks-add"
			/>
		{:else}
			<div data-slot="page-stack">
				{#each stopped as webhook (webhook.id)}
					<InlineNotice
						tone="error"
						message={m.postmovo_notice_webhook_paused_body({
							host: webhook.name || endpointHost(webhook.url)
						})}
					>
						{#snippet actions()}
							<Button variant="outline" onclick={() => viewLogs(webhook)}
								>{m.postmovo_webhooks_view_logs()}</Button
							>
							<Button variant="outline" onclick={() => void setEnabled(webhook, true)}
								>{m.ideate_resume()}</Button
							>
						{/snippet}
					</InlineNotice>
				{/each}
				<Toolbar.Root>
					<Toolbar.Fill>
						<ListSearch
							label={m.common_search()}
							clearLabel={m.posts_clear_search()}
							bind:value={search}
							onclear={() => (search = '')}
						/>
					</Toolbar.Fill>
					<Button onclick={() => show()} data-testid="webhooks-add">
						<ThemeIcon role="add" class="size-4" />{m.postmovo_webhooks_add()}
					</Button>
				</Toolbar.Root>
				<DataTable
					label={m.postmovo_settings_webhooks()}
					rows={shown}
					{columns}
					rowId={(webhook) => webhook.id}
					rowName={(webhook) => webhook.name || webhook.url}
					onopen={(webhook) => show(webhook)}
					actions={webhookActions}
					empty={m.stock_media_empty()}
					testId="webhooks-list"
					rowTestId="webhook"
				/>
			</div>
		{/if}
	</PageContainer>
{/if}

<WebhookDrawer
	bind:open={drawerOpen}
	{workspaceId}
	webhook={opened}
	{events}
	actions={opened ? webhookActions(opened) : []}
	bind:issued
	ontest={(webhook) => void sendTest(webhook)}
/>
<DestructiveConfirmDialog
	bind:open={renewOpen}
	title={m.postmovo_webhooks_secret_new_title()}
	description={m.postmovo_webhooks_secret_new_body()}
	confirmLabel={m.postmovo_webhooks_secret_new()}
	onConfirm={confirmRenew}
/>
<DestructiveConfirmDialog
	bind:open={deleteOpen}
	title={m.postmovo_webhooks_delete_title()}
	description={m.postmovo_webhooks_delete_description({ url: deleting?.url ?? '' })}
	confirmLabel={m.common_delete()}
	onConfirm={confirmDelete}
/>
