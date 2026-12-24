// PostMovo fork: whether a workspace has a channel to post to. Until it has one,
// every page leads to connecting the first, and nothing offers a new post.
import { createQuery } from '@tanstack/svelte-query';
import { workspaceAccountsQueryOptions } from '@openpost/query-catalog';
import { queryAPI } from '#lib/query/api.ts';
import { queryClient } from '#lib/query/client.ts';
import { readLocalStorage, removeLocalStorage, writeLocalStorage } from '#lib/safe-storage.ts';

export function createChannelStanding(workspaceId: () => string) {
	const accounts = createQuery(() => ({
		...workspaceAccountsQueryOptions(queryAPI, workspaceId()),
		enabled: Boolean(workspaceId())
	}));
	// Kept on this device, so the app's frame is whole before the list is back.
	const key = $derived(`postmovo.has-channel.${workspaceId()}`);
	const remembered = $derived(readLocalStorage(key) === '1');
	$effect(() => {
		if (!accounts.isSuccess) return;
		if (accounts.data.length > 0) writeLocalStorage(key, '1');
		else removeLocalStorage(key);
	});
	return {
		/** The list is loaded, and it is empty. */
		get none(): boolean {
			return accounts.isSuccess && accounts.data.length === 0;
		},
		/** Has a channel; while the list loads, had one when this device last looked. */
		get some(): boolean {
			return accounts.isSuccess ? accounts.data.length > 0 : remembered;
		},
		/** Not known yet: a page holds back what only makes sense with a channel. */
		get unknown(): boolean {
			return Boolean(workspaceId()) && accounts.isPending && !remembered;
		}
	};
}

/** For code outside a component. An unanswered question counts as having one. */
export async function hasNoChannel(workspaceId: string): Promise<boolean> {
	const options = workspaceAccountsQueryOptions(queryAPI, workspaceId);
	if (queryClient.getQueryData<unknown[]>(options.queryKey)?.length) return false;
	try {
		return (await queryClient.fetchQuery(options)).length === 0;
	} catch {
		return false;
	}
}
