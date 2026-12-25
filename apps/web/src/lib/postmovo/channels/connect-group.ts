// The group new channels join, chosen where they are connected. A network's own
// sign-in leaves the app, so the choice waits in this tab until they come back.
import { m } from '#lib/paraglide/messages.js';
import { toUserMessage } from '#lib/errors.ts';
import { queryClient } from '#lib/query/client.ts';
import {
	readSessionStorage,
	removeSessionStorage,
	writeSessionStorage
} from '#lib/safe-storage.ts';
import { showToast } from '#lib/toast.ts';
import { addToChannelGroup, channelGroupsQueryOptions } from '../channel-groups/api.ts';

const storageKey = 'postmovo.connect-group';

/** Every departure decides anew, so an old choice never takes another channel. */
export function rememberConnectGroup(groupId: string): void {
	if (groupId) writeSessionStorage(storageKey, groupId);
	else removeSessionStorage(storageKey);
}

export function takeConnectGroup(): string {
	const groupId = readSessionStorage(storageKey) ?? '';
	removeSessionStorage(storageKey);
	return groupId;
}

/** The channels are connected either way; only the group can fail here. */
export async function joinGroup(
	workspaceId: string,
	groupId: string,
	accountIds: readonly string[]
): Promise<void> {
	if (!groupId || !accountIds.length) return;
	try {
		const groups = await queryClient.fetchQuery(channelGroupsQueryOptions(workspaceId));
		const group = groups.find(({ id }) => id === groupId);
		if (group) await addToChannelGroup(workspaceId, group, accountIds);
	} catch (cause) {
		showToast(toUserMessage(cause, m.postmovo_groups_save_failed()), 'error');
	}
}
