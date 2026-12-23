import { m } from '#lib/paraglide/messages.js';
import {
	inboxSummaryQueryOptions,
	type InboxQueryAPI,
	type InboxSummaryQueryAPI,
	type JobStatusQueryAPI,
	type InboxUpdateAPI,
	type NormalizedEngagementFilters
} from '@openpost/query-catalog';
import { client } from '#lib/api/client.ts';
import { queryGET } from './transport';

type QueryTransport = Pick<typeof client, 'GET'>;
function createInboxQueryAPI(
	transport: QueryTransport
): InboxQueryAPI & InboxSummaryQueryAPI & JobStatusQueryAPI {
	return {
		async getInboxSummary(workspaceId, signal) {
			const { data } = await queryGET({
				signal,
				fallback: m.load_failed_inbox(),
				request: (requestSignal) =>
					transport.GET('/inbox/summary', {
						params: { query: { workspace_id: workspaceId } },
						signal: requestSignal
					})
			});
			return data;
		},
		async getJob(_workspaceId, jobId, signal) {
			const { data } = await queryGET({
				signal,
				fallback: m.load_failed_inbox(),
				request: (signal) =>
					transport.GET('/jobs/{id}', {
						params: { path: { id: jobId } },
						signal
					})
			});
			return data;
		},
		async getEngagement(workspaceId, itemId, signal) {
			const { data } = await queryGET({
				signal,
				fallback: m.load_failed_inbox(),
				request: (signal) =>
					transport.GET('/engagement/{item_id}', {
						params: {
							path: { item_id: itemId },
							query: { workspace_id: workspaceId }
						},
						signal
					})
			});
			return data;
		},
		async listEngagement(workspaceId, filters, cursor, signal) {
			const { data } = await queryGET({
				signal,
				fallback: m.load_failed_inbox(),
				request: (requestSignal) =>
					transport.GET('/engagement', {
						params: { query: engagementQuery(workspaceId, filters, cursor) },
						signal: requestSignal
					})
			});
			return data;
		},
		async listPublications(workspaceId, filters, cursor, signal) {
			const { data, response } = await queryGET({
				signal,
				fallback: m.load_failed_inbox(),
				request: async (requestSignal) => {
					const result = await transport.GET('/publications', {
						params: {
							query: {
								workspace_id: workspaceId,
								search: filters.search || undefined,
								limit: filters.limit,
								cursor: cursor || undefined
							}
						},
						signal: requestSignal
					});
					return {
						...result,
						data: result.error ? undefined : (result.data ?? [])
					};
				}
			});
			return {
				items: data,
				nextCursor: response.headers.get('X-Next-Cursor') ?? ''
			};
		}
	};
}

function engagementQuery(
	workspaceId: string,
	filters: NormalizedEngagementFilters,
	cursor: string
) {
	return {
		workspace_id: workspaceId,
		platform: filters.platform || undefined,
		account_id: filters.accountId || undefined,
		publication_id: filters.publicationId || undefined,
		kind: filters.kind,
		search: filters.search || undefined,
		unread_only: filters.unreadOnly,
		triage_filter: filters.triageFilter,
		follow_up_only: filters.followUpOnly || undefined,
		archived: filters.archived,
		limit: filters.limit,
		cursor: cursor || undefined
	};
}

export const inboxQueryAPI = createInboxQueryAPI(client);

/** Unread totals for navigation badges. Inbox updates invalidate the same key. */
export function inboxUnreadQueryOptions(workspaceId: string) {
	return {
		...inboxSummaryQueryOptions(inboxQueryAPI, workspaceId),
		refetchInterval: 60_000
	};
}

export function inboxUnreadTotal(summary: { unread_comments: number } | undefined) {
	return summary?.unread_comments ?? 0;
}

export function formatUnreadBadge(count: number) {
	return count > 99 ? '99+' : String(count);
}

export const inboxUpdateAPI: InboxUpdateAPI = {
	async inboxChanges(workspaceId, cursor, signal) {
		const { data } = await queryGET({
			signal,
			fallback: m.load_failed_inbox(),
			request: (signal) =>
				client.GET('/inbox/changes', {
					params: {
						query: { workspace_id: workspaceId, cursor, wait_seconds: 25 }
					},
					signal
				})
		});
		return { ...data, changes: data.changes ?? [] };
	}
};
