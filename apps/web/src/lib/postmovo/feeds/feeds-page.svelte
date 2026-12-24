<script lang="ts">
	// PostMovo fork: Create › Feeds, Buffer's feed reader. The workspace's
	// feeds sit beside their newest stories; a story becomes an idea or a post.
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { createInfiniteQuery, createQuery } from '@tanstack/svelte-query';
	import { Button } from '@openpost/ui/components/button';
	import * as Dialog from '@openpost/ui/components/dialog';
	import { Input } from '@openpost/ui/components/input';
	import { Label } from '@openpost/ui/components/label';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import AppSelect from '#lib/components/app-select.svelte';
	import DestructiveConfirmDialog from '#lib/components/destructive-confirm-dialog.svelte';
	import EmptyState from '#lib/components/empty-state.svelte';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import PageContainer from '#lib/components/page-container.svelte';
	import SaveViewButton from '#lib/postmovo/views/save-view-button.svelte';
	import type { DestructiveActionOutcome } from '#lib/destructive-action-outcome.ts';
	import { toUserMessage } from '#lib/errors.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { formatActivityTime } from '#lib/relative-time.ts';
	import { saveNote } from '#lib/scratchpad/client.ts';
	import { showToast } from '#lib/toast.ts';
	import CreateTabs from '../create/create-tabs.svelte';
	import { serverWords } from '../server-words.ts';
	import CuratedFeeds from './curated-feeds.svelte';
	import { feedKey } from './curated.ts';
	import { openComposerWith } from '../templates/open-composer.ts';
	import {
		addFeed,
		feedItemsQueryOptions,
		feedsQueryOptions,
		refreshFeed,
		removeFeed,
		type Feed,
		type FeedItem
	} from './api.ts';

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

	function feedHref(id: string) {
		const url = new URL(page.url.href);
		if (id) url.searchParams.set('feed', id);
		else url.searchParams.delete('feed');
		return `${url.pathname}${url.search}`;
	}
	const feedOptions = $derived([
		{ value: '', label: `${m.postmovo_feeds_all()} (${total})` },
		...feeds.map((feed) => ({ value: feed.id, label: `${feedName(feed)} (${feed.item_count})` }))
	]);
	const feedEntries = $derived([
		{ id: '', name: m.postmovo_feeds_all(), count: total },
		...feeds.map((feed) => ({ id: feed.id, name: feedName(feed), count: feed.item_count }))
	]);
	function feedName(feed: Feed) {
		return feed.title || new URL(feed.url).host;
	}

	// Adding a feed reads it at once, so a wrong address fails in the dialog.
	let addOpen = $state(false);
	let address = $state('');
	let adding = $state(false);
	let addFailure = $state('');
	function openAdd() {
		address = '';
		addFailure = '';
		addOpen = true;
	}
	async function submitAdd(event: SubmitEvent) {
		event.preventDefault();
		if (adding || !address.trim()) return;
		adding = true;
		addFailure = '';
		try {
			const feed = await addFeed(workspaceId, address.trim());
			addOpen = false;
			if (feed) void goto(feedHref(feed.id), { replace: true, reset: false });
		} catch (cause) {
			addFailure = toUserMessage(cause, m.postmovo_feeds_add_failed());
		} finally {
			adding = false;
		}
	}

	// A suggested feed is added straight away; failures show as a toast.
	let addingCurated = $state('');
	async function addCurated(url: string) {
		if (addingCurated) return;
		addingCurated = url;
		try {
			const feed = await addFeed(workspaceId, url);
			addOpen = false;
			if (feed) void goto(feedHref(feed.id), { replace: true, reset: false });
		} catch (cause) {
			showToast(toUserMessage(cause, m.postmovo_feeds_add_failed()), 'error');
		} finally {
			addingCurated = '';
		}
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
		const source = feedByID.get(item.feed_id);
		void run(`idea:${item.id}`, async () => {
			await saveNote({
				workspace_id: workspaceId,
				text: item.title,
				draft_text: item.url,
				source_url: item.url,
				source_excerpt: item.excerpt,
				source_author: source ? feedName(source) : ''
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
			void goto(feedHref(''), { replace: true, reset: false });
			return { ok: true };
		} catch (cause) {
			return { ok: false, message: toUserMessage(cause, m.postmovo_feeds_failed()) };
		}
	}
</script>

<PageContainer
	title={m.common_create()}
	themeIconRole="idea"
	headerActionLayout="inline"
	loading={Boolean(workspaceId) && feedsQuery.isPending}
	loadingLayout="list"
	contentLayout="document"
>
	{#snippet trailing()}
		<SaveViewButton />
	{/snippet}
	{#snippet actions()}
		{#if feeds.length}
			<Button variant="outline" onclick={openAdd}>
				<ThemeIcon role="add" class="size-4" />{m.postmovo_feeds_add()}
			</Button>
		{/if}
	{/snippet}
	{#snippet navigation()}
		<CreateTabs active="feeds" />
	{/snippet}

	{#if feedsQuery.error}
		<InlineNotice
			tone="error"
			message={toUserMessage(feedsQuery.error, m.postmovo_feeds_load_failed())}
		/>
	{:else if !feeds.length}
		<EmptyState
			themeIconRole="publications"
			title={m.postmovo_feeds_empty()}
			description={m.postmovo_feeds_empty_hint()}
			actionLabel={m.postmovo_feeds_add()}
			onAction={openAdd}
			primary
		/>
		<div class="mt-8">
			<CuratedFeeds {followed} adding={addingCurated} onadd={(url) => void addCurated(url)} />
		</div>
	{:else}
		<div class="grid gap-6 md:grid-cols-[13.75rem_1fr]">
			<nav aria-label={m.preview_feeds()} class="max-md:hidden">
				<ul class="grid gap-0.5">
					{#each feedEntries as entry (entry.id)}
						<li>
							<a
								href={feedHref(entry.id)}
								aria-current={(selected?.id ?? '') === entry.id ? 'page' : undefined}
								class={[
									'flex min-h-9 items-center gap-2 rounded-md px-2.5 text-sm transition-colors focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none',
									(selected?.id ?? '') === entry.id
										? 'bg-muted font-medium text-foreground'
										: 'text-muted-foreground hover:text-foreground'
								]}
							>
								<span class="min-w-0 flex-1 truncate">{entry.name}</span>
								<span class="text-xs tabular-nums">{entry.count}</span>
							</a>
						</li>
					{/each}
				</ul>
			</nav>

			<div class="min-w-0">
				<AppSelect
					value={selected?.id ?? ''}
					options={feedOptions}
					ariaLabel={m.preview_feeds()}
					class="mb-4 w-full md:hidden"
					onValueChange={(value) => void goto(feedHref(value), { replace: true, reset: false })}
				/>
				{#if selected}
					<div class="mb-4 flex flex-wrap items-center gap-2">
						<div class="min-w-0 flex-1 max-sm:basis-full">
							<h2 class="truncate font-semibold">{feedName(selected)}</h2>
							{#if selected.fetched_at}
								<p class="text-xs text-muted-foreground">
									{m.links_updated({ time: formatActivityTime(selected.fetched_at) })}
								</p>
							{/if}
						</div>
						<Button
							variant="outline"
							size="sm"
							disabled={Boolean(busy)}
							onclick={() => check(selected)}
						>
							<ThemeIcon role="refresh" class="size-4" />{m.common_refresh()}
						</Button>
						<Button
							variant="ghost"
							size="sm"
							class="text-destructive"
							onclick={() => {
								removing = selected;
								removeOpen = true;
							}}
						>
							<ThemeIcon role="delete" class="size-4" />{m.postmovo_feeds_remove()}
						</Button>
					</div>
					{#if selected.last_error}
						<div class="mb-4">
							<InlineNotice
								tone="warning"
								message={m.postmovo_feeds_last_error({ reason: serverWords(selected.last_error) })}
							/>
						</div>
					{/if}
				{/if}

				{#if itemsQuery.isPending}
					<div class="grid gap-3">
						{#each [0, 1, 2] as row (row)}<div
								class="h-24 animate-pulse rounded-xl bg-muted"
							></div>{/each}
					</div>
				{:else if itemsQuery.error}
					<InlineNotice
						tone="error"
						message={toUserMessage(itemsQuery.error, m.postmovo_feeds_load_failed())}
					/>
				{:else if !items.length}
					<p class="py-10 text-center text-sm text-muted-foreground">
						{m.postmovo_feeds_no_items()}
					</p>
				{:else}
					<ul class="grid gap-3">
						{#each items as item (item.id)}
							{@const source = feedByID.get(item.feed_id)}
							<li class="flex flex-col gap-3 rounded-xl border bg-card p-4 sm:flex-row">
								<div class="min-w-0 flex-1">
									{#if item.url}
										<a
											href={item.url}
											target="_blank"
											rel="noopener noreferrer"
											class="font-medium break-words hover:underline">{item.title || item.url}</a
										>
									{:else}
										<p class="font-medium break-words">{item.title}</p>
									{/if}
									{#if item.excerpt}
										<p class="mt-1 line-clamp-2 text-sm break-words text-muted-foreground">
											{item.excerpt}
										</p>
									{/if}
									<p class="mt-2 text-xs text-muted-foreground">
										{[
											source ? feedName(source) : '',
											item.published_at ? formatActivityTime(item.published_at) : ''
										]
											.filter(Boolean)
											.join(' · ')}
									</p>
								</div>
								<div class="flex shrink-0 gap-2 sm:flex-col">
									<Button
										variant="outline"
										size="sm"
										disabled={Boolean(busy)}
										onclick={() => saveIdea(item)}
									>
										<ThemeIcon role="idea" class="size-4" />{m.postmovo_feeds_save_idea()}
									</Button>
									<Button
										variant="ghost"
										size="sm"
										disabled={Boolean(busy)}
										onclick={() => createPost(item)}
									>
										<ThemeIcon role="compose" class="size-4" />{m.common_create_post()}
									</Button>
								</div>
							</li>
						{/each}
					</ul>
					{#if itemsQuery.hasNextPage}
						<div class="flex justify-center pt-4">
							<Button
								variant="outline"
								disabled={itemsQuery.isFetchingNextPage}
								onclick={() => void itemsQuery.fetchNextPage()}>{m.common_load_more()}</Button
							>
						</div>
					{/if}
				{/if}
			</div>
		</div>
	{/if}
</PageContainer>

<Dialog.Root bind:open={addOpen}>
	<Dialog.Content class="sm:max-w-md">
		<Dialog.Header>
			<Dialog.Title>{m.postmovo_feeds_add()}</Dialog.Title>
			<Dialog.Description>{m.postmovo_feeds_add_hint()}</Dialog.Description>
		</Dialog.Header>
		<form class="grid gap-4" onsubmit={submitAdd}>
			<div class="grid gap-1.5">
				<Label for="feed-url">{m.workflows_feed_url()}</Label>
				<Input
					id="feed-url"
					type="url"
					inputmode="url"
					bind:value={address}
					maxlength={2048}
					placeholder={m.postmovo_feeds_url_placeholder()}
					required
				/>
			</div>
			{#if addFailure}<InlineNotice tone="error" message={addFailure} />{/if}
			<Dialog.Footer class="gap-2">
				<Button type="button" variant="outline" onclick={() => (addOpen = false)}
					>{m.common_cancel()}</Button
				>
				<Button type="submit" variant="focal" disabled={adding || !address.trim()}
					>{m.postmovo_feeds_add()}</Button
				>
			</Dialog.Footer>
		</form>
		{#if feeds.length}
			<div class="-mx-1 max-h-80 overflow-y-auto border-t px-1 pt-4">
				<CuratedFeeds {followed} adding={addingCurated} onadd={(url) => void addCurated(url)} />
			</div>
		{/if}
	</Dialog.Content>
</Dialog.Root>

<DestructiveConfirmDialog
	bind:open={removeOpen}
	title={m.postmovo_feeds_remove_title({ name: removing ? feedName(removing) : '' })}
	description={m.postmovo_feeds_remove_description()}
	confirmLabel={m.postmovo_feeds_remove()}
	onConfirm={confirmRemove}
/>
