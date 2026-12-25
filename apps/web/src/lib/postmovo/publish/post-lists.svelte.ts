// Every post of the workspace as one list, read from the server's four lists:
// planned, drafts, sent and failed.
import { createInfiniteQuery } from '@tanstack/svelte-query';
import {
	activityPublicationsInfiniteQueryOptions,
	type ActivityPublicationBucket
} from '@openpost/query-catalog';
import { queryAPI } from '#lib/query/api.ts';
import { loadWholeQueue, wholeQueuePages } from './api.ts';
import { matchingSelectionProgress } from './matching-selection.ts';
import type { Publication } from './queue.ts';

export function createPostLists(workspaceId: () => string) {
	function list(bucket: ActivityPublicationBucket, limit: number) {
		return createInfiniteQuery(() =>
			activityPublicationsInfiniteQueryOptions(queryAPI, workspaceId(), bucket, { limit })
		);
	}
	const scheduled = list('scheduled', 100);
	const drafts = list('draft', 100);
	const failed = list('failed', 40);
	const published = list('published', 60);
	const lists = [scheduled, drafts, failed, published];
	type List = typeof scheduled;

	const itemsOf = (query: List) => (query.data?.pages ?? []).flatMap((page) => page.items);
	// Sent posts are read page by page; the other lists are short and are read whole.
	$effect(() => loadWholeQueue(scheduled));
	$effect(() => loadWholeQueue(drafts));
	$effect(() => loadWholeQueue(failed));

	// A post that is out on one network and waits on another is on two lists.
	const all = $derived([
		...new Map(lists.flatMap(itemsOf).map((post) => [post.id, post])).values()
	]);
	const oldestSent = $derived(itemsOf(published).at(-1)?.created_at ?? '');

	return {
		get all(): Publication[] {
			return all;
		},
		/** What is on its way or failed on it, for following what goes out now. */
		get moving(): Publication[] {
			return [...itemsOf(scheduled), ...itemsOf(failed)];
		},
		get scheduled() {
			return scheduled;
		},
		get pending() {
			return lists.some((query) => query.isPending);
		},
		get failed() {
			return lists.some((query) => query.isError && !query.data);
		},
		get more() {
			return published.hasNextPage && !published.isFetchNextPageError;
		},
		get loadingMore() {
			return published.isFetchingNextPage;
		},
		/** How far the lists are read that can hold a match: only the drafts' own, or all. */
		selectionProgress(publishedPageLimit: number, draftsOnly: boolean) {
			return matchingSelectionProgress(
				(draftsOnly ? [drafts] : lists).map((query) => ({
					failed: query.isError || query.isFetchNextPageError,
					pending: query.isPending || query.isFetching,
					more: query.hasNextPage,
					pages: query.data?.pages.length ?? 0,
					limit: query === published ? publishedPageLimit : wholeQueuePages
				}))
			);
		},
		get pagesRead() {
			return published.data?.pages.length ?? 0;
		},
		/** While older posts are still on the server, the list is complete back to here. */
		get completeSince() {
			return published.hasNextPage ? oldestSent : '';
		},
		loadMore() {
			if (published.hasNextPage && !published.isFetching) void published.fetchNextPage();
		},
		refetch() {
			for (const query of lists) void query.refetch();
		}
	};
}
