<script lang="ts">
	// What the workspace's webhooks, posts, channels and AI tools did, in one
	// table. Members without edit rights see their own tool calls only.
	import CellButton from '#lib/postmovo/kit/cell-button.svelte';
	import { createInfiniteQuery, createQuery, keepPreviousData } from '@tanstack/svelte-query';
	import { Badge } from '@openpost/ui/components/badge';
	import { Button } from '@openpost/ui/components/button';
	import * as DropdownMenu from '@openpost/ui/components/dropdown-menu';
	import * as Toolbar from '@openpost/ui/components/toolbar';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import EmptyState from '#lib/components/empty-state.svelte';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import ListSearch from '#lib/components/list-search.svelte';
	import PageContainer from '#lib/components/page-container.svelte';
	import { downloadBlob } from '#lib/download-blob.ts';
	import { toUserMessage } from '#lib/errors.ts';
	import { getLocaleTag } from '#lib/i18n.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
	import { showToast } from '#lib/toast.ts';
	import ActivityBars from '../kit/activity-bars.svelte';
	import DataTable from '../kit/data-table.svelte';
	import { copyText } from '../kit/copy.ts';
	import FilterMenu from '../kit/filter-menu.svelte';
	import type { FilterGroup, PickOption } from '../kit/options.ts';
	import LoadMore from '../kit/load-more.svelte';
	import PickMenu from '../kit/pick-menu.svelte';
	import type { TableColumn } from '../kit/table.ts';
	import { resendDelivery, webhooksQueryOptions } from '../webhooks/api.ts';
	import { endpointHost } from '../webhooks/delivery.ts';
	import {
		allLogs,
		exportLimit,
		logsQueryOptions,
		logSummaryQueryOptions,
		refreshLogs
	} from './api.ts';
	import LogDrawer from './log-drawer.svelte';
	import { createLogsFilter } from './logs-filter.svelte.ts';
	import {
		logDetails,
		logEntry,
		logKindLabel,
		logRecord,
		logStateLabel,
		logTable,
		type LogBar,
		type LogEntry,
		type LogPeriod
	} from './logs.ts';
	import { followLinkWorkspace } from '../link-workspace.svelte.ts';

	followLinkWorkspace();

	const workspaceId = $derived(workspaceCtx.currentWorkspace?.id ?? '');
	const canEdit = $derived(workspaceCtx.currentWorkspace?.can_edit === true);
	const filter = createLogsFilter();
	const webhooksQuery = createQuery(() => webhooksQueryOptions(canEdit ? workspaceId : ''));
	const webhooks = $derived(
		(webhooksQuery.data?.webhooks ?? []).map(({ id, name, url }) => ({
			value: id,
			label: name || endpointHost(url)
		}))
	);

	let openId = $state('');
	let drawerOpen = $state(false);
	/** Asks again by itself every few seconds while the page is in front and nothing is being read. */
	let live = $state(false);
	const refetchInterval = $derived(live && !drawerOpen ? 5000 : false);
	const logs = createInfiniteQuery(() => ({
		...logsQueryOptions(workspaceId, filter.value),
		placeholderData: keepPreviousData,
		refetchInterval
	}));
	const summary = createQuery(() => ({
		...logSummaryQueryOptions(workspaceId, filter.value),
		placeholderData: keepPreviousData,
		refetchInterval
	}));
	const entries = $derived(
		(logs.data?.pages ?? []).flatMap((page) => (page.entries ?? []).map(logEntry))
	);
	const total = $derived(summary.data?.total ?? 0);
	const errors = $derived(summary.data?.failed ?? 0);
	const bars = $derived(summary.data?.bars ?? []);
	/** Below a minute a step has nothing left to look into. */
	const zoomable = $derived(bars[0] !== undefined && bars[0].to - bars[0].from > 60_000);

	const loading = $derived(logs.isPending || summary.isPending);
	const failure = $derived(logs.error ?? summary.error);
	const refreshing = $derived(logs.isFetching || summary.isFetching);
	const refresh = () => void refreshLogs(workspaceId);

	const locale = getLocaleTag();
	const dayFormat = new Intl.DateTimeFormat(locale, { month: 'short', day: 'numeric' });
	const clockFormat = new Intl.DateTimeFormat(locale, { timeStyle: 'medium', hourCycle: 'h23' });
	const fullFormat = new Intl.DateTimeFormat(locale, { dateStyle: 'medium', timeStyle: 'medium' });
	const barFormat = new Intl.DateTimeFormat(locale, {
		month: 'short',
		day: 'numeric',
		hour: 'numeric',
		minute: '2-digit'
	});
	const unit = (value: number, name: 'millisecond' | 'second') =>
		new Intl.NumberFormat(locale, {
			style: 'unit',
			unit: name,
			unitDisplay: 'narrow',
			maximumFractionDigits: 1
		}).format(value);
	const duration = (milliseconds: number) =>
		milliseconds < 1000 ? unit(milliseconds, 'millisecond') : unit(milliseconds / 1000, 'second');
	const share = $derived(
		new Intl.NumberFormat(locale, { style: 'percent', maximumFractionDigits: 1 }).format(
			total ? errors / total : 0
		)
	);
	const eventText = (count: number) =>
		count === 1 ? m.postmovo_logs_events_one() : m.postmovo_logs_events({ count });
	const errorText = (count: number) =>
		count === 1 ? m.postmovo_logs_errors_one() : m.postmovo_logs_errors({ count });
	const barLabel = (bar: LogBar) =>
		`${barFormat.formatRange(bar.from, bar.to)}: ${eventText(bar.total)}${
			bar.errors ? `, ${errorText(bar.errors)}` : ''
		}`;

	const periodOptions: PickOption<LogPeriod>[] = [
		{ value: 'hour', label: m.postmovo_logs_last_hour() },
		{ value: 'day', label: m.postmovo_api_usage_24h() },
		{ value: 'week', label: m.postmovo_logs_last_week() },
		{ value: 'month', label: m.settings_instance_last_30_days() }
	];
	const filterGroups = $derived<FilterGroup[]>([
		{
			id: 'status',
			label: m.common_status(),
			options: (canEdit ? (['ok', 'failed', 'pending'] as const) : (['ok', 'failed'] as const)).map(
				(state) => ({ value: state, label: logStateLabel(state) })
			),
			chosen: filter.value.states,
			onchange: filter.setStates
		},
		{
			id: 'type',
			label: m.media_type(),
			options: canEdit
				? (['webhook', 'publishing', 'connection', 'tool'] as const).map((kind) => ({
						value: kind,
						label: logKindLabel(kind)
					}))
				: [],
			chosen: filter.value.kinds,
			onchange: filter.setKinds
		},
		{
			id: 'webhook',
			label: m.postmovo_webhooks_endpoint(),
			options: webhooks,
			chosen: filter.value.webhookId ? [filter.value.webhookId] : [],
			single: true,
			onchange: (next) => filter.setWebhook(next[0] ?? '')
		}
	]);
	const webhookName = $derived(
		webhooks.find(({ value }) => value === filter.value.webhookId)?.label ?? filter.value.webhookId
	);

	/** Lists only what stands as this entry does, or everything again. */
	const byState = ({ state }: LogEntry) =>
		filter.setStates(filter.value.states.join() === state ? [] : [state]);

	const details = (entry: LogEntry) =>
		logDetails(entry, { time: (value) => fullFormat.format(new Date(value)), duration });

	// Stays open when the entry leaves the list, as a resent one may.
	let kept = $state.raw<LogEntry>();
	const opened = $derived(entries.find((entry) => entry.id === openId) ?? kept);
	function show(entry: LogEntry) {
		openId = entry.id;
		kept = entry;
		drawerOpen = true;
	}
	function resendable({ kind, record }: LogEntry): (() => Promise<void>) | undefined {
		if (!canEdit || kind !== 'webhook') return undefined;
		if (record.delivery_status !== 'failed' && record.delivery_status !== 'cancelled')
			return undefined;
		return async () => {
			try {
				const delivery = await resendDelivery(workspaceId, record.id);
				const status = delivery.response_status;
				if (delivery.status === 'delivered' && status)
					showToast(m.postmovo_webhooks_test_arrived({ status }), 'success');
				else if (delivery.status === 'cancelled')
					showToast(m.postmovo_webhooks_test_paused(), 'error');
				else if (status) showToast(m.postmovo_webhooks_resent_refused({ status }), 'error');
				else if (delivery.last_error) showToast(m.postmovo_webhooks_resent_unanswered(), 'error');
				else showToast(m.postmovo_webhooks_resent(), 'neutral');
			} catch (cause) {
				showToast(toUserMessage(cause, m.postmovo_webhooks_resend_failed()), 'error');
			} finally {
				refresh();
			}
		};
	}

	let exporting = $state(false);
	/** Hands every match to `write`, not only the pages on screen. */
	async function exportAll(write: (all: LogEntry[]) => void | Promise<void>) {
		if (exporting) return;
		exporting = true;
		try {
			const all = await allLogs(workspaceId, filter.value);
			await write(all.map(logEntry));
			if (all.length >= exportLimit)
				showToast(m.postmovo_logs_export_cut({ limit: exportLimit }), 'neutral');
		} catch (cause) {
			showToast(toUserMessage(cause, m.postmovo_logs_load_failed()), 'error');
		} finally {
			exporting = false;
		}
	}
	const file = (content: string, type: string, ending: string) =>
		downloadBlob(new Blob([content], { type: `${type};charset=utf-8` }), `postmovo-logs.${ending}`);
	const exportCSV = () =>
		exportAll(async (all) => {
			const { writeCSV } = await import('#lib/tracked-links/csv.ts');
			file(writeCSV(logTable(all)), 'text/csv', 'csv');
		});
	const exportJSON = () =>
		exportAll((all) =>
			file(JSON.stringify(all.map(logRecord), null, 2), 'application/json', 'json')
		);
	const copyAll = () =>
		exportAll((all) =>
			copyText(
				logTable(all)
					.map((row) => row.join('\t'))
					.join('\n')
			)
		);

	/** Why the list is empty, and what would fill it. */
	const nothing = $derived.by(() => {
		if (filter.active)
			return {
				title: m.postmovo_logs_empty_filters(),
				actionLabel: m.common_clear_filters(),
				onAction: filter.clear
			};
		if (filter.value.period !== 'month')
			return {
				title: m.postmovo_logs_empty_period(),
				description: m.postmovo_logs_empty_what(),
				actionLabel: m.postmovo_logs_empty_longer(),
				onAction: () => filter.setPeriod('month')
			};
		return { title: m.postmovo_logs_empty(), description: m.postmovo_logs_empty_what() };
	});

	const columns = $derived<TableColumn<LogEntry>[]>([
		{
			id: 'time',
			label: m.batch_time(),
			cell: timeCell,
			sort: { on: true, up: filter.value.oldest, run: filter.turn }
		},
		{ id: 'status', label: m.common_status(), cell: statusCell },
		{ id: 'activity', label: m.postmovo_post_record_activity(), cell: activityCell, fill: true },
		{ id: 'type', label: m.media_type(), cell: typeCell },
		{ id: 'source', label: m.media_source(), cell: sourceCell },
		{ id: 'duration', label: m.common_duration(), cell: durationCell, end: true }
	]);
