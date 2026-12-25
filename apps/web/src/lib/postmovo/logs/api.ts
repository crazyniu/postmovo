// What the server knows of a workspace's webhooks, posts, channels and AI
// tools, read page by page, and how much of it there is.
import { client } from '#lib/api/client.ts';
import type { components } from '#lib/api/types.js';
import { m } from '#lib/paraglide/messages.js';
import { queryClient } from '#lib/query/client.ts';
import { queryGET } from '#lib/query/transport.ts';
import { barCount, fillBars, logWindow, type LogFilter } from './logs.ts';

export type LogRecord = components['schemas']['WorkspaceLogEntry'];
type LogPage = components['schemas']['ListWorkspaceLogsOutputBody'];

const pageSize = 50;
/** The most the server gives in one answer, and how many answers one export takes. */
const exportPageSize = 200;
const exportPages = 50;
export const exportLimit = exportPageSize * exportPages;

const logsKey = (workspaceId: string) => ['postmovo', 'logs', workspaceId] as const;

// The period ends now, so it is looked up for every request.
function parameters(filter: LogFilter) {
	const { from, to } = logWindow(filter, Date.now());
	return {
		from: new Date(from).toISOString(),
		to: new Date(to).toISOString(),
		kinds: filter.kinds.join(','),
		states: filter.states.join(','),
		webhook_id: filter.webhookId,
		search: filter.search
	};
}

export function logsQueryOptions(workspaceId: string, filter: LogFilter, limit = pageSize) {
	return {
		enabled: Boolean(workspaceId),
		staleTime: 15_000,
		queryKey: [...logsKey(workspaceId), 'entries', filter, limit] as const,
		initialPageParam: '',
		getNextPageParam: (last: LogPage) => last.next_cursor || undefined,
		queryFn: async ({ signal, pageParam }: { signal: AbortSignal; pageParam: string }) => {
			const { data } = await queryGET({
				signal,
				fallback: m.postmovo_logs_load_failed(),
				request: (requestSignal) =>
					client.GET('/workspaces/{id}/logs', {
						params: {
							path: { id: workspaceId },
							query: {
								...parameters(filter),
								order: filter.oldest ? 'oldest' : 'newest',
								cursor: pageParam,
								limit
							}
						},
						signal: requestSignal
					})
			});
			return data;
		}
	};
}

export function logSummaryQueryOptions(workspaceId: string, filter: LogFilter) {
	// The order says nothing about how many there are.
	const counted = { ...filter, oldest: false };
	return {
		enabled: Boolean(workspaceId),
		staleTime: 15_000,
		queryKey: [...logsKey(workspaceId), 'summary', counted] as const,
		queryFn: async ({ signal }: { signal: AbortSignal }) => {
			const query = { ...parameters(counted), bars: barCount(counted) };
			const { data } = await queryGET({
				signal,
				fallback: m.postmovo_logs_load_failed(),
				request: (requestSignal) =>
					client.GET('/workspaces/{id}/logs/summary', {
						params: { path: { id: workspaceId }, query },
						signal: requestSignal
					})
			});
			const window = { from: Date.parse(query.from), to: Date.parse(query.to) };
			return {
				total: data.total,
				failed: data.failed,
				bars: fillBars(window, query.bars, data.bars ?? [])
			};
		}
	};
}

/** Every match, not only the pages on screen; at most `exportLimit`, newest first. */
export async function allLogs(workspaceId: string, filter: LogFilter): Promise<LogRecord[]> {
	const { pages } = await queryClient.fetchInfiniteQuery({
		...logsQueryOptions(workspaceId, filter, exportPageSize),
		pages: exportPages,
		staleTime: 0,
		gcTime: 0
	});
	return pages.flatMap((page) => page.entries ?? []);
}

export const refreshLogs = (workspaceId: string) =>
	queryClient.invalidateQueries({ queryKey: logsKey(workspaceId) });
