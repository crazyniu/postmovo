<script lang="ts">
	// Analytics, Inbox: how many comments came in and how they were answered,
	// over the same choices as the posts' numbers.
	import { createQuery } from '@tanstack/svelte-query';
	import { AreaChart, BarChart } from '@openpost/ui/components/charts';
	import EmptyState from '#lib/components/empty-state.svelte';
	import PageContainer from '#lib/components/page-container.svelte';
	import { toUserMessage } from '#lib/errors.ts';
	import { dotted, getLocaleTag } from '#lib/i18n.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
	import { getPlatformName, socialAccountName } from '#lib/utils.ts';
	import { createChannelStanding } from '../channels/channel-standing.svelte.ts';
	import FirstChannel from '../channels/first-channel.svelte';
	import ChartCard from '../kit/chart-card.svelte';
	import HeatLegend from '../kit/heat-legend.svelte';
	import HeatMap from '../kit/heat-map.svelte';
	import StatStrip from '../kit/stat-strip.svelte';
	import type { Stat } from '../kit/stats.ts';
	import PlatformTile from '../platform-tile.svelte';
	import { dayInZone } from '../publish/queue.ts';
	import { formatWait } from '../scorecard/scorecard.ts';
	import InboxChannelTable from './inbox-channel-table.svelte';
	import {
		inboxAnalyticsQueryOptions,
		inboxKeys,
		inboxNumber,
		inboxOverTime,
		inboxStep,
		responseSpans,
		type InboxKey
	} from './inbox-numbers.ts';
	import InsightsToolbar from './insights-toolbar.svelte';
	import { rangeDays } from './insights.ts';
	import {
		compact,
		dateRange,
		hourName,
		movedSince,
		rateText,
		shortHours,
		stepName,
		weekdayName
	} from './metrics.ts';
	import { createInsightsScope } from './scope.svelte.ts';
	import { followLinkWorkspace } from '../link-workspace.svelte.ts';

	followLinkWorkspace();

	const scope = createInsightsScope();
	const { filter } = scope;
	const { workspaceId, timeZone } = $derived(scope);
	const locale = getLocaleTag();

	const inboxQuery = createQuery(() => {
		const options = inboxAnalyticsQueryOptions(workspaceId, {
			...filter.range,
			accountIds: filter.accountIds
		});
		return { ...options, enabled: options.enabled && scope.ready };
	});
	const inbox = $derived(inboxQuery.data);
	const days = $derived(rangeDays(inbox?.range_start, inbox?.range_end, timeZone));

	const words = {
		received: { label: m.postmovo_analytics_received, icon: 'inbox' },
		replied: { label: m.postmovo_analytics_replied, icon: 'reply' },
		waiting: { label: m.postmovo_community_unanswered, icon: 'communications' },
		rate: { label: m.postmovo_analytics_response_rate, icon: 'check' }
	} as const satisfies Record<InboxKey, { label: () => string; icon: Stat['icon'] }>;
	const write = (key: InboxKey) => (key === 'rate' ? rateText : compact);
	let key = $state<InboxKey>('received');

	// The period before is as long and ends where this one starts.
	const before = $derived.by(() => {
		if (!inbox?.previous) return '';
		const start = Date.parse(inbox.range_start);
		const length = Date.parse(inbox.range_end) - start;
		return dateRange(
			rangeDays(new Date(start - length).toISOString(), inbox.range_start, timeZone)
		);
	});
	const stats = $derived.by((): Stat[] => {
		if (!inbox) return [];
		const { total, previous } = inbox;
		const counts = inboxKeys.map((id): Stat => {
			const now = inboxNumber(total, id);
			return {
				id,
				label: words[id].label(),
				icon: words[id].icon,
				value: now === null ? '' : write(id)(now),
				change: movedSince(
					{
						now,
						before: previous && inboxNumber(previous, id),
						better: id === 'waiting' ? 'less' : 'more'
					},
					before,
					write(id)
				)
			};
		});
		const median = total.median_response_minutes;
		return [
			...counts,
			{
				id: 'median',
				label: m.postmovo_analytics_response_median(),
				icon: 'time',
				value: median === undefined ? '' : formatWait(median),
				change: movedSince(
					{ now: median ?? null, before: previous?.median_response_minutes, better: 'less' },
					before,
					formatWait
				),
				fixed: true
			}
		];
	});

	const length = $derived(days ? inboxStep(days) : 'day');
	const steps = $derived(inbox && days ? inboxOverTime(inbox.days ?? [], days, length) : []);
	const quiet = $derived(!inbox?.total.received);
	const platforms = $derived(inbox?.platforms ?? []);
	const spans = $derived(responseSpans(inbox?.response_times ?? []));
	const spanName = ({ from, to }: { from: number; to?: number }) =>
		to === undefined
			? `> ${shortHours(from)}`
			: from === 0
				? `< ${shortHours(to)}`
				: `${shortHours(from)} – ${shortHours(to)}`;
	const perPlatform = m.postmovo_analytics_metric_per_platform({ metric: m.common_comments() });
	const color = 'var(--chart-1)';

	const channels = $derived(inbox?.channels ?? []);
	const hours = $derived(inbox?.hours ?? []);
	function channelOf(id: string) {
		const account = scope.accounts.find((candidate) => candidate.id === id);
		return {
			name: account ? socialAccountName(account) : m.postmovo_analytics_channel_gone(),
			platform: account?.platform ?? ''
		};
	}
	const weekdays = $derived(
		Array.from({ length: 7 }, (_, index) => (workspaceCtx.weekStartsOn + index) % 7)
	);
	const hourNames = Array.from({ length: 24 }, (_, hour) => hourName(hour));

	// Comments come from an account, so without one the page is about connecting it.
	const standing = createChannelStanding(() => workspaceId);
	const loading = $derived(Boolean(workspaceId) && !standing.none && inboxQuery.isPending);
