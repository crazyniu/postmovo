// PostMovo fork: which channels stay in use on a plan for fewer than are
// connected. Until somebody chooses, the server locks the newest.
import { client } from '#lib/api/client.ts';
import { apiProblem } from '#lib/errors.ts';
import { queryGET } from '#lib/query/transport.ts';
import { m } from '#lib/paraglide/messages.js';
import { storePlan } from './plan-standing.svelte.ts';

/** The channels to choose from, and how many of them the plan has room for. */
export function planChannelsQueryOptions(workspaceId: string) {
	return {
		queryKey: ['postmovo', 'plan-channels', workspaceId] as const,
		// Channels come and go elsewhere: what is chosen from is as of now.
		gcTime: 0,
		staleTime: 0,
		queryFn: async ({ signal }: { signal: AbortSignal }) => {
			const { data } = await queryGET({
				signal,
				fallback: m.postmovo_channels_load_failed(),
				request: (requestSignal) =>
					client.GET('/workspaces/{id}/plan/channels', {
						params: { path: { id: workspaceId } },
						signal: requestSignal
					})
			});
			return data;
		}
	};
}

/** Keeps these channels in use and locks the others there were to choose from. */
export async function keepChannels(
	workspaceId: string,
	channelIds: Iterable<string>
): Promise<void> {
	const result = await client.PUT('/workspaces/{id}/plan/channels', {
		params: { path: { id: workspaceId } },
		body: { channel_ids: [...channelIds] }
	});
	if (result.error !== undefined) throw apiProblem(result);
	storePlan(workspaceId, result.data);
}
