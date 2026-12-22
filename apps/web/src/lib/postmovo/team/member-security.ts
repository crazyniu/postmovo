// PostMovo fork: which members sign in with a second step, for the team
// list's 2FA mark. Only workspace admins can read it.
import { client } from '#lib/api/client.ts';
import { queryTransportRequest } from '#lib/query/transport.ts';

export function memberSecurityQueryOptions(workspaceId: string, enabled: boolean) {
	return {
		enabled: enabled && Boolean(workspaceId),
		staleTime: 60_000,
		queryKey: ['postmovo', 'member-security', workspaceId] as const,
		queryFn: async ({ signal }: { signal: AbortSignal }) => {
			// The mark is an extra: a failed read leaves the list without it.
			const { data } = await queryTransportRequest(signal, (requestSignal) =>
				client.GET('/workspaces/{id}/member-security', {
					params: { path: { id: workspaceId } },
					signal: requestSignal
				})
			);
			return new Map((data?.members ?? []).map((member) => [member.user_id, member.two_factor]));
		}
	};
}
