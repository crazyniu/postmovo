<script lang="ts">
	// Analytics: what went out and what it got, over the chosen days, networks
	// and accounts. Every number comes from one read of what was collected.
	import { createInfiniteQuery, createQuery } from '@tanstack/svelte-query';
	import {
		analyticsOverviewQueryOptions,
		workspaceAccountsQueryOptions
	} from '@openpost/query-catalog';
	import { Button } from '@openpost/ui/components/button';
	import * as DropdownMenu from '@openpost/ui/components/dropdown-menu';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import AnalyticsExportDialog from '#lib/components/analytics-export-dialog.svelte';
	import EmptyState from '#lib/components/empty-state.svelte';
	import PageContainer from '#lib/components/page-container.svelte';
	import { downloadBlob } from '#lib/download-blob.ts';
	import { toUserMessage } from '#lib/errors.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { analyticsQueryAPI } from '#lib/query/analytics.ts';
	import { queryAPI } from '#lib/query/api.ts';
	import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
	import { formatSocialAccountName, socialAccountName } from '#lib/utils.ts';
	import ApiButton from '../api/api-button.svelte';
	import { channelGroupsQueryOptions } from '../channel-groups/api.ts';
	import { createChannelStanding } from '../channels/channel-standing.svelte.ts';
	import FirstChannel from '../channels/first-channel.svelte';
	import PageNote from '../kit/page-note.svelte';
	import StatStrip from '../kit/stat-strip.svelte';
	import type { Stat } from '../kit/stats.ts';
	import { dayInZone } from '../publish/queue.ts';
	import { tagsQueryOptions } from '../tags/api.ts';
	import { changeSince } from './breakdown.ts';
	import EngagementCard from './engagement-card.svelte';
	import { createInsightsFilter } from './insights-filter.svelte.ts';
	import InsightsToolbar from './insights-toolbar.svelte';
	import { engagementRate, postListSize, rangeDays } from './insights.ts';
	import { changeText, compact, longDay, rangeWord, rateText, signed } from './metrics.ts';
	import PlatformCards from './platform-cards.svelte';
	import PlatformTable from './platform-table.svelte';
	import PostDetails from './post-details.svelte';
	import PostTable from './post-table.svelte';
	import ReportExportDialog from './report-export-dialog.svelte';
	import { reportMarkdown } from './report-markdown.ts';
	import { accountStats, headlines, reportContent, shareLines } from './report.ts';
	import ResultCards from './result-cards.svelte';
	import ShareSummary from './share-summary.svelte';
	import SyncNote from './sync-note.svelte';
	import TimingCards from './timing-cards.svelte';

	const workspace = $derived(workspaceCtx.currentWorkspace);
	const workspaceId = $derived(workspace?.id ?? '');
	const canEdit = $derived(Boolean(workspace?.can_edit));
	const timeZone = $derived(workspaceCtx.settings.timezone || 'UTC');

	const accountsQuery = createQuery(() => workspaceAccountsQueryOptions(queryAPI, workspaceId));
	const connected = $derived(accountsQuery.data ?? []);
	const groupsQuery = createQuery(() => ({
		...channelGroupsQueryOptions(workspaceId),
		enabled: workspaceId !== '' && canEdit
	}));
	const groups = $derived(groupsQuery.data ?? []);
	const tagsQuery = createQuery(() => tagsQueryOptions(workspaceId));
	const tags = $derived(tagsQuery.data ?? []);

	const filter = createInsightsFilter(() => ({ accounts: connected, groups, timeZone }));
	// Networks and groups are read as their accounts, so those come first.
	const choicesKnown = $derived(
		(!filter.platforms.length || accountsQuery.isSuccess) &&
			(!filter.groups.length || groupsQuery.isSuccess)
	);
	const filters = $derived({
		...filter.range,
		accountIds: filter.accountIds,
		tagIds: filter.tags
	});
	const overviewQuery = createInfiniteQuery(() => {
		const options = analyticsOverviewQueryOptions(analyticsQueryAPI, workspaceId, {
			...filters,
			sort: 'engagement',
			limit: postListSize
		});
		return { ...options, enabled: options.enabled && choicesKnown };
	});
	const overview = $derived(overviewQuery.data?.pages[0]);
	const accounts = $derived(overview?.accounts ?? []);
	const summary = $derived(overview?.summary);
	const breakdown = $derived(overview?.breakdown);
	const posted = $derived(breakdown?.days ?? []);

	// The report knows accounts by their address; the list has their names.
	function accountName(id: string): string {
		const listed = connected.find((account) => account.id === id);
		if (listed) return socialAccountName(listed);
		const known = accounts.find((account) => account.id === id);
		return known ? formatSocialAccountName(known.username, known.platform) : '';
	}

	const days = $derived(rangeDays(overview?.range_start, overview?.range_end, timeZone));
	const dates = (range: { start: string; end: string } | null) =>
		range ? m.analytics_range_dates({ from: longDay(range.start), to: longDay(range.end) }) : '';
	const rangeName = $derived(
		filter.selection.range === 'custom'
			? dates({ start: filter.selection.from, end: filter.selection.to })
			: rangeWord(filter.selection.range)
	);
	const formatDay = (at: string) => longDay(dayInZone(at, timeZone));

	const previous = $derived(overview?.previous);
	const previousDates = $derived(
		dates(rangeDays(previous?.range_start, previous?.range_end, timeZone))
	);
	/** How a number moved since the period before, with that period's in the tooltip. */
	function moved(
		now: number | null,
		before: number | null | undefined,
		write: (value: number) => string
	): Stat['change'] {
		if (!now || before === undefined || !previousDates) return undefined;
		const change = changeSince(now, before);
		if (change === null) return { text: m.sidebar_new(), tone: 'success' };
		return {
			text: changeText(change),
			tone: change > 0 ? 'success' : change < 0 ? 'destructive' : 'neutral',
			title: m.postmovo_analytics_before({ range: previousDates, value: write(before ?? 0) })
		};
	}
	const best = $derived((overview?.highlights ?? []).find((post) => post.engagement > 0));
	const stats = $derived.by((): Stat[] => {
		if (!summary) return [];
		const rate = engagementRate(summary.rated_engagement, summary.visibility);
		const before = previous?.summary;
		const { followers } = summary;
		// Where no network reports reach, how often posts were shown stands in for it.
		const reached = summary.reach.measured > 0;
		const seen = reached ? summary.reach : summary.visibility;
		return [
			{
				id: 'rate',
				label: m.analytics_engagement_rate(),
				value: rateText(rate),
				change: moved(
					rate,
					before && engagementRate(before.rated_engagement, before.visibility),
					rateText
				)
			},
			{
				id: 'reach',
				label: reached ? m.postmovo_analytics_total_reach() : m.analytics_views(),
				value: seen.measured > 0 ? compact(seen.value) : '',
				change: moved(
					seen.value,
					before && (reached ? before.reach : before.visibility).value,
					compact
				)
			},
			{
				id: 'followers',
				label: m.postmovo_analytics_total_followers(),
				value: followers.measured > 0 ? compact(followers.value) : '',
				change:
					followers.measured > 0 && followers.delta !== undefined
						? {
								text: signed(followers.delta),
								tone:
									followers.delta > 0 ? 'success' : followers.delta < 0 ? 'destructive' : 'neutral'
							}
						: undefined,
				note:
					followers.measured > 0 && followers.delta !== undefined
						? m.postmovo_analytics_change_in_period()
						: undefined
			},
			{
				id: 'posts',
				label: m.postmovo_analytics_posts_in_period(),
				value: compact(summary.published),
				change: moved(summary.published, before?.published, compact)
			},
			{
				id: 'best',
				label: m.postmovo_analytics_best_post(),
				value: best ? compact(best.engagement) : '',
				platform: best?.platform,
				note: best ? m.analytics_engagements() : undefined,
				onopen: best?.publication_id ? () => openPost(best.publication_id ?? '') : undefined
			}
		];
	});
	// A network may report a whole account, with what was posted elsewhere.
	const whole = $derived(
		filter.accountIds.length === 1 || accounts.length === 1
			? accountStats(accounts.find((account) => account.id === filter.accountIds[0]) ?? accounts[0])
			: null
	);

	let details = $state<PostDetails>();
	const openPost = (id: string, listed: string[] = [id]) => details?.open(id, listed);

	let reportOpen = $state(false);
	let exportOpen = $state(false);
	const kpis = $derived(summary ? headlines(summary) : []);
	const chosenNames = $derived(
		filter.accountIds.length && filter.accountIds.length < connected.length
			? filter.accountIds.map(accountName).filter(Boolean).join(', ')
			: m.postmovo_analytics_all_accounts()
	);
	const tagNames = $derived(
		tags
			.filter((tag) => filter.tags.includes(tag.id))
			.map((tag) => tag.name)
			.join(', ')
	);
	const report = $derived(
		reportContent({
			overview,
			kpis,
			posts: overview?.content ?? [],
			subtitle: [dates(days), chosenNames, tagNames && m.postmovo_report_tags({ tags: tagNames })]
				.filter(Boolean)
				.join(' · '),
			compared: previousDates
				? m.postmovo_insights_compared({ range: dates(days), previous: previousDates })
				: dates(days),
			accountName,
			formatDay
		})
	);
	const filename = $derived(days ? `analytics-${days.start}-${days.end}` : 'analytics');
	function downloadMarkdown() {
		const title = `${workspace?.name ?? m.common_analytics()} · ${m.common_analytics()}`;
		downloadBlob(
			new Blob([reportMarkdown(title, report)], { type: 'text/markdown' }),
			`${filename}.md`
		);
	}

	// Numbers come from an account, so without one the page is about connecting it.
	const standing = createChannelStanding(() => workspaceId);
	const quiet = $derived(standing.none || standing.unknown);
	// A first account counts as loading until the numbers include it.
	const loading = $derived(
		Boolean(workspaceId) &&
			!standing.none &&
			(overviewQuery.isPending || (overviewQuery.isFetching && accounts.length === 0))
	);
