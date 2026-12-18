// PostMovo fork: reads and writes of a workspace's saved replies.
import { client } from '#lib/api/client.ts';
import type { components } from '#lib/api/types.js';
import { apiProblem } from '#lib/errors.ts';
import { m } from '#lib/paraglide/messages.js';
import { queryClient } from '#lib/query/client.ts';
import { queryGET } from '#lib/query/transport.ts';

export type SavedReply = components['schemas']['SavedReply'];

const repliesKey = (workspaceId: string) => ['postmovo', 'saved-replies', workspaceId] as const;

export function savedRepliesQueryOptions(workspaceId: string) {
	return {
		enabled: Boolean(workspaceId),
		staleTime: 60_000,
		queryKey: repliesKey(workspaceId),
		queryFn: async ({ signal }: { signal: AbortSignal }) => {
			const { data } = await queryGET({
				signal,
				fallback: m.postmovo_replies_load_failed(),
				request: (requestSignal) =>
					client.GET('/saved-replies', {
						params: { query: { workspace_id: workspaceId } },
						signal: requestSignal
					})
			});
			return data.replies ?? [];
		}
	};
}

async function ensure<T extends { error?: unknown; response: Response }>(request: Promise<T>) {
	const result = await request;
	if (result.error !== undefined) throw apiProblem(result);
}

export async function saveReply(workspaceId: string, id: string, title: string, body: string) {
	const fields = { workspace_id: workspaceId, title, body };
	try {
		await ensure(
			id
				? client.PATCH('/saved-replies/{id}', { params: { path: { id } }, body: fields })
				: client.POST('/saved-replies', { body: fields })
		);
	} finally {
		void queryClient.invalidateQueries({ queryKey: repliesKey(workspaceId) });
	}
}

export async function deleteReply(workspaceId: string, id: string) {
	try {
		await ensure(
			client.DELETE('/saved-replies/{id}', {
				params: { path: { id }, query: { workspace_id: workspaceId } }
			})
		);
	} finally {
		void queryClient.invalidateQueries({ queryKey: repliesKey(workspaceId) });
	}
}
