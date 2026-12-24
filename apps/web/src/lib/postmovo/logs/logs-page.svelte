<script lang="ts">
	// PostMovo fork: Logs, the last webhook deliveries and AI tool calls in one
	// table. Members without edit rights have no webhooks, so they see the calls.
	import { createQuery } from '@tanstack/svelte-query';
	import { mcpActivityQueryOptions } from '@openpost/query-catalog';
	import { Badge } from '@openpost/ui/components/badge';
	import { Button } from '@openpost/ui/components/button';
	import * as Table from '@openpost/ui/components/table';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import EmptyState from '#lib/components/empty-state.svelte';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import ListSearch from '#lib/components/list-search.svelte';
	import PageContainer from '#lib/components/page-container.svelte';
	import { toUserMessage } from '#lib/errors.ts';
	import { getLocaleTag } from '#lib/i18n.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { developerQueryAPI } from '#lib/query/developer.ts';
	import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
	import { webhookDeliveriesQueryOptions, webhooksQueryOptions } from '../webhooks/api.ts';
	import { logEntries, searchLogs } from './logs.ts';

	/** The most the server gives in one answer. */
	const limit = 100;

	const workspaceId = $derived(workspaceCtx.currentWorkspace?.id ?? '');
	const webhookWorkspaceId = $derived(workspaceCtx.currentWorkspace?.can_edit ? workspaceId : '');
	const webhooks = createQuery(() => webhooksQueryOptions(webhookWorkspaceId));
	const deliveries = createQuery(() => webhookDeliveriesQueryOptions(webhookWorkspaceId, limit));
	const calls = createQuery(() => mcpActivityQueryOptions(developerQueryAPI, limit));

	let search = $state('');
	const entries = $derived(
		logEntries(
			webhookWorkspaceId ? (deliveries.data ?? []) : [],
			calls.data ?? [],
			new Map((webhooks.data?.webhooks ?? []).map((webhook) => [webhook.id, webhook.url]))
		)
	);
	const shown = $derived(searchLogs(entries, search));
	const loading = $derived(calls.isPending || (webhookWorkspaceId !== '' && deliveries.isPending));
	const failure = $derived(calls.error ?? deliveries.error);
	const refreshing = $derived(calls.isFetching || deliveries.isFetching);
	const timeFormat = $derived(
		new Intl.DateTimeFormat(getLocaleTag(), { dateStyle: 'medium', timeStyle: 'medium' })
	);
	const duration = $derived(
		new Intl.NumberFormat(getLocaleTag(), { style: 'unit', unit: 'millisecond' })
	);

	function refresh() {
		void calls.refetch();
		if (webhookWorkspaceId) void deliveries.refetch();
	}
	const head = 'h-9 text-xs font-medium whitespace-nowrap uppercase';
</script>

<svelte:head>
	<title>{m.postmovo_nav_logs()} - PostMovo</title>
</svelte:head>

<PageContainer title={m.postmovo_nav_logs()} {loading}>
	{#snippet navigation()}
		<div class="flex items-center gap-2">
			<ListSearch label={m.common_search()} bind:value={search} class="w-full max-w-80" />
			<Button
				variant="outline"
				class="ms-auto"
				disabled={refreshing}
				onclick={refresh}
				data-testid="logs-refresh"
			>
				<ThemeIcon role="refresh" class="size-4" />{m.common_refresh()}
			</Button>
		</div>
	{/snippet}
	{#if failure}
		<InlineNotice
			tone="error"
			class="mb-3"
			message={toUserMessage(failure, m.postmovo_logs_load_failed())}
		>
			{#snippet actions()}
				<Button variant="outline" size="sm" onclick={refresh}>{m.common_retry()}</Button>
			{/snippet}
		</InlineNotice>
	{/if}
	{#if entries.length > 0}
		<div class="overflow-hidden border bg-card" data-testid="logs-table">
			<Table.Root>
				<Table.Header>
					<Table.Row class="text-muted-foreground hover:bg-transparent">
						<Table.Head class={[head, 'ps-3']}>{m.batch_time()}</Table.Head>
						<Table.Head class={head}>{m.common_status()}</Table.Head>
						<Table.Head class={head}>{m.postmovo_post_record_activity()}</Table.Head>
						<Table.Head class={head}>{m.media_source()}</Table.Head>
						<Table.Head class={[head, 'pe-3 text-end']}>{m.common_duration()}</Table.Head>
					</Table.Row>
				</Table.Header>
				<Table.Body>
					{#each shown as entry (entry.id)}
						<Table.Row>
							<Table.Cell class="ps-3 whitespace-nowrap text-muted-foreground tabular-nums"
								>{timeFormat.format(new Date(entry.at))}</Table.Cell
							>
							<Table.Cell><Badge tone={entry.tone}>{entry.status}</Badge></Table.Cell>
							<Table.Cell class="max-w-md">
								<span class="block truncate font-mono text-xs">{entry.activity}</span>
								{#if entry.error}
									<span class="block truncate text-xs text-destructive" title={entry.error}
										>{entry.error}</span
									>
								{/if}
							</Table.Cell>
							<Table.Cell>{entry.source}</Table.Cell>
							<Table.Cell class="pe-3 text-end text-muted-foreground tabular-nums"
								>{entry.duration === undefined ? '–' : duration.format(entry.duration)}</Table.Cell
							>
						</Table.Row>
					{:else}
						<Table.Row class="hover:bg-transparent">
							<Table.Cell colspan={5} class="py-8 text-center text-muted-foreground"
								>{m.stock_media_empty()}</Table.Cell
							>
						</Table.Row>
					{/each}
				</Table.Body>
			</Table.Root>
		</div>
	{:else if !failure}
		<EmptyState
			themeIconRole="code"
			title={m.postmovo_logs_empty()}
			description={m.postmovo_logs_empty_body()}
			testid="logs-empty"
		/>
	{/if}
</PageContainer>