</script>

{#snippet mark(row: { platform: string })}
	<PlatformTile platform={row.platform} glyph={11} class="size-4 rounded-[3px]" />
{/snippet}
{#snippet legend()}<HeatLegend />{/snippet}
{#snippet chart()}
	{#if quiet}
		<EmptyState
			variant="muted"
			themeIconRole="analytics"
			title={m.postmovo_analytics_nothing()}
			testid="inbox-numbers-empty"
		/>
	{:else}
		<AreaChart
			data={steps}
			x={(step) => stepName(step.start, length)}
			series={[
				{
					label: words[key].label(),
					value: (step) => inboxNumber(step.total, key) ?? Number.NaN,
					color
				}
			]}
			dots={steps.length <= 31}
			format={write(key)}
			height={280}
			{locale}
			ariaLabel={words[key].label()}
		/>
	{/if}
{/snippet}

<PageContainer title={m.common_inbox()} themeIconRole="analytics" {loading} loadingLayout="list">
	{#snippet navigation()}
		{#if !standing.none && !standing.unknown}
			<InsightsToolbar
				{filter}
				rangeName={scope.rangeName}
				{days}
				today={() => dayInZone(new Date(), timeZone)}
				accounts={scope.accounts}
				groups={scope.groups}
			/>
		{/if}
	{/snippet}

	{#if standing.none}
		<FirstChannel text={m.postmovo_first_channel_community()} />
	{:else if inboxQuery.isError && !inbox}
		<EmptyState
			themeIconRole="analytics"
			title={toUserMessage(inboxQuery.error, m.analytics_failed_load())}
			actionLabel={m.common_retry()}
			onAction={() => void inboxQuery.refetch()}
		/>
	{:else if inbox}
		<div
			data-slot="page-stack"
			class={[
				'transition-opacity',
				inboxQuery.isPlaceholderData && 'pointer-events-none opacity-50'
			]}
			aria-busy={inboxQuery.isPlaceholderData}
			data-testid="inbox-numbers"
		>
			<StatStrip
				{stats}
				chosen={key}
				onchoose={(id) => (key = inboxKeys.find((known) => known === id) ?? key)}
				{chart}
				testId="inbox-kpi"
			/>
			<div data-slot="chart-grid">
				<ChartCard title={perPlatform} empty={quiet} testId="inbox-platforms">
					<BarChart
						data={platforms}
						x={(row) => getPlatformName(row.platform)}
						xMark={mark}
						series={[{ label: m.common_comments(), value: 'received', color }]}
						labels
						format={compact}
						height={260}
						{locale}
						ariaLabel={perPlatform}
					/>
				</ChartCard>
				<ChartCard
					title={m.postmovo_analytics_response_time()}
					empty={inbox.total.replied === 0}
					emptyText={m.postmovo_analytics_no_replies()}
					testId="inbox-response-time"
				>
					<BarChart
						data={spans}
						x={spanName}
						series={[{ label: m.postmovo_analytics_replied(), value: 'replies', color }]}
						labels
						format={compact}
						height={260}
						{locale}
						ariaLabel={m.postmovo_analytics_response_time()}
					/>
				</ChartCard>
				<ChartCard
					title={m.postmovo_analytics_comments_arrive()}
					tools={quiet ? undefined : legend}
					empty={quiet}
					wide
					testId="inbox-hours"
				>
					<HeatMap
						label={m.postmovo_analytics_comments_arrive()}
						rows={weekdays.map(weekdayName)}
						columns={hourNames}
						cellAt={(row, hour) => {
							const found = hours.find(
								(cell) => cell.weekday === weekdays[row] && cell.hour === hour
							);
							return found && { ...found, value: found.received };
						}}
						cellLabel={(cell) =>
							dotted([
								`${weekdayName(cell.weekday)} ${hourNames[cell.hour] ?? ''}`,
								cell.received === 1
									? m.engagement_one_comment()
									: m.engagement_comment_count({ count: cell.received })
							])}
					/>
				</ChartCard>
			</div>
			{#if channels.length > 1}
				<InboxChannelTable
					rows={channels}
					{channelOf}
					onpick={(channel) => filter.set({ channel })}
				/>
			{/if}
		</div>
	{/if}
</PageContainer>
