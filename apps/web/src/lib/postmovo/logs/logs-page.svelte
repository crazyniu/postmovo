<script lang="ts">
	// The last webhook deliveries and AI tool calls in one table. Members without
	// edit rights have no webhooks, so they see the calls.
	import CellButton from '#lib/postmovo/kit/cell-button.svelte';
	import { createQuery } from '@tanstack/svelte-query';
	import { mcpActivityQueryOptions } from '@openpost/query-catalog';
	import { Badge } from '@openpost/ui/components/badge';
	import { Button } from '@openpost/ui/components/button';
	import * as DropdownMenu from '@openpost/ui/components/dropdown-menu';
	import * as Toolbar from '@openpost/ui/components/toolbar';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { page } from '$app/state';
	import EmptyState from '#lib/components/empty-state.svelte';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import ListSearch from '#lib/components/list-search.svelte';
	import PageContainer from '#lib/components/page-container.svelte';
	import { downloadBlob } from '#lib/download-blob.ts';
	import { toUserMessage } from '#lib/errors.ts';
	import { getLocaleTag } from '#lib/i18n.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { developerQueryAPI } from '#lib/query/developer.ts';
	import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
	import { showToast } from '#lib/toast.ts';
	import ApiButton from '../api/api-button.svelte';
	import ActivityBars from '../kit/activity-bars.svelte';
	import DataTable from '../kit/data-table.svelte';
	import { copyText } from '../kit/copy.ts';
	import FilterMenu from '../kit/filter-menu.svelte';
	import type { FilterGroup, PickOption } from '../kit/options.ts';
	import PageNote from '../kit/page-note.svelte';
	import PickMenu from '../kit/pick-menu.svelte';
	import { timeOf, type TableColumn } from '../kit/table.ts';
	import {
		resendDelivery,
		webhookDeliveriesQueryOptions,
		webhooksQueryOptions
	} from '../webhooks/api.ts';
	import LogDrawer from './log-drawer.svelte';
	import {
		filterLogs,
		logBars,
		logDetails,
		logEntries,
		logKindLabel,
		logRecord,
		logTable,
		logsCutOff,
		periodStart,
		type LogBar,
		type LogEntry,
		type LogFilter,
		type LogPeriod
	} from './logs.ts';
	import { followLinkWorkspace } from '../link-workspace.svelte.ts';

	followLinkWorkspace();

	/** The most the server gives in one answer. */
	const limit = 100;

	const workspaceId = $derived(workspaceCtx.currentWorkspace?.id ?? '');
	const canEdit = $derived(workspaceCtx.currentWorkspace?.can_edit === true);
	const webhookWorkspaceId = $derived(canEdit ? workspaceId : '');
	const webhooks = createQuery(() => webhooksQueryOptions(webhookWorkspaceId));
	/** Asks again by itself every few seconds while the page is in front. */
	let live = $state(false);
	const refetchInterval = $derived(live ? 5000 : false);
	const deliveries = createQuery(() => ({
		...webhookDeliveriesQueryOptions(webhookWorkspaceId, limit),
		refetchInterval
	}));
	const calls = createQuery(() => ({
		...mcpActivityQueryOptions(developerQueryAPI, limit),
		refetchInterval
	}));
	const sent = $derived(webhookWorkspaceId ? (deliveries.data ?? []) : []);
	const called = $derived(calls.data ?? []);

	const filter = $state<LogFilter>({
		// A webhook's "View logs" names its host in the address.
		search: page.url.searchParams.get('search') ?? '',
		period: 'week',
		tones: [],
		kinds: []
	});
	const entries = $derived(
		logEntries(
			sent,
			called,
			new Map((webhooks.data?.webhooks ?? []).map((webhook) => [webhook.id, webhook.url]))
		)
	);
	// The period ends when the answers came in, not at every redraw.
	const now = $derived(Math.max(calls.dataUpdatedAt, deliveries.dataUpdatedAt) || Date.now());
	const shown = $derived(filterLogs(entries, filter, now));
	const bars = $derived(logBars(shown, filter, now));
	/** Below a minute a step has nothing left to look into. */
	const zoomable = $derived(bars[0]!.to - bars[0]!.from > 60_000);
	const errors = $derived(shown.filter((entry) => entry.tone === 'destructive').length);
	const cutOff = $derived(
		[sent, called].some((records) => logsCutOff(records, limit, periodStart(filter.period, now)))
	);

	const loading = $derived(calls.isPending || (webhookWorkspaceId !== '' && deliveries.isPending));
	const failure = $derived(calls.error ?? deliveries.error);
	const refreshing = $derived(calls.isFetching || deliveries.isFetching);
	function refresh() {
		void calls.refetch();
		if (webhookWorkspaceId) void deliveries.refetch();
	}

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
			shown.length ? errors / shown.length : 0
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
			options: [
				{ value: 'success', label: m.postmovo_logs_ok() },
				{ value: 'destructive', label: m.activity_status_failed() },
				...(webhookWorkspaceId ? [{ value: 'secondary', label: m.common_pending() }] : [])
			],
			chosen: filter.tones,
			onchange: (next) => (filter.tones = next)
		},
		{
			id: 'type',
			label: m.media_type(),
			options: webhookWorkspaceId
				? [
						{ value: 'webhook', label: logKindLabel('webhook') },
						{ value: 'tool', label: logKindLabel('tool') }
					]
				: [],
			chosen: filter.kinds,
			onchange: (next) => (filter.kinds = next)
		}
	]);

	const workspaceName = (id: string) =>
		workspaceCtx.workspaces.find((workspace) => workspace.id === id)?.name ?? id;
	const details = (entry: LogEntry) =>
		logDetails(entry, {
			time: (value) => fullFormat.format(new Date(value)),
			duration,
			workspace: workspaceName
		});

	let openId = $state('');
	let drawerOpen = $state(false);
	const opened = $derived(entries.find((entry) => entry.id === openId));
	function show(entry: LogEntry) {
		openId = entry.id;
		drawerOpen = true;
	}
	function resendable(entry: LogEntry): (() => Promise<void>) | undefined {
		if (!canEdit || entry.kind !== 'webhook') return undefined;
		const { id, status } = entry.record;
		if (status !== 'failed' && status !== 'cancelled') return undefined;
		return async () => {
			try {
				await resendDelivery(workspaceId, id);
				showToast(m.postmovo_webhooks_resent(), 'success');
			} catch (cause) {
				showToast(toUserMessage(cause, m.postmovo_webhooks_resend_failed()), 'error');
			}
		};
	}

	const file = (content: string, type: string, ending: string) =>
		downloadBlob(new Blob([content], { type: `${type};charset=utf-8` }), `postmovo-logs.${ending}`);
	async function exportCSV() {
		const { writeCSV } = await import('#lib/tracked-links/csv.ts');
		file(writeCSV(logTable(shown)), 'text/csv', 'csv');
	}
	const exportJSON = () =>
		file(JSON.stringify(shown.map(logRecord), null, 2), 'application/json', 'json');
	const copyShown = () =>
		void copyText(
			logTable(shown)
				.map((row) => row.join('\t'))
				.join('\n')
		);

	const columns: TableColumn<LogEntry>[] = [
		{ id: 'time', label: m.batch_time(), cell: timeCell, by: (entry) => timeOf(entry.at) },
		{ id: 'status', label: m.common_status(), cell: statusCell, by: (entry) => entry.status },
		{
			id: 'activity',
			label: m.postmovo_post_record_activity(),
			cell: activityCell,
			fill: true,
			by: (entry) => entry.activity
		},
		{ id: 'type', label: m.media_type(), cell: typeCell, by: (entry) => logKindLabel(entry.kind) },
		{ id: 'source', label: m.media_source(), cell: sourceCell, by: (entry) => entry.source },
		{
			id: 'duration',
			label: m.common_duration(),
			cell: durationCell,
			end: true,
			by: (entry) => entry.duration
		}
	];
