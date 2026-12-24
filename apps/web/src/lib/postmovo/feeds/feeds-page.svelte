<script lang="ts">
	// The newest stories of the feeds the workspace follows. A story becomes an
	// idea or a post; the feed that is shown is in the address.
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { createInfiniteQuery, createQuery } from '@tanstack/svelte-query';
	import { Button } from '@openpost/ui/components/button';
	import { Skeleton } from '@openpost/ui/components/skeleton';
	import * as Toolbar from '@openpost/ui/components/toolbar';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import DestructiveConfirmDialog from '#lib/components/destructive-confirm-dialog.svelte';
	import EmptyState from '#lib/components/empty-state.svelte';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import PageContainer from '#lib/components/page-container.svelte';
	import type { DestructiveActionOutcome } from '#lib/destructive-action-outcome.ts';
	import { toUserMessage } from '#lib/errors.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { formatActivityTime } from '#lib/relative-time.ts';
	import { saveNote } from '#lib/scratchpad/client.ts';
	import { showToast } from '#lib/toast.ts';
	import CreateTabs from '../create/create-tabs.svelte';
	import DataTable from '../kit/data-table.svelte';
	import LoadMore from '../kit/load-more.svelte';
	import MoreMenu from '../kit/more-menu.svelte';
	import PickMenu from '../kit/pick-menu.svelte';
	import type { TableColumn } from '../kit/table.ts';
	import { serverWords } from '../server-words.ts';
	import { openComposerWith } from '../templates/open-composer.ts';
	import SaveViewButton from '../views/save-view-button.svelte';
	import AddFeedDrawer from './add-feed-drawer.svelte';
	import {
		addFeed,
		feedItemsQueryOptions,
		feedsQueryOptions,
		refreshFeed,
		removeFeed,
		type Feed,
		type FeedItem
	} from './api.ts';
	import CuratedFeeds from './curated-feeds.svelte';
	import { feedKey } from './curated.ts';

	let { workspaceId }: { workspaceId: string } = $props();

	const feedsQuery = createQuery(() => feedsQueryOptions(workspaceId));
	const feeds = $derived(feedsQuery.data ?? []);
	const followed = $derived(new Set(feeds.map((feed) => feedKey(feed.url))));
	const feedByID = $derived(new Map(feeds.map((feed) => [feed.id, feed])));
	// The chosen feed lives in the URL; a removed feed falls back to all.
	const feedParam = $derived(page.url.searchParams.get('feed') ?? '');
	const selected = $derived(feedByID.get(feedParam));
	const itemsQuery = createInfiniteQuery(() =>
		feedItemsQueryOptions(workspaceId, selected?.id ?? '')
	);
	// New items push older ones onto the next page, so one can come twice.
	const items = $derived([
		...new Map((itemsQuery.data?.pages ?? []).flat().map((item) => [item.id, item])).values()
	]);
	const total = $derived(feeds.reduce((sum, feed) => sum + feed.item_count, 0));

	function showFeed(id: string) {
		const url = new URL(page.url.href);
		if (id) url.searchParams.set('feed', id);
		else url.searchParams.delete('feed');
		void goto(`${url.pathname}${url.search}`, { replace: true, reset: false });
	}
	const feedOptions = $derived([
		{ value: '', label: m.postmovo_feeds_all(), count: total },
		...feeds.map((feed) => ({ value: feed.id, label: feedName(feed), count: feed.item_count }))
	]);
	function feedName(feed: Feed) {
		return feed.title || new URL(feed.url).host;
	}

	let addOpen = $state(false);
	let adding = $state('');
	async function follow(url: string) {
		adding = url;
		try {
			const feed = await addFeed(workspaceId, url);
			addOpen = false;
			if (feed) showFeed(feed.id);
		} finally {
			adding = '';
		}
	}
	/** One of the suggestions on the empty page, which has no form to say what failed. */
	function followSuggested(url: string) {
		if (adding) return;
		void follow(url).catch((cause) =>
			showToast(toUserMessage(cause, m.postmovo_feeds_add_failed()), 'error')
		);
	}

	let busy = $state('');
	async function run(key: string, action: () => Promise<void>) {
		if (busy) return;
		busy = key;
		try {
			await action();
		} catch (cause) {
			showToast(toUserMessage(cause, m.postmovo_feeds_failed()), 'error');
		} finally {
			busy = '';
		}
	}
	function check(feed: Feed) {
		void run(`refresh:${feed.id}`, async () => {
			await refreshFeed(workspaceId, feed.id);
			showToast(m.postmovo_feeds_refreshed(), 'success');
		});
	}
	function saveIdea(item: FeedItem) {
		void run(`idea:${item.id}`, async () => {
			await saveNote({
				workspace_id: workspaceId,
				text: item.title,
				draft_text: item.url,
				source_url: item.url,
				source_excerpt: item.excerpt,
				source_author: feedOf(item)
			});
			showToast(m.postmovo_feeds_saved(), 'success');
		});
	}
	function createPost(item: FeedItem) {
		void run(`post:${item.id}`, () =>
			openComposerWith([item.title, item.url].filter(Boolean).join('\n\n'))
		);
	}

	let removing = $state.raw<Feed>();
	let removeOpen = $state(false);
	async function confirmRemove(): Promise<DestructiveActionOutcome> {
		const feed = removing;
		if (!feed) return { ok: false };
		try {
			await removeFeed(workspaceId, feed.id);
			showFeed('');
			return { ok: true };
		} catch (cause) {
			return { ok: false, message: toUserMessage(cause, m.postmovo_feeds_failed()) };
		}
	}

	const feedOf = (item: FeedItem) => {
		const feed = feedByID.get(item.feed_id);
		return feed ? feedName(feed) : '';
	};
	const columns = $derived<TableColumn<FeedItem>[]>([
		{ id: 'story', label: m.workflows_sample_title(), cell: story, fill: true, min: '20rem' },
		...(selected ? [] : [{ id: 'feed', label: m.preview_feeds(), cell: feedCell }]),
		{
			id: 'date',
			label: m.workflows_date_only(),
			text: (item) => (item.published_at ? formatActivityTime(item.published_at) : '–')
		},
		{ id: 'use', label: m.common_actions(), cell: use, end: true }
	]);
