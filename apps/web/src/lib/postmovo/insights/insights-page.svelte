<script lang="ts">
	// PostMovo fork: Buffer's Insights over upstream's analytics overview.
	// Takeaways, the range and channel, a summary with two trends, the top
	// posts and how each channel did. Upstream's Analytics stays for admins.
	import SaveViewButton from '#lib/postmovo/views/save-view-button.svelte';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { createInfiniteQuery, createQuery } from '@tanstack/svelte-query';
	import {
		analyticsOverviewQueryOptions,
		analyticsQueryKeys,
		workspaceAccountsQueryOptions
	} from '@openpost/query-catalog';
	import { Button } from '@openpost/ui/components/button';
	import { Input } from '@openpost/ui/components/input';
	import * as DropdownMenu from '@openpost/ui/components/dropdown-menu';
	import * as Popover from '@openpost/ui/components/popover';
	import { downloadBlob } from '#lib/download-blob.ts';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import type { ThemeIconRole } from '@openpost/ui/themes/index';
	import { client } from '#lib/api/client.ts';
	import type { components } from '#lib/api/types.js';
	import { resolveAppPath } from '#lib/app-path.ts';
	import { analyticsMetricLabel } from '#lib/analytics-metric-label.ts';
	import AnalyticsExportDialog from '#lib/components/analytics-export-dialog.svelte';
	import AnalyticsPerformanceChart from '#lib/components/analytics-performance-chart.svelte';
	import AppSelect from '#lib/components/app-select.svelte';
	import EmptyState from '#lib/components/empty-state.svelte';
	import PageContainer from '#lib/components/page-container.svelte';
	import Segmented from '../segmented.svelte';
	import SocialAccountAvatar from '#lib/components/social-account-avatar.svelte';
	import { toUserMessage } from '#lib/errors.ts';
	import { getLocaleTag } from '#lib/i18n.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { analyticsQueryAPI } from '#lib/query/analytics.ts';
	import { queryAPI } from '#lib/query/api.ts';
	import { queryClient } from '#lib/query/client.ts';
	import { inboxUnreadQueryOptions, inboxUnreadTotal } from '#lib/query/inbox.ts';
	import { ui } from '#lib/stores/ui.svelte.ts';
	import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
	import { showToast } from '#lib/toast.ts';
	import { formatSocialAccountName, getPlatformName, socialAccountName } from '#lib/utils.ts';
	import { createChannelStanding } from '#lib/postmovo/channels/channel-standing.svelte.ts';
	import FirstChannel from '#lib/postmovo/channels/first-channel.svelte';
	import { tagsQueryOptions } from '#lib/postmovo/tags/api.ts';
	import TagFilter from '#lib/postmovo/tags/tag-filter.svelte';
	import { dayInZone } from '../publish/queue.ts';
	import ReportExportDialog from './report-export-dialog.svelte';
	import { reportMarkdown } from './report-markdown.ts';
	import type { ReportContent } from './report-pdf.ts';
	import { formatWatchTime } from '../watch-time.ts';
	import PostDetails from './post-details.svelte';
	import PostTable from './post-table.svelte';
	import ShareSummary from './share-summary.svelte';
	import TopPostCard from './top-post-card.svelte';
	import {
		channelNumbers,
		engagementRate,
		previousPeriod,
		rangeDays,
		rangeFilters,
		rangeFromURL,
		type InsightsRange
	} from './insights.ts';

	type Content = components['schemas']['ContentOverview'];
	type MetricSummary = components['schemas']['MetricSummary'];
	type TopSort = 'engagement' | 'visibility';

	const workspace = $derived(workspaceCtx.currentWorkspace);
	const workspaceId = $derived(workspace?.id ?? '');
	const canEdit = $derived(Boolean(workspace?.can_edit));
	const locale = getLocaleTag();
	const timeZone = $derived(workspaceCtx.settings.timezone || 'UTC');

	const selection = $derived(rangeFromURL(page.url));
	const filters = $derived(rangeFilters(selection, timeZone));
	const channel = $derived(page.url.searchParams.get('channel') ?? '');
	const tagsQuery = createQuery(() => tagsQueryOptions(workspaceId));
	const tagFilter = $derived((page.url.searchParams.get('tags') ?? '').split(',').filter(Boolean));
	let topSort = $state<TopSort>('engagement');

	const overviewQuery = createInfiniteQuery(() =>
		analyticsOverviewQueryOptions(analyticsQueryAPI, workspaceId, {
			...filters,
			accountId: channel,
			tagIds: tagFilter,
			sort: topSort,
			limit: channel || tagFilter.length ? 20 : 5
		})
	);
	const unreadQuery = createQuery(() => inboxUnreadQueryOptions(workspaceId));
	const overview = $derived(overviewQuery.data?.pages[0]);
	const content = $derived((overviewQuery.data?.pages ?? []).flatMap((part) => part.content ?? []));
	const accounts = $derived(overview?.accounts ?? []);
	const accountByID = $derived(new Map(accounts.map((account) => [account.id, account])));
	const summary = $derived(overview?.summary);
	const performance = $derived(overview?.performance ?? []);
	const toAnswer = $derived(inboxUnreadTotal(unreadQuery.data));

	// The report knows accounts by their username; the list has their names.
	function accountLabel(
		account: { username: string; platform: string; id?: string; account_id?: string } | undefined
	) {
		if (!account) return '';
		const id = account.id ?? account.account_id;
		const listed = channelsQuery.data?.find((item) => item.id === id);
		return listed
			? socialAccountName(listed)
			: formatSocialAccountName(account.username, account.platform);
	}

	// Ranges and the channel live in the URL, so a reload keeps the view.
	function hrefWith(changes: [string, string][]) {
		const url = new URL(page.url.href);
		for (const [key, value] of changes) {
			if (value) url.searchParams.set(key, value);
			else url.searchParams.delete(key);
		}
		return resolveAppPath(`/insights${url.search}`);
	}
	function rangeHref(range: InsightsRange) {
		return hrefWith([
			['range', range === '30' ? '' : range],
			['from', ''],
			['to', '']
		]);
	}
	function selectChannel(value: string) {
		void goto(hrefWith([['channel', value]]), { replace: true, reset: false });
	}
	function selectTags(ids: string[]) {
		void goto(hrefWith([['tags', ids.join(',')]]), { replace: true, reset: false });
	}
	const ranges: { id: Exclude<InsightsRange, 'custom'>; label: () => string }[] = [
		{ id: '7', label: () => m.analytics_range_days({ days: 7 }) },
		{ id: '30', label: () => m.analytics_range_days({ days: 30 }) },
		{ id: 'mtd', label: m.analytics_month_to_date }
	];

	let customOpen = $state(false);
	let customFrom = $state('');
	let customTo = $state('');
	const today = () => dayInZone(new Date(), timeZone);
	const customValid = $derived(
		Boolean(customFrom && customTo && customFrom <= customTo && customTo <= today())
	);
	function openCustom(open: boolean) {
		if (open) {
			customFrom = selection.from || days?.start || '';
			customTo = selection.to || days?.end || today();
		}
		customOpen = open;
	}
	function applyCustom() {
		if (!customValid) return;
		customOpen = false;
		void goto(
			hrefWith([
				['range', 'custom'],
				['from', customFrom],
				['to', customTo]
			]),
			{ replace: true, reset: false }
		);
	}

	// Before the report is back, the sidebar's channels name the chosen one.
	const channelsQuery = createQuery(() => workspaceAccountsQueryOptions(queryAPI, workspaceId));
	const channelOptions = $derived([
		{ value: '', label: m.postmovo_publish_all_channels() },
		...(overview
			? accounts
			: (channelsQuery.data ?? []).map((account) => ({
					id: account.id,
					username: account.account_username,
					platform: account.platform
				}))
		).map((account) => ({ value: account.id, label: accountLabel(account) }))
	]);

	// A day of a chart, written YYYY-MM-DD.
	function shortDate(day: string) {
		return new Date(day).toLocaleDateString(locale, {
			month: 'short',
			day: 'numeric',
			timeZone: 'UTC'
		});
	}
	function longDate(day: string) {
		return new Date(`${day}T12:00:00Z`).toLocaleDateString(locale, {
			month: 'short',
			day: 'numeric',
			year: 'numeric',
			timeZone: 'UTC'
		});
	}
	// The day a post went out in the workspace's time zone.
	function sentDate(at: string | undefined) {
		return at ? shortDate(dayInZone(at, timeZone)) : '';
	}
	const days = $derived(rangeDays(overview?.range_start, overview?.range_end, timeZone));
	const rangeLabel = $derived(
		days ? m.analytics_range_dates({ from: longDate(days.start), to: longDate(days.end) }) : ''
	);
	const comparedLabel = $derived.by(() => {
		if (!days) return '';
		const previous = previousPeriod(days.start, days.end);
		if (!previous) return rangeLabel;
		return m.postmovo_insights_compared({
			range: rangeLabel,
			previous: m.analytics_range_dates({
				from: longDate(previous.start),
				to: longDate(previous.end)
			})
		});
	});

	const numberFormat = new Intl.NumberFormat(locale, { notation: 'compact' });
	function formatNumber(value: number) {
		return numberFormat.format(value);
	}
	function measuredValue(metric: MetricSummary | undefined) {
		return metric && metric.measured > 0 ? formatNumber(metric.value) : '';
	}
	function formatRate(rate: number | null) {
		return rate === null ? '' : `${rate.toFixed(rate < 10 ? 2 : 1)}%`;
	}
	// Views are what the network counts: impressions on X or LinkedIn.
	function viewsOf(item: Content) {
		return item.visibility?.value;
	}
	function countOf(value: number | undefined) {
		return value === undefined ? '' : formatNumber(value);
	}

	type Kpi = { key: string; label: string; value: string; delta?: number };
	const kpis = $derived<Kpi[]>(
		summary
			? [
					{ key: 'posts', label: m.common_posts(), value: formatNumber(summary.published) },
					{
						key: 'followers',
						label: m.analytics_summary_followers(),
						value: measuredValue(summary.followers),
						delta: summary.followers.measured > 0 ? summary.followers.delta : undefined
					},
					{
						key: 'engagement',
						label: m.analytics_summary_engagement(),
						value: measuredValue(summary.engagement)
					},
					{ key: 'views', label: m.analytics_views(), value: measuredValue(summary.visibility) },
					{ key: 'reach', label: m.common_reach(), value: measuredValue(summary.reach) },
					{
						key: 'rate',
						label: m.analytics_engagement_rate(),
						value: formatRate(engagementRate(summary.rated_engagement, summary.visibility))
					},
					// Numbers only some networks report join when one did.
					...(summary.shares.measured > 0
						? [
								{
									key: 'shares',
									label: m.common_shares(),
									value: formatNumber(summary.shares.value)
								}
							]
						: []),
					...(summary.watch_time.measured > 0
						? [
								{
									key: 'watch',
									label: m.analytics_watch_time(),
									value: formatWatchTime(summary.watch_time.value)
								}
							]
						: [])
				]
			: []
	);

	// Takeaways name something to do next, from what the overview already knows.
	type Takeaway = {
		key: string;
		icon: ThemeIconRole;
		title: string;
		body: string;
		action: string;
		href: string;
		newPost?: boolean;
		/** The post the words are from. */
		postId?: string;
	};
	const best = $derived(
		(overview?.highlights ?? []).find((item) => item.engagement > 0) ??
			content.find((item) => item.engagement > 0)
	);
	const needsReconnect = $derived(
		accounts.find(
			(account) =>
				(account.missing_account_scopes ?? []).length > 0 ||
				(account.missing_content_scopes ?? []).length > 0
		)
	);
	const takeaways = $derived<Takeaway[]>([
		...(toAnswer > 0
			? [
					{
						key: 'comments',
						icon: 'communications' as const,
						title: m.postmovo_insights_take_comments_title(),
						body: m.postmovo_home_unanswered({ count: toAnswer }),
						action: m.postmovo_insights_take_comments_action(),
						href: '/community'
					}
				]
			: []),
		...(best && canEdit
			? [
					{
						key: 'best',
						icon: 'sparkles' as const,
						title: m.postmovo_insights_take_best_title(),
						body: best.title || best.excerpt,
						action: m.common_create_post(),
						href: '/',
						newPost: true,
						postId: best.publication_id
					}
				]
			: []),
		...(needsReconnect
			? [
					{
						key: 'reconnect',
						icon: 'unlink' as const,
						title: m.postmovo_insights_take_reconnect({
							channel: accountLabel(needsReconnect)
						}),
						body: getPlatformName(needsReconnect.platform),
						action: m.video_editor_gate_reconnect_cta(),
						href: `/connections?account_id=${encodeURIComponent(needsReconnect.id)}`
					}
				]
			: [])
	]);
	function followTakeaway(event: MouseEvent, takeaway: Takeaway) {
		if (takeaway.newPost && !ui.startNewPost()) event.preventDefault();
	}

	let refreshing = $state(false);
	async function refresh() {
		if (!workspaceId || refreshing) return;
		refreshing = true;
		try {
			const { data, error } = await client.POST('/analytics/refresh', {
				body: { workspace_id: workspaceId }
			});
			if (error || !data) throw error ?? new Error(m.analytics_refresh_failed());
			void queryClient.invalidateQueries({ queryKey: analyticsQueryKeys.all(workspaceId) });
			showToast(m.analytics_refresh_queued({ count: data.queued }), 'success');
		} catch (error) {
			showToast(toUserMessage(error, m.analytics_refresh_failed()), 'error');
		} finally {
			refreshing = false;
		}
	}

	let postDetails = $state<PostDetails>();
	let exportOpen = $state(false);
	const exportAccounts = $derived(
		accounts.map(({ id, username, platform, avatar_url }) => ({
			id,
			username,
			platform,
			avatar_url
		}))
	);

	const selectedAccount = $derived(channel ? accountByID.get(channel) : undefined);
	const wholeChannel = $derived(
		channelNumbers(selectedAccount ?? (accounts.length === 1 ? accounts[0] : undefined))
	);

	// The PDF and Markdown reports print the view on screen.
	let reportOpen = $state(false);
	const tagNames = $derived(
		(tagsQuery.data ?? []).filter((tag) => tagFilter.includes(tag.id)).map((tag) => tag.name)
	);
	const reportSubtitle = $derived(
		[
			rangeLabel,
			selectedAccount ? accountLabel(selectedAccount) : m.postmovo_publish_all_channels(),
			tagNames.length ? m.postmovo_report_tags({ tags: tagNames.join(', ') }) : ''
		]
			.filter(Boolean)
			.join(' · ')
	);
	const reportFilename = $derived(days ? `insights-${days.start}-${days.end}` : 'insights');
	const reportContent = $derived<ReportContent>({
		subtitle: reportSubtitle,
		compared: comparedLabel,
		labels: {
			summary: selectedAccount ? accountLabel(selectedAccount) : m.postmovo_insights_summary(),
			top: selectedAccount ? m.common_posts() : m.analytics_top_posts(),
			performance: m.postmovo_report_section_performance(),
			views: m.analytics_views(),
			engagement: m.analytics_summary_engagement(),
			notAvailable: m.common_not_available(),
			noData: m.analytics_waiting_description(),
			page: (current, total) => m.postmovo_report_page({ page: current, total })
		},
		kpis: kpis.map((kpi) => ({
			label: kpi.label,
			value: kpi.value,
			delta: kpi.delta
				? `${kpi.delta > 0 ? '+' : '−'}${formatNumber(Math.abs(kpi.delta))}`
				: undefined
		})),
		series: [
			{ label: m.analytics_views(), points: overview?.trends?.visibility ?? [] },
			{ label: m.analytics_summary_followers(), points: overview?.trends?.followers ?? [] }
		].map((series) => ({
			label: series.label,
			points: series.points.map((point) => ({ date: shortDate(point.date), value: point.value }))
		})),
		posts: content.map((item) => ({
			meta: `${accountLabel(accountByID.get(item.account_id)) || getPlatformName(item.platform)} · ${sentDate(item.published_at)}`,
			text: item.title || item.excerpt,
			views: countOf(viewsOf(item)) || '–',
			engagement: formatNumber(item.engagement)
		})),
		table: {
			head: [
				m.common_channel(),
				m.common_posts(),
				m.analytics_summary_followers(),
				m.analytics_summary_engagement(),
				m.analytics_views(),
				m.analytics_engagement_rate()
			],
			rows: channel
				? []
				: performance.map((row) => ({
						cells: [
							accountLabel(row),
							formatNumber(row.published),
							row.followers === undefined ? '–' : formatNumber(row.followers),
							measuredValue(row.engagement) || '–',
							measuredValue(row.visibility) || '–',
							formatRate(engagementRate(row.rated_engagement, row.visibility)) || '–'
						]
					}))
		}
	});
	function downloadMarkdown() {
		const title = `${workspace?.name ?? m.common_analytics()} · ${m.common_analytics()}`;
		downloadBlob(
			new Blob([reportMarkdown(title, reportContent)], { type: 'text/markdown' }),
			`${reportFilename}.md`
		);
	}

	// Numbers come from a channel, so without one the page is about connecting it.
	const standing = createChannelStanding(() => workspaceId);
	const frameQuiet = $derived(standing.none || standing.unknown);
	// A first channel counts as loading until the numbers include it.
	const initialLoading = $derived(
		Boolean(workspaceId) &&
			!standing.none &&
			(overviewQuery.isPending || (overviewQuery.isFetching && accounts.length === 0))
	);
	const loadError = $derived(
		overviewQuery.isError && !overviewQuery.data
			? toUserMessage(overviewQuery.error, m.analytics_failed_load())
			: ''
	);
