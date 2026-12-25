// What changed in the team: who came, went, or may do something else now.
import { client } from '#lib/api/client.ts';
import type { components } from '#lib/api/types.js';
import { m } from '#lib/paraglide/messages.js';
import { queryGET } from '#lib/query/transport.ts';
import { roleLabel } from './members.ts';

export type AccessEvent = components['schemas']['WorkspaceAccessEvent'];
type AccessEventsPage = components['schemas']['WorkspaceAccessEventsOutputBody'];

export const accessEventsKey = (workspaceId: string) =>
	['postmovo', 'access-events', workspaceId] as const;

export function accessEventsQueryOptions(workspaceId: string, enabled: boolean) {
	return {
		enabled: enabled && Boolean(workspaceId),
		queryKey: accessEventsKey(workspaceId),
		initialPageParam: '',
		getNextPageParam: (last: AccessEventsPage) =>
			last.has_more ? last.events?.at(-1)?.id : undefined,
		queryFn: async ({ signal, pageParam }: { signal: AbortSignal; pageParam: string }) => {
			const { data } = await queryGET({
				signal,
				fallback: m.postmovo_team_activity_failed(),
				request: (requestSignal) =>
					client.GET('/workspaces/{id}/access-events', {
						params: {
							path: { id: workspaceId },
							query: pageParam ? { before: pageParam } : {}
						},
						signal: requestSignal
					})
			});
			return data;
		}
	};
}

/** One change as a sentence; who made it stands beside it. */
export function accessEventText(event: AccessEvent): string {
	const person = event.subject_name;
	const role = roleLabel(event.role ?? '');
	switch (event.action) {
		case 'invitation.created':
			return m.postmovo_team_event_invited({ person, role });
		case 'invitation.resent':
			return m.postmovo_team_event_invited_again({ person });
		case 'invitation.revoked':
			return m.postmovo_team_event_invitation_cancelled({ person });
		case 'invitation.accepted':
			return m.postmovo_team_event_joined({ person, role });
		case 'member.role_changed':
			return event.previous_role
				? m.postmovo_team_event_role({ person, before: roleLabel(event.previous_role), role })
				: m.postmovo_team_event_role_now({ person, role });
		case 'member.deactivated':
			return m.postmovo_team_event_deactivated({ person });
		case 'member.reactivated':
			return m.postmovo_team_event_reactivated({ person });
		case 'member.removed':
			return m.postmovo_team_event_removed({ person });
		case 'member.left':
			return m.postmovo_team_event_left({ person });
		case 'api_key.revoked':
			return m.postmovo_team_event_key_revoked({ person });
	}
}
