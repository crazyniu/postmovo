import { m } from '#lib/paraglide/messages.js';
import {
	inboxSummaryQueryOptions,
	type InboxQueryAPI,
	type InboxSummaryQueryAPI,
	type NormalizedEngagementFilters
} from '@openpost/query-catalog';
import { client } from '#lib/api/client.ts';
import { queryGET } from './transport';

type QueryTransport = Pick<typeof client, 'GET'>;
function createInboxQueryAPI(transport: QueryTransport): InboxQueryAPI & InboxSummaryQueryAPI {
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
		account_ids: filters.accountIds.join(',') || undefined,
		publication_id: filters.publicationId || undefined,
		kind: filters.kind,
		search: filters.search || undefined,
		include_own: filters.includeOwn || undefined,
		order: filters.oldestFirst ? ('oldest' as const) : undefined,
		unread_only: filters.unreadOnly,
		answered_only: filters.answeredOnly || undefined,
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