</script>

{#snippet kpiTile(kpi: Kpi)}
	<div class="rounded-xl border bg-card p-4" data-testid="insights-kpi-{kpi.key}">
		<p class="text-sm text-muted-foreground">{kpi.label}</p>
		{#if kpi.value}
			<p class="mt-2 text-xl font-semibold tabular-nums">
				{kpi.value}
				{#if kpi.delta}
					<span
						class={[
							'ms-1 text-xs font-semibold',
							kpi.delta > 0 ? 'text-success-foreground' : 'text-destructive'
						]}
					>
						{kpi.delta > 0 ? '+' : '−'}{formatNumber(Math.abs(kpi.delta))}
					</span>
				{/if}
			</p>
		{:else}
			<p class="mt-2 text-xl font-semibold text-muted-foreground" title={m.common_not_available()}>
				<span aria-hidden="true">–</span><span class="sr-only">{m.common_not_available()}</span>
			</p>
		{/if}
	</div>
{/snippet}

{#snippet sectionTitle(title: string, subtitle: string)}
	<div class="min-w-0">
		<h2 class="font-semibold">{title}</h2>
		{#if subtitle}<p class="text-sm text-muted-foreground">{subtitle}</p>{/if}
	</div>
{/snippet}

{#snippet titleTools()}
	<SaveViewButton />
{/snippet}

{#snippet headerActions()}
	{#if canEdit}
		<Button
			variant="outline"
			disabled={refreshing || accounts.length === 0}
			onclick={() => void refresh()}
		>
			<ThemeIcon role="refresh" class="size-4" />
			<span class="max-sm:sr-only">{m.common_refresh()}</span>
		</Button>
	{/if}
	<DropdownMenu.Root>
		<DropdownMenu.Trigger disabled={!overview || accounts.length === 0}>
			{#snippet child({ props })}
				<Button {...props} variant="outline" data-testid="insights-export">
					<ThemeIcon role="download" class="size-4" />
					<span class="max-sm:sr-only">{m.common_export()}</span>
					<ThemeIcon role="chevron-down" class="size-3.5 max-sm:hidden" />
				</Button>
			{/snippet}
		</DropdownMenu.Trigger>
		<DropdownMenu.Content align="end" class="w-72">
			<DropdownMenu.Item onSelect={() => (reportOpen = true)}>
				<ThemeIcon role="file" class="size-4" />
				<span class="grid min-w-0 flex-1">
					<span>{m.postmovo_report_pdf()}</span>
					<span class="text-xs text-muted-foreground">{m.postmovo_report_pdf_hint()}</span>
				</span>
			</DropdownMenu.Item>
			<DropdownMenu.Item onSelect={() => (exportOpen = true)}>
				<ThemeIcon role="analytics" class="size-4" />
				<span class="grid min-w-0 flex-1">
					<span>{m.postmovo_report_spreadsheet()}</span>
					<span class="text-xs text-muted-foreground">{m.postmovo_report_spreadsheet_hint()}</span>
				</span>
			</DropdownMenu.Item>
			<DropdownMenu.Item onSelect={downloadMarkdown}>
				<ThemeIcon role="code" class="size-4" />
				<span class="grid min-w-0 flex-1">
					<span>{m.postmovo_report_markdown()}</span>
					<span class="text-xs text-muted-foreground">{m.postmovo_report_markdown_hint()}</span>
				</span>
			</DropdownMenu.Item>
		</DropdownMenu.Content>
	</DropdownMenu.Root>
{/snippet}

<PageContainer
	title={m.common_analytics()}
	themeIconRole="analytics"
	headerActionLayout="inline"
	loading={initialLoading}
	loadingLayout="list"
	trailing={frameQuiet ? undefined : titleTools}
	actions={frameQuiet ? undefined : headerActions}
>
	{#snippet navigation()}
		{#if !frameQuiet}
			<div class="flex flex-wrap items-center gap-2">
				<div class="flex max-w-full flex-wrap items-center gap-2">
					<Segmented
						value={selection.range}
						options={ranges.map((range) => ({
							value: range.id,
							label: range.label(),
							href: rangeHref(range.id)
						}))}
						label={m.analytics_range_label()}
					/>
					<Popover.Root open={customOpen} onOpenChange={openCustom}>
						<Popover.Trigger>
							{#snippet child({ props })}
								<Button
									{...props}
									variant={selection.range === 'custom' ? 'secondary' : 'ghost'}
									class="whitespace-nowrap"
								>
									<ThemeIcon role="calendar" class="size-4" />
									{selection.range === 'custom' ? rangeLabel : m.analytics_range_custom()}
								</Button>
							{/snippet}
						</Popover.Trigger>
						<Popover.Content align="start" collisionPadding={8} class="w-72 space-y-3">
							<form
								class="space-y-3"
								onsubmit={(event) => {
									event.preventDefault();
									applyCustom();
								}}
							>
								<label class="block text-sm">
									{m.common_from()}
									<Input type="date" bind:value={customFrom} max={today()} class="mt-1" />
								</label>
								<label class="block text-sm">
									{m.media_to()}
									<Input type="date" bind:value={customTo} max={today()} class="mt-1" />
								</label>
								{#if customFrom && customTo && !customValid}
									<p class="text-xs text-destructive">{m.analytics_range_invalid()}</p>
								{/if}
								<Button type="submit" variant="focal" size="sm" disabled={!customValid}
									>{m.media_apply()}</Button
								>
							</form>
						</Popover.Content>
					</Popover.Root>
				</div>
				<div class="flex w-full items-center gap-2 sm:ms-auto sm:w-auto">
					<TagFilter tags={tagsQuery.data ?? []} selected={tagFilter} onchange={selectTags} />
					<AppSelect
						value={channel}
						options={channelOptions}
						ariaLabel={m.postmovo_sidebar_channels()}
						class="min-w-0 flex-1 sm:w-56 sm:flex-none"
						onValueChange={selectChannel}
					/>
				</div>
			</div>
		{/if}
	{/snippet}

	{#if standing.none}
		<FirstChannel text={m.postmovo_first_channel_insights()} />
	{:else}
		{@render report()}
	{/if}
</PageContainer>

<PostDetails bind:this={postDetails} {workspaceId} {timeZone} canRefresh={canEdit} />

{#snippet report()}
	<!-- Until a new channel, tag or range has loaded, the numbers on screen are the old ones. -->
	<div
		class={[
			'flex flex-col gap-8 transition-opacity',
			overviewQuery.isPlaceholderData && 'pointer-events-none opacity-50'
		]}
		aria-busy={overviewQuery.isPlaceholderData}
		data-testid="postmovo-insights"
	>
		{#if loadError}
			<EmptyState
				themeIconRole="analytics"
				title={loadError}
				actionLabel={m.common_refresh()}
				onAction={() => void overviewQuery.refetch()}
			/>
		{:else if overview}
			{#if takeaways.length > 0}
				<section aria-labelledby="insights-takeaways">
					<h2 id="insights-takeaways" class="mb-3 font-semibold">
						{m.postmovo_insights_takeaways()}
					</h2>
					<div class="grid grid-cols-[repeat(auto-fill,minmax(min(18rem,100%),1fr))] gap-3">
						{#each takeaways as takeaway (takeaway.key)}
							<div class="flex flex-col gap-2 rounded-xl border bg-card p-4">
								<p class="flex items-center gap-2 font-medium">
									<ThemeIcon role={takeaway.icon} class="size-4 text-primary" />{takeaway.title}
								</p>
								<div class="flex-1 text-sm text-muted-foreground">
									{#if takeaway.postId}
										{@const postId = takeaway.postId}
										<button
											type="button"
											class="line-clamp-2 rounded-sm text-start hover:underline focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
											onclick={() => postDetails?.open(postId, [postId])}>{takeaway.body}</button
										>
									{:else}
										<p class="line-clamp-2">{takeaway.body}</p>
									{/if}
								</div>
								<div>
									<Button
										variant="outline"
										size="sm"
										href={resolveAppPath(takeaway.href)}
										onclick={(event: MouseEvent) => followTakeaway(event, takeaway)}
										>{takeaway.action}</Button
									>
								</div>
							</div>
						{/each}
					</div>
				</section>
			{/if}

			<section aria-labelledby="insights-summary">
				<div class="flex items-start gap-3">
					<div id="insights-summary" class="min-w-0 flex-1">
						{@render sectionTitle(
							selectedAccount ? accountLabel(selectedAccount) : m.postmovo_insights_summary(),
							comparedLabel
						)}
					</div>
					<ShareSummary
						accountId={channel || accounts[0]?.id || ''}
						heading={m.postmovo_insights_share_heading({ range: rangeLabel })}
						lines={kpis.map((kpi) => ({
							label: kpi.label,
							value:
								kpi.delta !== undefined && kpi.delta !== 0
									? `${kpi.value} (${kpi.delta > 0 ? '+' : '−'}${formatNumber(Math.abs(kpi.delta))})`
									: kpi.value
						}))}
						{canEdit}
					/>
				</div>
				<div class="mt-3 grid grid-cols-2 gap-3 sm:grid-cols-3 lg:grid-cols-6">
					{#each kpis as kpi (kpi.key)}
						{@render kpiTile(kpi)}
					{/each}
				</div>
				<div class="mt-3 grid grid-cols-1 gap-3 lg:grid-cols-2">
					<div class="min-w-0 rounded-xl border bg-card p-4">
						<p class="mb-3 text-sm text-muted-foreground">{m.analytics_views()}</p>
						<AnalyticsPerformanceChart
							points={overview.trends?.visibility ?? []}
							metric="views"
							label={m.analytics_views()}
							emptyLabel={m.analytics_no_daily_changes()}
							otherLabel={m.analytics_other_networks()}
							formatValue={formatNumber}
							formatDate={shortDate}
						/>
					</div>
					<div class="min-w-0 rounded-xl border bg-card p-4">
						<p class="mb-3 text-sm text-muted-foreground">{m.analytics_summary_followers()}</p>
						<AnalyticsPerformanceChart
							points={overview.trends?.followers ?? []}
							followerSeries={overview.follower_series ?? []}
							metric="followers"
							label={m.analytics_summary_followers()}
							emptyLabel={m.analytics_no_daily_changes()}
							otherLabel={m.analytics_other_accounts()}
							formatValue={formatNumber}
							formatDate={shortDate}
						/>
					</div>
				</div>
			</section>

			{#if wholeChannel}
				<section aria-labelledby="insights-channel" data-testid="insights-channel-numbers">
					<div id="insights-channel">
						{@render sectionTitle(
							m.postmovo_insights_whole_channel(),
							wholeChannel.start && wholeChannel.end
								? m.analytics_range_dates({
										from: longDate(dayInZone(wholeChannel.start, timeZone)),
										to: longDate(dayInZone(wholeChannel.end, timeZone))
									})
								: ''
						)}
					</div>
					<div class="mt-3 grid grid-cols-2 gap-3 md:grid-cols-4">
						{#each wholeChannel.numbers as number (number.key)}
							{@render kpiTile({
								key: number.key,
								label: analyticsMetricLabel(number.key),
								value:
									number.unit === 'milliseconds'
										? formatWatchTime(number.value)
										: formatNumber(number.value)
							})}
						{/each}
					</div>
					<p class="mt-3 text-sm text-muted-foreground">
						{m.postmovo_insights_whole_channel_hint()}
					</p>
				</section>
			{/if}

			{#if channel}
				<PostTable
					{workspaceId}
					{channel}
					{filters}
					tagIds={tagFilter}
					{days}
					{timeZone}
					accountName={accountLabel(selectedAccount)}
					avatarUrl={selectedAccount?.avatar_url}
					{canEdit}
					onopen={(id, listed) => postDetails?.open(id, listed)}
				/>
			{:else}
				<section aria-labelledby="insights-top">
					<div class="flex flex-wrap items-start gap-3">
						<div id="insights-top" class="flex-1">
							{@render sectionTitle(
								selectedAccount ? m.common_posts() : m.analytics_top_posts(),
								rangeLabel
							)}
						</div>
						<Segmented
							value={topSort}
							options={[
								{ value: 'engagement', label: m.analytics_summary_engagement() },
								{ value: 'visibility', label: m.analytics_views() }
							]}
							label={m.common_sort_by()}
							onchange={(value) => (topSort = value)}
						/>
					</div>
					{#if content.length === 0}
						<p class="mt-4 text-sm text-muted-foreground">{m.analytics_waiting_description()}</p>
					{:else}
						<ol class="mt-3 grid grid-cols-1 gap-3 sm:grid-cols-2 lg:grid-cols-5">
							{#each content as item, index (`${item.account_id}:${item.rendition_id ?? item.title}:${index}`)}
								{@const account = accountByID.get(item.account_id)}
								<TopPostCard
									rank={index + 1}
									value={topSort === 'visibility'
										? countOf(viewsOf(item)) || '–'
										: formatNumber(item.engagement)}
									valueLabel={topSort === 'visibility'
										? m.analytics_views()
										: m.analytics_summary_engagement()}
									{workspaceId}
									platform={item.platform}
									accountName={accountLabel(account)}
									avatarUrl={account?.avatar_url}
									date={sentDate(item.published_at)}
									text={item.title || item.excerpt}
									publicationId={item.publication_id ?? ''}
									postKey={item.rendition_id || item.publication_id || ''}
									url={item.external_url ?? ''}
									onopen={() =>
										postDetails?.open(
											item.publication_id ?? '',
											content.flatMap((post) => post.publication_id ?? [])
										)}
								/>
							{/each}
						</ol>
						{#if channel && overviewQuery.hasNextPage}
							<div class="flex justify-center pt-2">
								<Button
									variant="outline"
									disabled={overviewQuery.isFetchingNextPage}
									onclick={() => void overviewQuery.fetchNextPage()}>{m.common_load_more()}</Button
								>
							</div>
						{/if}
					{/if}
				</section>
			{/if}

			{#if !channel && performance.length > 0}
				<section aria-labelledby="insights-performance">
					<div id="insights-performance">
						{@render sectionTitle(m.theme_preview_tables_eyebrow(), comparedLabel)}
					</div>
					<div class="mt-3 overflow-x-auto rounded-xl border bg-card px-4 py-1">
						<table class="w-full min-w-[36rem] text-sm">
							<thead>
								<tr class="border-b text-start text-xs text-muted-foreground">
									<th class="py-2 text-start font-medium">{m.common_channel()}</th>
									<th class="py-2 text-end font-medium">{m.common_posts()}</th>
									<th class="py-2 text-end font-medium">{m.analytics_summary_followers()}</th>
									<th class="py-2 text-end font-medium">{m.analytics_summary_engagement()}</th>
									<th class="py-2 text-end font-medium">{m.analytics_views()}</th>
									<th class="py-2 text-end font-medium">{m.analytics_engagement_rate()}</th>
								</tr>
							</thead>
							<tbody>
								{#each performance as row (row.account_id)}
									<tr class="border-b last:border-0">
										<td class="py-2">
											<a
												href={hrefWith([['channel', row.account_id]])}
												class="flex items-center gap-2 rounded-sm hover:underline focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
											>
												<SocialAccountAvatar
													name={accountLabel(row)}
													platform={row.platform}
													avatarUrl={row.avatar_url}
													size="sm"
												/>
												{accountLabel(row)}
											</a>
										</td>
										<td class="py-2 text-end tabular-nums">{formatNumber(row.published)}</td>
										<td class="py-2 text-end tabular-nums">
											{row.followers === undefined ? '–' : formatNumber(row.followers)}
											{#if row.follower_delta}
												<span
													class={[
														'ms-1 text-xs font-semibold',
														row.follower_delta > 0 ? 'text-success-foreground' : 'text-destructive'
													]}
													>{row.follower_delta > 0 ? '+' : '−'}{formatNumber(
														Math.abs(row.follower_delta)
													)}</span
												>
											{/if}
										</td>
										<td class="py-2 text-end tabular-nums"
											>{measuredValue(row.engagement) || '–'}</td
										>
										<td class="py-2 text-end tabular-nums"
											>{measuredValue(row.visibility) || '–'}</td
										>
										<td class="py-2 text-end tabular-nums"
											>{formatRate(engagementRate(row.rated_engagement, row.visibility)) || '–'}</td
										>
									</tr>
								{/each}
							</tbody>
						</table>
					</div>
				</section>
			{/if}
		{/if}
	</div>
{/snippet}

<ReportExportDialog
	bind:open={reportOpen}
	{workspaceId}
	defaultName={`${workspace?.name ?? m.common_analytics()} · ${rangeLabel}`}
	filename={reportFilename}
	content={reportContent}
	showPerformance={!channel && performance.length > 0}
/>

<AnalyticsExportDialog
	bind:open={exportOpen}
	{workspaceId}
	days={filters.days}
	from={filters.from}
	to={filters.to}
	{rangeLabel}
	accountIds={channel ? [channel] : []}
	tagIds={tagFilter}
	{timeZone}
	accounts={exportAccounts}
	metrics={overview?.content_metric_keys ?? []}
/>
