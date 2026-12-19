<script lang="ts">
	// PostMovo fork: Buffer's per-post table on a channel's Insights. Every post
	// in the period with its frame and numbers; a column header sorts by it.
	import { createInfiniteQuery } from '@tanstack/svelte-query';
	import { analyticsOverviewQueryOptions, type AnalyticsSort } from '@openpost/query-catalog';
	import { goto } from '$app/navigation';
	import type { components } from '#lib/api/types.js';
	import { client } from '#lib/api/client.ts';
	import { analyticsQueryAPI } from '#lib/query/analytics.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { getLocaleTag } from '#lib/i18n.ts';
	import { resolveAppPath } from '#lib/app-path.ts';
	import { getPlatformName } from '#lib/utils.ts';
	import { showToast } from '#lib/toast.ts';
	import { toUserMessage } from '#lib/errors.ts';
	import { Button } from '@openpost/ui/components/button';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import OverflowMenu from '#lib/components/overflow-menu.svelte';
	import ObjectMenuEntries, {
		type ObjectMenuEntry
	} from '#lib/components/object-menu-entries.svelte';
	import CommunityPostThumb from '#lib/postmovo/community/community-post-thumb.svelte';
	import AppSelect from '#lib/components/app-select.svelte';
	import { duplicatePublicationAsDraft } from '#lib/publications/post-actions.ts';
	import { openComposerDialog } from '#lib/postmovo/composer/composer-modal.ts';
	import { previousPeriod, type RangeFilters } from './insights.ts';

	type Content = components['schemas']['ContentOverview'];
	type Sort = Extract<AnalyticsSort, 'newest' | 'views' | 'likes' | 'comments' | 'engagement_rate'>;
	type Period = 'current' | 'previous';

	let {
		workspaceId,
		channel,
		filters,
		tagIds,
		rangeStart,
		rangeEnd,
		accountName,
		avatarUrl
	}: {
		workspaceId: string;
		channel: string;
		filters: RangeFilters;
		tagIds: string[];
		/** The current period, as the overview reports it. */
		rangeStart?: string;
		rangeEnd?: string;
		accountName: string;
		avatarUrl?: string | null;
	} = $props();

	const locale = getLocaleTag();
	let sort = $state<Sort>('views');
	let period = $state<Period>('current');

	const previous = $derived(
		rangeStart && rangeEnd ? previousPeriod(rangeStart.slice(0, 10), rangeEnd.slice(0, 10)) : null
	);
	const periodFilters = $derived<RangeFilters>(
		period === 'previous' && previous
			? { days: 0, from: previous.start, to: previous.end }
			: filters
	);
	const query = createInfiniteQuery(() =>
		analyticsOverviewQueryOptions(analyticsQueryAPI, workspaceId, {
			...periodFilters,
			accountId: channel,
			tagIds,
			sort,
			limit: 25
		})
	);
	const rows = $derived((query.data?.pages ?? []).flatMap((part) => part.content ?? []));
	const total = $derived(query.data?.pages[0]?.content_total ?? rows.length);

	function longDate(value: string) {
		return new Date(`${value.slice(0, 10)}T12:00:00Z`).toLocaleDateString(locale, {
			month: 'short',
			day: 'numeric',
			year: 'numeric',
			timeZone: 'UTC'
		});
	}
	const periodLabel = $derived.by(() => {
		const range =
			period === 'previous' && previous
				? { from: previous.start, to: previous.end }
				: rangeStart && rangeEnd
					? { from: rangeStart, to: rangeEnd }
					: null;
		return range
			? m.analytics_range_dates({ from: longDate(range.from), to: longDate(range.to) })
			: '';
	});

	const count = new Intl.NumberFormat(locale, { notation: 'compact' });
	const percent = new Intl.NumberFormat(locale, { style: 'percent', maximumFractionDigits: 1 });
	function views(item: Content) {
		return item.metrics?.views;
	}
	function numberCell(value: number | undefined) {
		return value === undefined ? '–' : count.format(value);
	}
	function rateCell(item: Content) {
		const seen = views(item);
		return seen ? percent.format(item.engagement / seen) : '–';
	}
	function dateCell(value: string | undefined) {
		return value ? longDate(value) : '';
	}

	// shortLabel fits the two-column phone rows.
	const columns: {
		sort: Sort;
		label: () => string;
		shortLabel?: () => string;
		value: (item: Content) => string;
	}[] = [
		{ sort: 'views', label: m.analytics_views, value: (item) => numberCell(views(item)) },
		{
			sort: 'likes',
			label: m.analytics_likes,
			value: (item) => numberCell(item.metrics?.likes)
		},
		{
			sort: 'comments',
			label: m.common_comments,
			value: (item) => numberCell(item.metrics?.comments)
		},
		{
			sort: 'engagement_rate',
			label: m.analytics_engagement_rate,
			shortLabel: m.postmovo_insights_engagement_rate_short,
			value: rateCell
		}
	];

	const sortOptions = $derived([
		{ value: 'newest', label: m.common_newest() },
		...columns.map((column) => ({ value: column.sort, label: column.label() }))
	]);
	function sortFrom(value: string): Sort {
		return columns.find((column) => column.sort === value)?.sort ?? 'newest';
	}

	let duplicating = $state('');
	async function duplicate(item: Content) {
		const id = item.publication_id;
		if (!id || duplicating) return;
		duplicating = id;
		try {
			const { data, error } = await client.GET('/publications/{id}', {
				params: { path: { id } }
			});
			if (error || !data) {
				showToast(toUserMessage(error, m.publication_copy_failed()), 'error');
				return;
			}
			const outcome = await duplicatePublicationAsDraft(data, {
				idempotencyKey: crypto.randomUUID()
			});
			if (outcome.status === 'failed') showToast(outcome.message, 'error');
			if (outcome.status === 'created') {
				await openComposerDialog(
					resolveAppPath(`/publications/${encodeURIComponent(outcome.draft.id)}`)
				);
			}
		} finally {
			duplicating = '';
		}
	}

	function menuEntries(item: Content): ObjectMenuEntry[] {
		const entries: ObjectMenuEntry[] = [];
		const url = item.external_url;
		if (url) {
			entries.push({
				kind: 'item',
				id: 'view',
				label: m.publication_view_on_platform({ platform: getPlatformName(item.platform) }),
				icon: 'external-link',
				run: () => void window.open(url, '_blank', 'noopener,noreferrer')
			});
		}
		if (item.rendition_id) {
			const params = new URLSearchParams({
				channel,
				show: 'all',
				post: item.rendition_id
			});
			entries.push({
				kind: 'item',
				id: 'comments',
				label: m.postmovo_insights_open_comments(),
				icon: 'communications',
				run: () => void goto(resolveAppPath(`/community?${params}`))
			});
		}
		if (item.publication_id) {
			entries.push({
				kind: 'item',
				id: 'duplicate',
				label: m.publication_menu_duplicate(),
				icon: 'copy',
				disabled: duplicating !== '',
				reason: duplicating ? m.common_loading() : undefined,
				run: () => void duplicate(item)
			});
		}
		return entries;
	}
