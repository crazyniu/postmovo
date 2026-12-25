// PostMovo fork: reads and writes of channel groups (`social-sets` in the API).
import { openPostQueryKeys, workspaceSocialSetsQueryOptions } from '@openpost/query-catalog';
import { client } from '#lib/api/client.ts';
import { apiProblem } from '#lib/errors.ts';
import { queryAPI } from '#lib/query/api.ts';
import { queryClient } from '#lib/query/client.ts';
import { groupAccountIds, groupAccountsInput, type ChannelGroup } from './groups.ts';

export function channelGroupsQueryOptions(workspaceId: string) {
	return workspaceSocialSetsQueryOptions(queryAPI, workspaceId);
}

async function ensure<T extends { error?: unknown; response: Response }>(request: Promise<T>) {
	const result = await request;
	if (result.error !== undefined) throw apiProblem(result);
}

function refresh(workspaceId: string) {
	void queryClient.invalidateQueries({
		queryKey: openPostQueryKeys.socialSets(workspaceId),
		exact: true
	});
}

export async function saveChannelGroup(
	workspaceId: string,
	existing: ChannelGroup | undefined,
	name: string,
	accountIds: readonly string[]
) {
	const accounts = groupAccountsInput(existing, accountIds);
	try {
		await ensure(
			existing
				? client.PUT('/social-sets/{id}', {
						params: { path: { id: existing.id } },
						body: { name, accounts, is_default: existing.is_default }
					})
				: client.POST('/social-sets', {
						body: { workspace_id: workspaceId, name, accounts, is_default: false }
					})
		);
	} finally {
		refresh(workspaceId);
	}
}

/** Adds the accounts a group does not hold yet. */
export async function addToChannelGroup(
	workspaceId: string,
	group: ChannelGroup,
	accountIds: readonly string[]
) {
	const members = groupAccountIds(group);
	const added = accountIds.filter((id) => !members.includes(id));
	if (added.length) await saveChannelGroup(workspaceId, group, group.name, [...members, ...added]);
}

export async function deleteChannelGroup(workspaceId: string, id: string) {
	try {
		await ensure(
			client.DELETE('/social-sets/{id}', { params: { path: { id }, query: { confirm: true } } })
		);
	} finally {
		refresh(workspaceId);
	}
}
