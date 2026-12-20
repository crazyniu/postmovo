// PostMovo fork: reads and writes of a workspace's snippets.
import { client } from '#lib/api/client.ts';
import type { components } from '#lib/api/types.js';
import { apiProblem } from '#lib/errors.ts';
import { m } from '#lib/paraglide/messages.js';
import { queryClient } from '#lib/query/client.ts';
import { queryGET } from '#lib/query/transport.ts';

export type Snippet = components['schemas']['Snippet'];

export interface SnippetFields {
	title: string;
	body: string;
	auto_add: boolean;
}

const snippetsKey = (workspaceId: string) => ['postmovo', 'snippets', workspaceId] as const;

export function snippetsQueryOptions(workspaceId: string) {
	return {
		enabled: Boolean(workspaceId),
		staleTime: 60_000,
		queryKey: snippetsKey(workspaceId),
		queryFn: async ({ signal }: { signal: AbortSignal }) => {
			const { data } = await queryGET({
				signal,
				fallback: m.postmovo_snippets_load_failed(),
				request: (requestSignal) =>
					client.GET('/snippets', {
						params: { query: { workspace_id: workspaceId } },
						signal: requestSignal
					})
			});
			return data.snippets ?? [];
		}
	};
}

async function ensure<T extends { error?: unknown; response: Response }>(request: Promise<T>) {
	const result = await request;
	if (result.error !== undefined) throw apiProblem(result);
}

export async function saveSnippet(workspaceId: string, id: string, fields: SnippetFields) {
	const body = { workspace_id: workspaceId, ...fields };
	try {
		await ensure(
			id
				? client.PATCH('/snippets/{id}', { params: { path: { id } }, body })
				: client.POST('/snippets', { body })
		);
	} finally {
		void queryClient.invalidateQueries({ queryKey: snippetsKey(workspaceId) });
	}
}

export async function deleteSnippet(workspaceId: string, id: string) {
	try {
		await ensure(
			client.DELETE('/snippets/{id}', {
				params: { path: { id }, query: { workspace_id: workspaceId } }
			})
		);
	} finally {
		void queryClient.invalidateQueries({ queryKey: snippetsKey(workspaceId) });
	}
}