</script>

{#snippet sortHeader(label: string, key: Sort, align: 'start' | 'end')}
	<th
		scope="col"
		class="py-2 font-medium {align === 'end' ? 'text-end' : 'text-start'}"
		aria-sort={sort === key ? 'descending' : 'none'}
	>
		<button
			type="button"
			class="inline-flex items-center gap-1 rounded-sm hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none {sort ===
			key
				? 'text-foreground'
				: ''}"
			onclick={() => (sort = key)}
			data-testid="post-table-sort-{key}"
		>
			{label}
			{#if sort === key}<ThemeIcon role="arrow-down" class="size-3.5" />{/if}
		</button>
	</th>
{/snippet}

<section
	class="rounded-lg border bg-card p-4"
	aria-labelledby="post-table-title"
	data-testid="post-table"
>
	<div class="flex flex-wrap items-start gap-3">
		<div class="min-w-0 flex-1">
			<h2 id="post-table-title" class="font-semibold">{m.postmovo_insights_post_table()}</h2>
			{#if periodLabel}<p class="text-sm text-muted-foreground">{periodLabel}</p>{/if}
		</div>
		{#if previous}
			<div
				class="inline-flex w-full rounded-md border bg-muted/40 p-0.5 sm:w-auto"
				role="group"
				aria-label={m.postmovo_insights_post_table()}
			>
				{#each [{ id: 'current', label: m.postmovo_insights_this_period() }, { id: 'previous', label: m.postmovo_insights_previous_period() }] as option (option.id)}
					<button
						type="button"
						class="flex-1 rounded px-3 py-1 text-sm sm:flex-none {period === option.id
							? 'bg-background font-medium shadow-xs'
							: 'text-muted-foreground hover:text-foreground'}"
						aria-pressed={period === option.id}
						onclick={() => (period = option.id === 'previous' ? 'previous' : 'current')}
						>{option.label}</button
					>
				{/each}
			</div>
		{/if}
	</div>

	{#if query.isPending}
		<p class="mt-4 text-sm text-muted-foreground" role="status">{m.common_loading()}</p>
	{:else if query.isError}
		<p class="mt-4 text-sm text-destructive">
			{toUserMessage(query.error, m.load_failed_analytics())}
		</p>
	{:else if rows.length === 0}
		<p class="mt-4 text-sm text-muted-foreground">{m.analytics_waiting_description()}</p>
	{:else}
		<!-- Phones get one row per post with every number; the table needs width. -->
		<div class="mt-3 sm:hidden">
			<AppSelect
				value={sort}
				options={sortOptions}
				ariaLabel={m.common_sort_by()}
				class="h-11 w-full"
				onValueChange={(value) => (sort = sortFrom(value))}
			/>
			<ol class="mt-2 divide-y">
				{#each rows as item, index (`${item.rendition_id ?? item.publication_id}:${index}`)}
					<li class="flex items-start gap-3 py-3" data-testid="post-table-item">
						<span class="w-6 shrink-0 pt-1 text-sm text-muted-foreground tabular-nums"
							>#{index + 1}</span
						>
						<CommunityPostThumb
							{workspaceId}
							publicationId={item.publication_id ?? ''}
							name={accountName}
							platform={item.platform}
							{avatarUrl}
						/>
						<div class="min-w-0 flex-1">
							<p class="line-clamp-2 text-sm font-medium">{item.title || item.excerpt}</p>
							<p class="text-xs text-muted-foreground">{dateCell(item.published_at)}</p>
							<dl class="mt-1.5 grid grid-cols-2 gap-x-3 gap-y-0.5 text-xs">
								{#each columns as column (column.sort)}
									<div class="flex min-w-0 gap-1">
										<dt class="truncate text-muted-foreground">
											{(column.shortLabel ?? column.label)()}
										</dt>
										<dd class="tabular-nums {sort === column.sort ? 'font-semibold' : ''}">
											{column.value(item)}
										</dd>
									</div>
								{/each}
							</dl>
						</div>
						{#if menuEntries(item).length > 0}
							<OverflowMenu label={m.common_actions()}>
								{#snippet items()}
									<ObjectMenuEntries kind="dropdown" entries={menuEntries(item)} />
								{/snippet}
							</OverflowMenu>
						{/if}
					</li>
				{/each}
			</ol>
		</div>
		<div class="mt-3 overflow-x-auto max-sm:hidden">
			<table class="w-full min-w-[44rem] text-sm">
				<thead>
					<tr class="border-b text-xs text-muted-foreground">
						<th scope="col" class="w-8 py-2"><span class="sr-only">#</span></th>
						{@render sortHeader(
							m.postmovo_insights_posts_count({ count: total }),
							'newest',
							'start'
						)}
						{#each columns as column (column.sort)}
							{@render sortHeader(column.label(), column.sort, 'end')}
						{/each}
						<th scope="col" class="w-12 py-2 text-end font-medium">
							<span class="sr-only">{m.common_actions()}</span>
						</th>
					</tr>
				</thead>
				<tbody>
					{#each rows as item, index (`${item.rendition_id ?? item.publication_id}:${index}`)}
						<tr class="border-b last:border-0" data-testid="post-table-row">
							<td class="py-2.5 text-muted-foreground tabular-nums">#{index + 1}</td>
							<td class="py-2.5 pe-4">
								<div class="flex min-w-0 items-center gap-3">
									<CommunityPostThumb
										{workspaceId}
										publicationId={item.publication_id ?? ''}
										name={accountName}
										platform={item.platform}
										{avatarUrl}
									/>
									<div class="min-w-0">
										<p class="line-clamp-2 font-medium">{item.title || item.excerpt}</p>
										<p class="text-xs text-muted-foreground">{dateCell(item.published_at)}</p>
									</div>
								</div>
							</td>
							{#each columns as column (column.sort)}
								<td
									class="py-2.5 text-end tabular-nums {sort === column.sort ? 'font-semibold' : ''}"
									>{column.value(item)}</td
								>
							{/each}
							<td class="py-2.5 text-end">
								{#if menuEntries(item).length > 0}
									<OverflowMenu label={m.common_actions()}>
										{#snippet items()}
											<ObjectMenuEntries kind="dropdown" entries={menuEntries(item)} />
										{/snippet}
									</OverflowMenu>
								{/if}
							</td>
						</tr>
					{/each}
				</tbody>
			</table>
		</div>
		{#if query.hasNextPage}
			<div class="flex justify-center pt-3">
				<Button
					variant="outline"
					disabled={query.isFetchingNextPage}
					onclick={() => void query.fetchNextPage()}>{m.common_load_more()}</Button
				>
			</div>
		{/if}
	{/if}
</section>