</script>

{#snippet chosen(text: string, clear: () => void, testId: string)}
	<p class="flex items-center gap-2" data-testid={testId}>
		<span class="text-muted-foreground">{text}</span>
		<Button variant="outline" size="sm" onclick={clear}>
			<ThemeIcon role="close" class="size-3.5" />{m.compose_clear()}
		</Button>
	</p>
{/snippet}
{#snippet timeCell(entry: LogEntry)}
	{@const at = new Date(entry.at)}
	<span class="font-mono whitespace-nowrap">
		<span class="text-muted-foreground uppercase">{dayFormat.format(at)}</span>
		{clockFormat.format(at)}
	</span>
{/snippet}
{#snippet statusCell(entry: LogEntry)}
	<CellButton
		title={m.postmovo_logs_only({ status: logStateLabel(entry.state) })}
		aria-pressed={filter.value.states.join() === entry.state}
		onclick={() => byState(entry)}
	>
		<Badge variant={entry.tone}>{entry.status}</Badge>
	</CellButton>
{/snippet}
{#snippet activityCell(entry: LogEntry)}
	<CellButton class="flex gap-3 font-mono" onclick={() => show(entry)}>
		<span class="shrink-0">{entry.activity}</span>
		{#if entry.error}<span class="truncate text-muted-foreground">{entry.error}</span>{/if}
	</CellButton>
{/snippet}
{#snippet typeCell(entry: LogEntry)}{logKindLabel(entry.kind)}{/snippet}
{#snippet sourceCell(entry: LogEntry)}
	<span class="block max-w-56 truncate">{entry.source}</span>
{/snippet}
{#snippet durationCell(entry: LogEntry)}
	<span class="font-mono">{entry.duration === undefined ? '–' : duration(entry.duration)}</span>
{/snippet}

<svelte:head>
	<title>{m.postmovo_nav_logs()} - PostMovo</title>
</svelte:head>

<PageContainer title={m.postmovo_nav_logs()} themeIconRole="history" {loading} loadingLayout="list">
	<div data-slot="page-stack">
		{#if failure}
			<InlineNotice tone="error" message={toUserMessage(failure, m.postmovo_logs_load_failed())}>
				{#snippet actions()}
					<Button variant="outline" onclick={refresh}>{m.common_retry()}</Button>
				{/snippet}
			</InlineNotice>
		{/if}
		<Toolbar.Root>
			<Toolbar.Fill>
				<ListSearch
					label={m.postmovo_logs_search()}
					clearLabel={m.posts_clear_search()}
					bind:value={filter.search}
					onclear={() => (filter.search = '')}
				/>
			</Toolbar.Fill>
			<PickMenu
				label={m.postmovo_logs_period()}
				value={filter.value.period}
				options={periodOptions}
				onpick={filter.setPeriod}
				testId="logs-period"
			/>
			<FilterMenu groups={filterGroups} testId="logs-filter" />
			<Button
				variant={live ? 'default' : 'outline'}
				aria-pressed={live}
				onclick={() => (live = !live)}
				data-testid="logs-live"
			>
				<span
					class={['size-1.5 rounded-full bg-current', live && 'motion-safe:animate-pulse']}
					aria-hidden="true"
				></span>
				{m.postmovo_logs_live()}
			</Button>
			<Button
				variant="outline"
				size="icon"
				disabled={refreshing && !live}
				aria-label={m.common_refresh()}
				title={m.common_refresh()}
				onclick={refresh}
				data-testid="logs-refresh"
			>
				<ThemeIcon role="refresh" class="size-4" />
			</Button>
			<DropdownMenu.Root>
				<DropdownMenu.Trigger>
					{#snippet child({ props })}
						<Button
							{...props}
							variant="outline"
							disabled={!total || exporting}
							data-testid="logs-export"
						>
							<ThemeIcon role="download" class="size-4" />{m.common_export()}
						</Button>
					{/snippet}
				</DropdownMenu.Trigger>
				<DropdownMenu.Content align="end">
					<DropdownMenu.Item onSelect={() => void copyAll()}>
						<ThemeIcon role="copy" class="size-4" />{m.postmovo_logs_copy_shown()}
					</DropdownMenu.Item>
					<DropdownMenu.Item onSelect={() => void exportCSV()}>
						<ThemeIcon role="file" class="size-4" />{m.analytics_export_format_csv()}
					</DropdownMenu.Item>
					<DropdownMenu.Item onSelect={() => void exportJSON()}>
						<ThemeIcon role="code" class="size-4" />{m.common_json()}
					</DropdownMenu.Item>
				</DropdownMenu.Content>
			</DropdownMenu.Root>
		</Toolbar.Root>
		{#if filter.value.zoom || filter.value.webhookId}
			<div class="flex flex-wrap items-center gap-x-4 gap-y-2">
				{#if filter.value.webhookId}
					{@render chosen(
						`${m.postmovo_webhooks_endpoint()}: ${webhookName}`,
						() => filter.setWebhook(''),
						'logs-webhook'
					)}
				{/if}
				{#if filter.value.zoom}
					{@const { from, to } = filter.value.zoom}
					{@render chosen(barFormat.formatRange(from, to), () => filter.setZoom(), 'logs-zoom')}
				{/if}
			</div>
		{/if}
		{#if total > 0}
			<div class="grid gap-2">
				<p class="flex gap-4" data-testid="logs-summary">
					<span>{eventText(total)}</span>
					{#if errors}<span class="text-destructive">{errorText(errors)} ({share})</span>{/if}
				</p>
				<ActivityBars
					{bars}
					label={`${eventText(total)}, ${errorText(errors)}`}
					{barLabel}
					onpick={zoomable ? ({ from, to }) => filter.setZoom({ from, to }) : undefined}
				/>
			</div>
			<DataTable
				label={m.postmovo_nav_logs()}
				rows={entries}
				{columns}
				rowId={(entry) => entry.id}
				rowName={(entry) => entry.activity}
				onopen={show}
				density="compact"
				empty={m.stock_media_empty()}
				testId="logs-table"
				rowTestId="log"
			/>
			<LoadMore
				more={logs.hasNextPage}
				loading={logs.isFetchingNextPage}
				onmore={() => void logs.fetchNextPage()}
			/>
		{:else if !failure}
			<EmptyState
				{...nothing}
				themeIconRole="history"
				variant="muted"
				size="lg"
				testid="logs-empty"
			/>
		{/if}
	</div>
</PageContainer>

{#if opened}
	<LogDrawer
		bind:open={drawerOpen}
		entry={opened}
		details={details(opened)}
		{workspaceId}
		onresend={resendable(opened)}
	/>
{/if}