</script>

{#snippet timeCell(entry: LogEntry)}
	{@const at = new Date(entry.at)}
	<span class="font-mono whitespace-nowrap">
		<span class="text-muted-foreground uppercase">{dayFormat.format(at)}</span>
		{clockFormat.format(at)}
	</span>
{/snippet}
{#snippet statusCell(entry: LogEntry)}<Badge variant={entry.tone}>{entry.status}</Badge>{/snippet}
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
				value={filter.period}
				options={periodOptions}
				onpick={(value) => {
					filter.period = value;
					filter.zoom = undefined;
				}}
				testId="logs-period"
			/>
			<FilterMenu groups={filterGroups} testId="logs-filter" />
			<ApiButton page="logs" />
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
						<Button {...props} variant="outline" disabled={!shown.length} data-testid="logs-export">
							<ThemeIcon role="download" class="size-4" />{m.common_export()}
						</Button>
					{/snippet}
				</DropdownMenu.Trigger>
				<DropdownMenu.Content align="end">
					<DropdownMenu.Item onSelect={copyShown}>
						<ThemeIcon role="copy" class="size-4" />{m.postmovo_logs_copy_shown()}
					</DropdownMenu.Item>
					<DropdownMenu.Item onSelect={() => void exportCSV()}>
						<ThemeIcon role="file" class="size-4" />{m.analytics_export_format_csv()}
					</DropdownMenu.Item>
					<DropdownMenu.Item onSelect={exportJSON}>
						<ThemeIcon role="code" class="size-4" />{m.common_json()}
					</DropdownMenu.Item>
				</DropdownMenu.Content>
			</DropdownMenu.Root>
		</Toolbar.Root>
		{#if entries.length > 0}
			<div class="grid gap-2">
				{#if filter.zoom}
					<p class="flex items-center gap-2" data-testid="logs-zoom">
						<span class="text-muted-foreground"
							>{barFormat.formatRange(filter.zoom.from, filter.zoom.to)}</span
						>
						<Button variant="outline" size="sm" onclick={() => (filter.zoom = undefined)}>
							<ThemeIcon role="close" class="size-3.5" />{m.compose_clear()}
						</Button>
					</p>
				{/if}
				<p class="flex gap-4" data-testid="logs-summary">
					<span>{eventText(shown.length)}</span>
					{#if errors}<span class="text-destructive">{errorText(errors)} ({share})</span>{/if}
				</p>
				<ActivityBars
					{bars}
					label={`${eventText(shown.length)}, ${errorText(errors)}`}
					{barLabel}
					onpick={zoomable ? ({ from, to }) => (filter.zoom = { from, to }) : undefined}
				/>
			</div>
			<DataTable
				label={m.postmovo_nav_logs()}
				rows={shown}
				{columns}
				rowId={(entry) => entry.id}
				rowName={(entry) => entry.activity}
				onopen={show}
				density="compact"
				empty={m.stock_media_empty()}
				testId="logs-table"
				rowTestId="log"
			/>
			{#if cutOff}<PageNote testId="logs-cut-off">{m.postmovo_logs_cut_off({ limit })}</PageNote
				>{/if}
		{:else if !failure}
			<EmptyState
				themeIconRole="history"
				title={m.postmovo_logs_empty()}
				description={m.postmovo_logs_empty_body()}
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
		onresend={resendable(opened)}
	/>
{/if}