</script>

{#snippet story(item: FeedItem)}
	{#if item.url}
		<a
			href={item.url}
			target="_blank"
			rel="noopener noreferrer"
			dir="auto"
			class="block truncate font-medium hover:underline">{item.title || item.url}</a
		>
	{:else}
		<p dir="auto" class="truncate font-medium">{item.title}</p>
	{/if}
	{#if item.excerpt}
		<p dir="auto" class="truncate text-muted-foreground">{item.excerpt}</p>
	{/if}
{/snippet}
{#snippet feedCell(item: FeedItem)}<span class="block max-w-40 truncate">{feedOf(item)}</span
	>{/snippet}
{#snippet use(item: FeedItem)}
	<span class="inline-flex gap-1">
		<Button variant="outline" size="sm" disabled={Boolean(busy)} onclick={() => saveIdea(item)}
			>{m.postmovo_feeds_save_idea()}</Button
		>
		<Button variant="outline" size="sm" disabled={Boolean(busy)} onclick={() => createPost(item)}
			>{m.common_create_post()}</Button
		>
	</span>
{/snippet}

<PageContainer
	title={m.common_create()}
	themeIconRole="idea"
	loading={Boolean(workspaceId) && feedsQuery.isPending}
	loadingLayout="list"
>
	{#snippet navigation()}
		<Toolbar.Root data-testid="feeds-toolbar">
			<CreateTabs active="feeds" />
			{#if feeds.length}
				<Toolbar.Fill>
					<PickMenu
						label={m.preview_feeds()}
						value={selected?.id ?? ''}
						options={feedOptions}
						onpick={showFeed}
						align="start"
						testId="feeds-pick"
					/>
				</Toolbar.Fill>
				{#if selected}
					{@const feed = selected}
					{#if feed.fetched_at}
						<span class="text-muted-foreground"
							>{m.links_updated({ time: formatActivityTime(feed.fetched_at) })}</span
						>
					{/if}
					<Button variant="outline" disabled={Boolean(busy)} onclick={() => check(feed)}>
						<ThemeIcon role="refresh" class="size-4" />{m.common_refresh()}
					</Button>
					<SaveViewButton />
					<MoreMenu
						label={m.common_actions_for({ name: feedName(feed) })}
						actions={[
							{
								id: 'remove',
								label: m.postmovo_feeds_remove(),
								icon: 'delete',
								destructive: true,
								run: () => {
									removing = feed;
									removeOpen = true;
								}
							}
						]}
					/>
				{/if}
				<Button variant="focal" onclick={() => (addOpen = true)}>
					<ThemeIcon role="add" class="size-4" />{m.postmovo_feeds_add()}
				</Button>
			{/if}
		</Toolbar.Root>
	{/snippet}

	<div data-slot="page-stack">
		{#if feedsQuery.error}
			<InlineNotice
				tone="error"
				message={toUserMessage(feedsQuery.error, m.postmovo_feeds_load_failed())}
			>
				{#snippet actions()}
					<Button variant="outline" onclick={() => void feedsQuery.refetch()}
						>{m.common_retry()}</Button
					>
				{/snippet}
			</InlineNotice>
		{:else if !feeds.length}
			<EmptyState
				themeIconRole="publications"
				title={m.postmovo_feeds_empty()}
				description={m.postmovo_feeds_empty_hint()}
				actionLabel={m.postmovo_feeds_add()}
				onAction={() => (addOpen = true)}
				primary
				size="lg"
			/>
			<CuratedFeeds {followed} {adding} onadd={followSuggested} />
		{:else}
			{#if selected?.last_error}
				<InlineNotice
					tone="warning"
					message={m.postmovo_feeds_last_error({ reason: serverWords(selected.last_error) })}
				/>
			{/if}
			{#if itemsQuery.isPending}
				<Skeleton class="h-60 w-full" />
			{:else if itemsQuery.error && !items.length}
				<InlineNotice
					tone="error"
					message={toUserMessage(itemsQuery.error, m.postmovo_feeds_load_failed())}
				>
					{#snippet actions()}
						<Button variant="outline" onclick={() => void itemsQuery.refetch()}
							>{m.common_retry()}</Button
						>
					{/snippet}
				</InlineNotice>
			{:else}
				<DataTable
					label={m.preview_feeds()}
					rows={items}
					{columns}
					rowId={(item) => item.id}
					rowName={(item) => item.title || item.url}
					empty={m.postmovo_feeds_no_items()}
					testId="feeds-table"
				/>
				<LoadMore
					more={itemsQuery.hasNextPage}
					loading={itemsQuery.isFetchingNextPage}
					onmore={() => void itemsQuery.fetchNextPage()}
				/>
			{/if}
		{/if}
	</div>
</PageContainer>

<AddFeedDrawer bind:open={addOpen} {followed} {adding} onadd={follow} />

<DestructiveConfirmDialog
	bind:open={removeOpen}
	title={m.postmovo_feeds_remove_title({ name: removing ? feedName(removing) : '' })}
	description={m.postmovo_feeds_remove_description()}
	confirmLabel={m.postmovo_feeds_remove()}
	onConfirm={confirmRemove}
/>
