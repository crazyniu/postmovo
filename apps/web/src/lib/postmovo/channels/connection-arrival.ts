// PostMovo fork: what the address says when a network's own sign-in returns to
// the app: the workspace and its new channels. The server writes the same names
// (`newChannelURL` in `oauth_flow.go`).
const channelsParam = 'new_channels';
const workspaceParam = 'workspace_id';

export type ConnectionArrival = {
	workspaceId: string;
	channelIds: string[];
	/** The address without what was read from it. */
	cleanHref: string;
};

/** Home names a workspace's first channel and what to do next; later ones join the list. */
export function connectionArrivalHref(
	workspaceId: string,
	channelIds: readonly string[],
	first: boolean
): string {
	const params = new URLSearchParams(first ? {} : { tab: 'channels' });
	params.set(workspaceParam, workspaceId);
	params.set(channelsParam, channelIds.join(','));
	return `${first ? '/home' : '/settings'}?${params}`;
}

export function readConnectionArrival(
	url: Pick<URL, 'pathname' | 'hash'> & { searchParams: Iterable<[string, string]> }
): ConnectionArrival | null {
	const params = new URLSearchParams([...url.searchParams]);
	const channelIds = (params.get(channelsParam) ?? '').split(',').filter(Boolean);
	if (!channelIds.length) return null;
	const workspaceId = params.get(workspaceParam) ?? '';
	params.delete(channelsParam);
	params.delete(workspaceParam);
	const search = params.toString();
	return {
		workspaceId,
		channelIds,
		cleanHref: `${url.pathname}${search ? `?${search}` : ''}${url.hash}`
	};
}