</script>

{#snippet exportItem(icon: 'file' | 'analytics' | 'code', name: string, hint: string)}
	<ThemeIcon role={icon} class="size-4" />
	<span class="grid min-w-0 flex-1">
		<span>{name}</span>
		<span class="text-xs text-muted-foreground">{hint}</span>
	</span>
{/snippet}

<PageContainer
	title={m.postmovo_analytics_posting()}
	themeIconRole="analytics"
	{loading}
	loadingLayout="list"
>
	{#snippet navigation()}
		{#if !quiet}
			<InsightsToolbar
				{filter}
				{rangeName}
				{days}
				today={() => dayInZone(new Date(), timeZone)}
				accounts={connected}
				{groups}
				{tags}
			>
				{#if overview}<SyncNote {workspaceId} {overview} canRefresh={canEdit} />{/if}
				<div class="ms-auto flex items-center gap-2">
					<ApiButton page="analytics" />
					<DropdownMenu.Root>
						<DropdownMenu.Trigger disabled={!overview}>
							{#snippet child({ props })}
								<Button {...props} variant="outline" data-testid="insights-export"
									>{m.common_export()}</Button
								>
							{/snippet}
						</DropdownMenu.Trigger>
						<DropdownMenu.Content align="end" class="w-72">
							<DropdownMenu.Item onSelect={() => (reportOpen = true)}>
								{@render exportItem('file', m.postmovo_report_pdf(), m.postmovo_report_pdf_hint())}
							</DropdownMenu.Item>
							<DropdownMenu.Item onSelect={() => (exportOpen = true)}>
								{@render exportItem(
									'analytics',
									m.postmovo_report_spreadsheet(),
									m.postmovo_report_spreadsheet_hint()
								)}
							</DropdownMenu.Item>
							<DropdownMenu.Item onSelect={downloadMarkdown}>
								{@render exportItem(
									'code',
									m.postmovo_report_markdown(),
									m.postmovo_report_markdown_hint()
								)}
							</DropdownMenu.Item>
						</DropdownMenu.Content>
					</DropdownMenu.Root>
					<ShareSummary
						accountId={filter.accountIds[0] ?? accounts[0]?.id ?? ''}
						heading={m.postmovo_insights_share_heading({ range: dates(days) })}
						lines={shareLines(kpis)}
						{canEdit}
					/>
				</div>
			</InsightsToolbar>
		{/if}
	{/snippet}

	{#if standing.none}
		<FirstChannel text={m.postmovo_first_channel_insights()} />
	{:else if overviewQuery.isError && !overview}
		<EmptyState
			themeIconRole="analytics"
			title={toUserMessage(overviewQuery.error, m.analytics_failed_load())}
			actionLabel={m.common_retry()}
			onAction={() => void overviewQuery.refetch()}
		/>
	{:else if overview && days}
		<!-- Until another choice has loaded, the numbers on screen are the old ones. -->
		<div
			data-slot="page-stack"
			class={[
				'transition-opacity',
				overviewQuery.isPlaceholderData && 'pointer-events-none opacity-50'
			]}
			aria-busy={overviewQuery.isPlaceholderData}
			data-testid="postmovo-insights"
		>
			<StatStrip {stats} testId="insights-kpi" />
			{#if whole}
				<PageNote>
					<span class="font-medium text-foreground">{m.postmovo_insights_whole_channel()}</span>
					{#if whole.start && whole.end}
						{dates({
							start: dayInZone(whole.start, timeZone),
							end: dayInZone(whole.end, timeZone)
						})}
						·
					{/if}
					{m.postmovo_insights_whole_channel_hint()}
				</PageNote>
				<StatStrip stats={whole.stats} testId="insights-whole" />
			{/if}
			<div data-slot="chart-grid">
				<PlatformCards days={posted} range={days} {rangeName} />
				<EngagementCard
					days={posted}
					range={days}
					{rangeName}
					watchTime={overview.summary.watch_time.measured > 0
						? overview.summary.watch_time.value
						: undefined}
				/>
				<TimingCards
					hours={breakdown?.hours ?? []}
					weekStartsOn={workspaceCtx.weekStartsOn}
					{accounts}
					shown={filter.accountIds}
					accountName={(account) => accountName(account.id)}
				/>
				{@render results('formats')}
			</div>
			{#if posted.length}
				<PlatformTable days={posted} onpick={(platform) => filter.set({ platform })} />
			{/if}
			<PostTable {workspaceId} {filters} {accountName} {formatDay} onopen={openPost} />
			<div data-slot="chart-grid">{@render results('habits')}</div>
		</div>
	{/if}
</PageContainer>

{#snippet results(part: 'formats' | 'habits')}
	{#if days}
		<ResultCards
			{part}
			days={posted}
			range={days}
			formats={breakdown?.formats ?? []}
			pace={breakdown?.pace ?? []}
			pacePosts={breakdown?.pace_posts ?? 0}
		/>
	{/if}
{/snippet}

<PostDetails bind:this={details} {workspaceId} {timeZone} canRefresh={canEdit} />
<ReportExportDialog
	bind:open={reportOpen}
	{workspaceId}
	defaultName={`${workspace?.name ?? m.common_analytics()} · ${dates(days)}`}
	{filename}
	content={report}
	showPerformance={(overview?.performance ?? []).length > 0}
/>
<AnalyticsExportDialog
	bind:open={exportOpen}
	{workspaceId}
	days={filter.range.days}
	from={filter.range.from}
	to={filter.range.to}
	rangeLabel={dates(days)}
	accountIds={filter.accountIds}
	tagIds={filter.tags}
	{timeZone}
	accounts={accounts.map(({ id, username, platform, avatar_url }) => ({
		id,
		username: accountName(id) || username,
		platform,
		avatar_url
	}))}
	metrics={overview?.content_metric_keys ?? []}
/>
