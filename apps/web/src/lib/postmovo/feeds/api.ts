// PostMovo fork: reads and writes of the feeds a workspace follows.
import { client } from '#lib/api/client.ts';
import type { components, operations } from '#lib/api/types.js';
import { apiProblem } from '#lib/errors.ts';
import { m } from '#lib/paraglide/messages.js';
import { queryClient } from '#lib/query/client.ts';
import { queryGET } from '#lib/query/transport.ts';

export type Feed = components['schemas']['FeedSummary'];
export type FeedItem = components['schemas']['ContentFeedItem'];

type FeedItemsQuery = NonNullable<operations['list-feed-items']['parameters']['query']>;

const feedsKey = (workspaceId: string) => ['postmovo', 'feeds', workspaceId] as const;

export function feedsQueryOptions(workspaceId: string) {
	return {
		enabled: Boolean(workspaceId),
		staleTime: 60_000,
		queryKey: feedsKey(workspaceId),
		queryFn: async ({ signal }: { signal: AbortSignal }) => {
			const { data } = await queryGET({
				signal,
				fallback: m.postmovo_feeds_load_failed(),
				request: (requestSignal) =>
					client.GET('/feeds', {
						params: { query: { workspace_id: workspaceId } },
						signal: requestSignal
					})
			});
			return data.feeds ?? [];
		}
	};
}

// The server sends this many items at a time.
const feedItemsPage = 100;

export function feedItemsQueryOptions(workspaceId: string, feedId: string) {
	return {
		enabled: Boolean(workspaceId),
		staleTime: 60_000,
		queryKey: [...feedsKey(workspaceId), 'items', feedId] as const,
		initialPageParam: 0,
		getNextPageParam: (last: FeedItem[], pages: FeedItem[][]) =>
			last.length === feedItemsPage ? pages.length * feedItemsPage : undefined,
		queryFn: async ({ signal, pageParam }: { signal: AbortSignal; pageParam: number }) => {
			const query: FeedItemsQuery = { workspace_id: workspaceId, offset: pageParam };
			if (feedId) query.feed_id = feedId;
			const { data } = await queryGET({
				signal,
				fallback: m.postmovo_feeds_load_failed(),
				request: (requestSignal) =>
					client.GET('/feeds/items', { params: { query }, signal: requestSignal })
			});
			return data.items ?? [];
		}
	};
}

async function ensure<T extends { error?: unknown; data?: unknown; response: Response }>(
	request: Promise<T>
) {
	const result = await request;
	if (result.error !== undefined) throw apiProblem(result);
	return result;
}

function refresh(workspaceId: string) {
	void queryClient.invalidateQueries({ queryKey: feedsKey(workspaceId) });
}

export async function addFeed(workspaceId: string, url: string) {
	try {
		const { data } = await ensure(
			client.POST('/feeds', { body: { workspace_id: workspaceId, url } })
		);
		return data;
	} finally {
		refresh(workspaceId);
	}
}

export async function refreshFeed(workspaceId: string, id: string) {
	try {
		await ensure(
			client.POST('/feeds/{id}/refresh', {
				params: { path: { id } },
				body: { workspace_id: workspaceId }
			})
		);
	} finally {
		refresh(workspaceId);
	}
}

export async function removeFeed(workspaceId: string, id: string) {
	try {
		await ensure(
			client.DELETE('/feeds/{id}', {
				params: { path: { id }, query: { workspace_id: workspaceId } }
			})
		);
	} finally {
		refresh(workspaceId);
	}
}
