<script lang="ts">
	// The posts of the period, the best first. A column's head sorts by it, a row
	// opens the post's details.
	import { createInfiniteQuery } from '@tanstack/svelte-query';
	import { analyticsOverviewQueryOptions, type AnalyticsSort } from '@openpost/query-catalog';
	import { Button } from '@openpost/ui/components/button';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import type { components } from '#lib/api/types.js';
	import { m } from '#lib/paraglide/messages.js';
	import { analyticsQueryAPI } from '#lib/query/analytics.ts';
	import DataTable from '../kit/data-table.svelte';
	import type { TableColumn } from '../kit/table.ts';
	import PlatformTile from '../platform-tile.svelte';
	import { shortNumber } from '../publish/number-labels.ts';
	import { contentNumbers, engagementRate, type PostNumbers } from '../publish/post-numbers.ts';
	import { postListSize, type InsightsFilters } from './insights.ts';
	import { compact, metricLabel, rateText } from './metrics.ts';

	type Content = components['schemas']['ContentOverview'];
	let {
		workspaceId,
		filters,
		accountName,
		formatDay,
		onopen
	}: {
		workspaceId: string;
		filters: InsightsFilters;
		accountName: (accountId: string) => string;
		formatDay: (at: string) => string;
		/** Opens a post's details; the ids are the listed posts in order. */
		onopen: (publicationId: string, listed: string[]) => void;
	} = $props();

	let sort = $state<AnalyticsSort>('engagement');
	const query = createInfiniteQuery(() =>
		analyticsOverviewQueryOptions(analyticsQueryAPI, workspaceId, {
			...filters,
			sort,
			limit: postListSize
		})
	);
	const rows = $derived((query.data?.pages ?? []).flatMap((part) => part.content ?? []));

	const idOf = (row: Content) => row.rendition_id || row.publication_id || row.title;
	const nameOf = (row: Content) => row.title || row.excerpt || m.common_untitled_post();
	function open(row: Content) {
		if (!row.publication_id) return;
		onopen(
			row.publication_id,
			rows.flatMap((other) => other.publication_id ?? [])
		);
	}

	const sorted = (by: AnalyticsSort) => ({ on: sort === by, run: () => (sort = by) });
	const number = (key: keyof PostNumbers & ('views' | 'impressions' | 'reach')) => ({
		id: key,
		label: metricLabel(key),
		text: (row: Content) => shortNumber(contentNumbers(row), key),
		end: true,
		width: '13%'
	});
	const columns = $derived<TableColumn<Content>[]>([
		{
			id: 'post',
			label: m.common_post(),
			cell: post,
			fill: true,
			min: '18rem',
			sort: sorted('newest')
		},
		{
			id: 'engagement',
			label: m.analytics_summary_engagement(),
			text: (row) => compact(row.engagement),
			end: true,
			width: '13%',
			sort: sorted('engagement')
		},
		{ ...number('views'), sort: sorted('visibility') },
		number('impressions'),
		number('reach'),
		{
			id: 'rate',
			label: m.analytics_engagement_rate(),
			text: (row) => {
				const rate = engagementRate(contentNumbers(row));
				return rate === undefined ? '–' : rateText(rate * 100);
			},
			end: true,
			width: '13%',
			sort: sorted('engagement_rate')
		},
		{ id: 'open', label: '', cell: arrow }
	]);
</script>

{#snippet post(row: Content)}
	<button
		type="button"
		class="flex w-full min-w-0 items-center gap-2 rounded-sm text-start focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
		onclick={() => open(row)}
	>
		<PlatformTile platform={row.platform} glyph={12} class="size-4.5 shrink-0 rounded-sm" />
		<span class="min-w-0 flex-1">
			<span dir="auto" class="block truncate">{nameOf(row)}</span>
			<span class="block truncate text-muted-foreground"
				>{accountName(row.account_id)} · {formatDay(row.published_at)}</span
			>
		</span>
	</button>
{/snippet}
{#snippet arrow()}
	<ThemeIcon role="chevron-right" class="size-4 text-muted-foreground" />
{/snippet}

<div
	class={['transition-opacity', query.isPlaceholderData && 'opacity-50']}
	aria-busy={query.isPlaceholderData}
>
	<DataTable
		label={m.analytics_top_posts()}
		{rows}
		{columns}
		rowId={idOf}
		rowName={nameOf}
		onopen={open}
		empty={m.postmovo_analytics_nothing()}
		testId="insights-posts"
		rowTestId="insights-post"
	/>
	{#if query.hasNextPage}
		<div class="mt-3 flex justify-center">
			<Button
				variant="outline"
				disabled={query.isFetchingNextPage}
				onclick={() => void query.fetchNextPage()}>{m.common_load_more()}</Button
			>
		</div>
	{/if}
</div>
