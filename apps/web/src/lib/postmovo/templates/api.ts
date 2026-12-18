// PostMovo fork: a workspace's own post templates (Buffer's My templates).
import { client } from '#lib/api/client.ts';
import type { components } from '#lib/api/types.js';
import { apiProblem } from '#lib/errors.ts';
import { m } from '#lib/paraglide/messages.js';
import { queryClient } from '#lib/query/client.ts';
import { queryGET } from '#lib/query/transport.ts';

export type PostTemplate = components['schemas']['PostTemplate'];

const templatesKey = (workspaceId: string) => ['postmovo', 'post-templates', workspaceId] as const;

export function postTemplatesQueryOptions(workspaceId: string) {
	return {
		enabled: Boolean(workspaceId),
		staleTime: 60_000,
		queryKey: templatesKey(workspaceId),
		queryFn: async ({ signal }: { signal: AbortSignal }) => {
			const { data } = await queryGET({
				signal,
				fallback: m.postmovo_tpl_load_failed(),
				request: (requestSignal) =>
					client.GET('/post-templates', {
						params: { query: { workspace_id: workspaceId } },
						signal: requestSignal
					})
			});
			return data.templates ?? [];
		}
	};
}

async function ensure<T extends { error?: unknown; response: Response }>(request: Promise<T>) {
	const result = await request;
	if (result.error !== undefined) throw apiProblem(result);
}

export async function saveTemplate(workspaceId: string, id: string, title: string, body: string) {
	const fields = { workspace_id: workspaceId, title, body };
	try {
		await ensure(
			id
				? client.PATCH('/post-templates/{id}', { params: { path: { id } }, body: fields })
				: client.POST('/post-templates', { body: fields })
		);
	} finally {
		void queryClient.invalidateQueries({ queryKey: templatesKey(workspaceId) });
	}
}

export async function deleteTemplate(workspaceId: string, id: string) {
	try {
		await ensure(
			client.DELETE('/post-templates/{id}', {
				params: { path: { id }, query: { workspace_id: workspaceId } }
			})
		);
	} finally {
		void queryClient.invalidateQueries({ queryKey: templatesKey(workspaceId) });
	}
}
