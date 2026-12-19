// PostMovo fork: Buffer's channel order. Channels dragged in the sidebar keep
// their place in every list that reads the workspace's accounts.
import { openPostQueryKeys } from '@openpost/query-catalog';
import { client } from '#lib/api/client.ts';
import { apiProblem, toUserMessage } from '#lib/errors.ts';
import { m } from '#lib/paraglide/messages.js';
import { queryClient } from '#lib/query/client.ts';
import { showToast } from '#lib/toast.ts';

// The channels in the order of ids; any channel the order leaves out follows.
export function orderedBy<T extends { id: string }>(channels: T[], ids: string[]): T[] {
	const rank = new Map(ids.map((id, index) => [id, index]));
	return channels
		.map((channel, index) => ({ channel, index }))
		.sort(
			(a, b) =>
				(rank.get(a.channel.id) ?? ids.length + a.index) -
				(rank.get(b.channel.id) ?? ids.length + b.index)
		)
		.map(({ channel }) => channel);
}

// Shows the new order at once and keeps the old one if saving fails.
export async function saveChannelOrder(workspaceId: string, ids: string[]): Promise<void> {
	const key = openPostQueryKeys.accounts(workspaceId);
	await queryClient.cancelQueries({ queryKey: key });
	const previous = queryClient.getQueryData<{ id: string }[]>(key);
	if (previous) queryClient.setQueryData(key, orderedBy(previous, ids));
	try {
		const result = await client.PUT('/accounts/order', {
			body: { workspace_id: workspaceId, account_ids: ids }
		});
		if (result.error) throw apiProblem(result);
	} catch (cause) {
		if (previous) queryClient.setQueryData(key, previous);
		showToast(toUserMessage(cause, m.postmovo_channel_order_failed()), 'error');
	}
	await queryClient.invalidateQueries({ queryKey: key });
}
