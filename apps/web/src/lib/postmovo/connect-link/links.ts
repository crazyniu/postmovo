// Connect links made in the app: somebody without a PostMovo account signs in
// at the network and the channel joins this workspace.
import { client } from '#lib/api/client.ts';
import type { components } from '#lib/api/types.js';
import { apiProblem, toUserMessage } from '#lib/errors.ts';
import { m } from '#lib/paraglide/messages.js';
import {
	captureQueryMutationSession,
	queryMutationSessionIsCurrent
} from '#lib/query/authorization-boundary.ts';
import { queryClient } from '#lib/query/client.ts';
import { queryGET } from '#lib/query/transport.ts';
import { showToast } from '#lib/toast.ts';
import { copyText } from '../kit/copy.ts';

export type ConnectLink = components['schemas']['ConnectLink'];

/** How many days a link may work. */
export const connectLinkDays = [1, 7, 30] as const;
/** Long enough for somebody to answer a message. */
export const usualConnectLinkDays = 7;

const queryKey = (workspaceId: string) => ['postmovo', 'connect-links', workspaceId] as const;

/** The newest links, and the networks a new one can offer. */
export function connectLinksQueryOptions(workspaceId: string) {
	return {
		staleTime: 30_000,
		refetchOnWindowFocus: true,
		enabled: Boolean(workspaceId),
		queryKey: queryKey(workspaceId),
		queryFn: async ({ signal }: { signal: AbortSignal }) => {
			const { data } = await queryGET({
				signal,
				fallback: m.postmovo_connect_links_failed(),
				request: (requestSignal) =>
					client.GET('/connect-links', {
						params: { query: { workspace_id: workspaceId } },
						signal: requestSignal
					})
			});
			return data;
		}
	};
}

const refresh = (workspaceId: string) =>
	queryClient.invalidateQueries({ queryKey: queryKey(workspaceId) });

/**
 * Makes a link and copies it; without networks it offers every one. A link that
 * arrives when somebody else is signed in by now is not handed to them.
 */
export async function createConnectLink(
	workspaceId: string,
	platforms: readonly string[],
	days: number = usualConnectLinkDays
): Promise<boolean> {
	const session = captureQueryMutationSession();
	try {
		const result = await client.POST('/connect-links', {
			body: {
				workspace_id: workspaceId,
				platforms: platforms.length ? [...platforms] : undefined,
				expires_in_days: days
			}
		});
		if (!result.data) throw apiProblem(result);
		if (!queryMutationSessionIsCurrent(session)) return false;
		void refresh(workspaceId);
		await copyText(result.data.url ?? '');
		return true;
	} catch (cause) {
		if (queryMutationSessionIsCurrent(session))
			showToast(toUserMessage(cause, m.postmovo_connect_link_create_failed()), 'error');
		return false;
	}
}

export async function revokeConnectLink(workspaceId: string, linkId: string): Promise<void> {
	try {
		const result = await client.DELETE('/connect-links/{id}', {
			params: { path: { id: linkId }, query: { workspace_id: workspaceId } }
		});
		if (result.error) throw apiProblem(result);
	} finally {
		void refresh(workspaceId);
	}
}
