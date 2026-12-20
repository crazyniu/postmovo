// PostMovo fork: reads and writes of a person's saved views.
import type { components } from '@openpost/api-contract';
import { client } from '#lib/api/client.ts';
import { apiProblem } from '#lib/errors.ts';
import { m } from '#lib/paraglide/messages.js';
import { queryClient } from '#lib/query/client.ts';
import { queryGET } from '#lib/query/transport.ts';

export type SavedView = components['schemas']['SavedView'];

const viewsKey = (workspaceId: string) => ['postmovo', 'saved-views', workspaceId] as const;

export function savedViewsQueryOptions(workspaceId: string) {
	return {
		enabled: Boolean(workspaceId),
		staleTime: 60_000,
		queryKey: viewsKey(workspaceId),
		queryFn: async ({ signal }: { signal: AbortSignal }) => {
			const { data } = await queryGET({
				signal,
				fallback: m.postmovo_views_load_failed(),
				request: (requestSignal) =>
					client.GET('/saved-views', {
						params: { query: { workspace_id: workspaceId } },
						signal: requestSignal
					})
			});
			return data.views ?? [];
		}
	};
}

function refresh(workspaceId: string) {
	void queryClient.invalidateQueries({ queryKey: viewsKey(workspaceId) });
}

export async function saveView(workspaceId: string, name: string, path: string) {
	try {
		const result = await client.POST('/saved-views', {
			body: { workspace_id: workspaceId, name, path }
		});
		if (result.error !== undefined) throw apiProblem(result);
	} finally {
		refresh(workspaceId);
	}
}

export async function renameView(workspaceId: string, id: string, name: string) {
	try {
		const result = await client.PATCH('/saved-views/{id}', {
			params: { path: { id } },
			body: { workspace_id: workspaceId, name }
		});
		if (result.error !== undefined) throw apiProblem(result);
	} finally {
		refresh(workspaceId);
	}
}

export async function deleteView(workspaceId: string, id: string) {
	try {
		const result = await client.DELETE('/saved-views/{id}', {
			params: { path: { id }, query: { workspace_id: workspaceId } }
		});
		if (result.error !== undefined) throw apiProblem(result);
	} finally {
		refresh(workspaceId);
	}
}

export async function orderViews(workspaceId: string, views: SavedView[]) {
	// The sidebar shows the new order at once; the server's answer confirms it.
	queryClient.setQueryData(viewsKey(workspaceId), views);
	try {
		const result = await client.PUT('/saved-views/order', {
			body: { workspace_id: workspaceId, ids: views.map((view) => view.id) }
		});
		if (result.error !== undefined) throw apiProblem(result);
	} finally {
		refresh(workspaceId);
	}
}
