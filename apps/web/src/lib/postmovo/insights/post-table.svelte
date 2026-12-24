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
	import { commentsHref } from '#lib/postmovo/community/comments-href.ts';
	import CommunityPostThumb from '#lib/postmovo/community/community-post-thumb.svelte';
	import AppSelect from '#lib/components/app-select.svelte';
	import Segmented from '../segmented.svelte';
	import { duplicatePublicationAsDraft } from '#lib/publications/post-actions.ts';
	import { openComposerDialog } from '#lib/postmovo/composer/composer-modal.ts';
	import { formatShare, numberLabel, shortNumber } from '../publish/number-labels.ts';
	import { contentNumbers, engagementRate, type PostNumbers } from '../publish/post-numbers.ts';
	import { dayInZone } from '../publish/queue.ts';
	import { previousPeriod, type RangeFilters } from './insights.ts';

	type Content = components['schemas']['ContentOverview'];
	type Sort = Extract<
		AnalyticsSort,
		'newest' | 'visibility' | 'likes' | 'comments' | 'engagement_rate'
	>;
	type Period = 'current' | 'previous';

	let {
		workspaceId,
		channel,
		filters,
		tagIds,
		days,
		timeZone,
		accountName,
		avatarUrl,
		canEdit,
		onopen
	}: {
		workspaceId: string;
		channel: string;
		filters: RangeFilters;
		tagIds: string[];
		/** The current period's first and last day, in the workspace's time zone. */
		days: { start: string; end: string } | null;
		timeZone: string;
		accountName: string;
		avatarUrl?: string | null;
		canEdit: boolean;
		/** Opens a post's details; the ids are the listed posts in order. */
		onopen: (publicationId: string, listed: string[]) => void;
	} = $props();

	const locale = getLocaleTag();
	let sort = $state<Sort>('visibility');
	let period = $state<Period>('current');

	const previous = $derived(days && previousPeriod(days.start, days.end));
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
	function openPost(item: Content) {
		if (!item.publication_id) return;
		onopen(
			item.publication_id,
			rows.flatMap((row) => row.publication_id ?? [])
		);
	}

	function longDate(day: string) {
		return new Date(`${day}T12:00:00Z`).toLocaleDateString(locale, {
			month: 'short',
			day: 'numeric',
			year: 'numeric',
			timeZone: 'UTC'
		});
	}
	const periodLabel = $derived.by(() => {
		const range = period === 'previous' && previous ? previous : days;
		return range
			? m.analytics_range_dates({ from: longDate(range.start), to: longDate(range.end) })
			: '';
	});

	function rateCell(numbers: PostNumbers) {
		const rate = engagementRate(numbers);
		return rate === undefined ? '–' : formatShare(rate);
	}
	function dateCell(value: string | undefined) {
		return value ? longDate(dayInZone(value, timeZone)) : '';
	}

	// shortLabel fits the two-column phone rows. Every row is of one network, so
	// the first tells whether it counts views or impressions.
	const columns = $derived<
		{
			sort: Sort;
			label: string;
			shortLabel?: string;
			value: (numbers: PostNumbers) => string;
		}[]
	>([
		{
			sort: 'visibility',
			label: numberLabel(rows[0] ? contentNumbers(rows[0]) : {}, 'seen'),
			value: (numbers) => shortNumber(numbers, 'seen')
		},
		{
			sort: 'likes',
			label: m.analytics_likes(),
			value: (numbers) => shortNumber(numbers, 'likes')
		},
		{
			sort: 'comments',
			label: m.common_comments(),
			value: (numbers) => shortNumber(numbers, 'comments')
		},
		{
			sort: 'engagement_rate',
			label: m.analytics_engagement_rate(),
			shortLabel: m.postmovo_insights_engagement_rate_short(),
			value: rateCell
		}
	]);

	const sortOptions = $derived([
		{ value: 'newest', label: m.common_newest() },
		...columns.map((column) => ({ value: column.sort, label: column.label }))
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
			const href = commentsHref({
				channel,
				publicationId: item.publication_id ?? '',
				renditionId: item.rendition_id
			});
			entries.push({
				kind: 'item',
				id: 'comments',
				label: m.postmovo_insights_open_comments(),
				icon: 'communications',
				run: () => void goto(href)
			});
		}
		if (canEdit && item.publication_id) {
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
		class="py-2 font-medium {align === 'end' ? 'ps-5 text-end whitespace-nowrap' : 'text-start'}"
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

{#snippet postName(item: Content, size = '')}
	{#if item.publication_id}
		<button
			type="button"
			class="line-clamp-2 rounded-sm text-start font-medium hover:underline focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none {size}"
			onclick={(event) => {
				event.stopPropagation();
				openPost(item);
			}}>{item.title || item.excerpt}</button
		>
	{:else}
		<p class="line-clamp-2 font-medium {size}">{item.title || item.excerpt}</p>
	{/if}
{/snippet}

<section
	class="rounded-xl border bg-card p-4"
	aria-labelledby="post-table-title"
	data-testid="post-table"
>
	<div class="flex flex-wrap items-start gap-3">
		<div class="min-w-0 flex-1">
			<h2 id="post-table-title" class="font-semibold">{m.postmovo_insights_post_table()}</h2>
			{#if periodLabel}<p class="text-sm text-muted-foreground">{periodLabel}</p>{/if}
		</div>
		{#if previous}
			<Segmented
				fill
				value={period}
				options={[
					{ value: 'current', label: m.postmovo_insights_this_period() },
					{ value: 'previous', label: m.postmovo_insights_previous_period() }
				]}
				label={m.postmovo_insights_post_table()}
				onchange={(value) => (period = value)}
			/>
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
					{@const numbers = contentNumbers(item)}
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
							{@render postName(item, 'text-sm')}
							<p class="text-xs text-muted-foreground">{dateCell(item.published_at)}</p>
							<dl class="mt-1.5 grid grid-cols-2 gap-x-3 gap-y-0.5 text-xs">
								{#each columns as column (column.sort)}
									<div class="flex min-w-0 gap-1">
										<dt class="truncate text-muted-foreground">
											{column.shortLabel ?? column.label}
										</dt>
										<dd class="tabular-nums {sort === column.sort ? 'font-semibold' : ''}">
											{column.value(numbers)}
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
							{@render sortHeader(column.label, column.sort, 'end')}
						{/each}
						<th scope="col" class="w-12 py-2 text-end font-medium">
							<span class="sr-only">{m.common_actions()}</span>
						</th>
					</tr>
				</thead>
				<tbody>
					{#each rows as item, index (`${item.rendition_id ?? item.publication_id}:${index}`)}
						{@const numbers = contentNumbers(item)}
						<tr
							class={[
								'border-b last:border-0',
								item.publication_id && 'cursor-pointer hover:bg-muted/40'
							]}
							onclick={() => openPost(item)}
							data-testid="post-table-row"
						>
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
										{@render postName(item)}
										<p class="text-xs text-muted-foreground">{dateCell(item.published_at)}</p>
									</div>
								</div>
							</td>
							{#each columns as column (column.sort)}
								<td
									class="py-2.5 ps-5 text-end whitespace-nowrap tabular-nums {sort === column.sort
										? 'font-semibold'
										: ''}">{column.value(numbers)}</td
								>
							{/each}
							<td class="py-2.5 text-end" onclick={(event) => event.stopPropagation()}>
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
