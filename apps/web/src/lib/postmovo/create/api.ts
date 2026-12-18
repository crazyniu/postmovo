// PostMovo fork: reads and writes of the Ideas board (groups and placements).
// The ideas themselves are Scratchpad items, saved through its own client.
import type { components } from '@openpost/api-contract';
import { client } from '#lib/api/client.ts';
import { apiProblem } from '#lib/errors.ts';
import { m } from '#lib/paraglide/messages.js';
import { queryClient } from '#lib/query/client.ts';
import { queryGET } from '#lib/query/transport.ts';

type Board = components['schemas']['IdeaBoard'];

const boardKey = (workspaceId: string) => ['postmovo', 'idea-board', workspaceId] as const;

export function ideaBoardQueryOptions(workspaceId: string) {
	return {
		enabled: Boolean(workspaceId),
		queryKey: boardKey(workspaceId),
		queryFn: async ({ signal }: { signal: AbortSignal }) => {
			const { data } = await queryGET({
				signal,
				fallback: m.scratchpad_error(),
				request: (requestSignal) =>
					client.GET('/idea-board', {
						params: { query: { workspace_id: workspaceId } },
						signal: requestSignal
					})
			});
			return data;
		}
	};
}

async function save(
	workspaceId: string,
	request: Promise<{ data?: Board; error?: unknown; response: Response }>
) {
	try {
		const result = await request;
		if (result.error !== undefined || !result.data) throw apiProblem(result);
		queryClient.setQueryData(boardKey(workspaceId), result.data);
	} catch (cause) {
		void queryClient.invalidateQueries({ queryKey: boardKey(workspaceId) });
		throw cause;
	}
}

export async function addGroup(workspaceId: string, name: string) {
	const result = await client.POST('/idea-board/groups', {
		body: { workspace_id: workspaceId, name }
	});
	void queryClient.invalidateQueries({ queryKey: boardKey(workspaceId) });
	if (result.error !== undefined) throw apiProblem(result);
}

export async function renameGroup(workspaceId: string, id: string, name: string) {
	const result = await client.PATCH('/idea-board/groups/{id}', {
		params: { path: { id } },
		body: { workspace_id: workspaceId, name }
	});
	void queryClient.invalidateQueries({ queryKey: boardKey(workspaceId) });
	if (result.error !== undefined) throw apiProblem(result);
}

export async function removeGroup(workspaceId: string, id: string) {
	const result = await client.DELETE('/idea-board/groups/{id}', {
		params: { path: { id }, query: { workspace_id: workspaceId } }
	});
	void queryClient.invalidateQueries({ queryKey: boardKey(workspaceId) });
	if (result.error !== undefined) throw apiProblem(result);
}

export function orderGroups(workspaceId: string, ids: string[]) {
	return save(
		workspaceId,
		client.POST('/idea-board/groups/order', { body: { workspace_id: workspaceId, ids } })
	);
}

// Show the move at once; the server's answer replaces it, and a failure reloads.
export function placeIdeas(workspaceId: string, groupId: string, itemIds: string[]) {
	queryClient.setQueryData<Board>(boardKey(workspaceId), (board) => {
		if (!board) return board;
		const moved = new Set(itemIds);
		const kept = (board.placements ?? []).filter(
			(p) => !moved.has(p.item_id) && (groupId === '' || p.group_id !== groupId)
		);
		const added = groupId
			? itemIds.map((item_id, position) => ({ item_id, group_id: groupId, position }))
			: [];
		return { ...board, placements: [...kept, ...added] };
	});
	return save(
		workspaceId,
		client.POST('/idea-board/place', {
			body: { workspace_id: workspaceId, group_id: groupId, item_ids: itemIds }
		})
	);
}
