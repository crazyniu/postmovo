// PostMovo fork: reads and writes of tags and what carries them.
import { client } from '#lib/api/client.ts';
import { apiProblem } from '#lib/errors.ts';
import { m } from '#lib/paraglide/messages.js';
import { queryClient } from '#lib/query/client.ts';
import { queryGET } from '#lib/query/transport.ts';
import type { TagColor } from './tags.ts';

const tagsKey = (workspaceId: string) => ['postmovo', 'tags', workspaceId] as const;
const assignmentsKey = (workspaceId: string) =>
	['postmovo', 'tags', workspaceId, 'assignments'] as const;

export function tagsQueryOptions(workspaceId: string) {
	return {
		enabled: Boolean(workspaceId),
		staleTime: 30_000,
		queryKey: tagsKey(workspaceId),
		queryFn: async ({ signal }: { signal: AbortSignal }) => {
			const { data } = await queryGET({
				signal,
				fallback: m.postmovo_tags_load_failed(),
				request: (requestSignal) =>
					client.GET('/tags', {
						params: { query: { workspace_id: workspaceId } },
						signal: requestSignal
					})
			});
			return data.tags ?? [];
		}
	};
}

export function tagAssignmentsQueryOptions(workspaceId: string) {
	return {
		enabled: Boolean(workspaceId),
		staleTime: 30_000,
		queryKey: assignmentsKey(workspaceId),
		queryFn: async ({ signal }: { signal: AbortSignal }) => {
			const { data } = await queryGET({
				signal,
				fallback: m.postmovo_tags_load_failed(),
				request: (requestSignal) =>
					client.GET('/tags/assignments', {
						params: { query: { workspace_id: workspaceId } },
						signal: requestSignal
					})
			});
			return data;
		}
	};
}

// Tags and assignments refresh together: counts follow assignments.
function refresh(workspaceId: string) {
	void queryClient.invalidateQueries({ queryKey: tagsKey(workspaceId) });
}

async function ensure<T extends { error?: unknown; data?: unknown; response: Response }>(
	request: Promise<T>
) {
	const result = await request;
	if (result.error !== undefined) throw apiProblem(result);
	return result;
}

export async function createTag(workspaceId: string, name: string, color: TagColor) {
	try {
		const { data } = await ensure(
			client.POST('/tags', { body: { workspace_id: workspaceId, name, color } })
		);
		return data;
	} finally {
		refresh(workspaceId);
	}
}

export async function updateTag(workspaceId: string, id: string, name: string, color: TagColor) {
	try {
		await ensure(
			client.PATCH('/tags/{id}', {
				params: { path: { id } },
				body: { workspace_id: workspaceId, name, color }
			})
		);
	} finally {
		refresh(workspaceId);
	}
}

export async function deleteTag(workspaceId: string, id: string) {
	try {
		await ensure(
			client.DELETE('/tags/{id}', {
				params: { path: { id }, query: { workspace_id: workspaceId } }
			})
		);
	} finally {
		refresh(workspaceId);
	}
}

export async function setTags(
	workspaceId: string,
	kind: 'post' | 'idea',
	id: string,
	tagIds: string[]
) {
	try {
		const body = { workspace_id: workspaceId, tag_ids: tagIds };
		await ensure(
			kind === 'post'
				? client.PUT('/tags/publications/{id}', { params: { path: { id } }, body })
				: client.PUT('/tags/ideas/{id}', { params: { path: { id } }, body })
		);
	} finally {
		refresh(workspaceId);
	}
}
