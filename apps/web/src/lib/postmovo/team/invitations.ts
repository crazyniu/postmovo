// Inviting several people at once: how a typed list of addresses is read, and
// what became of each one.
import { client } from '#lib/api/client.ts';
import { apiProblem, toUserMessage } from '#lib/errors.ts';
import { m } from '#lib/paraglide/messages.js';
import { whileSamePerson } from '#lib/query/authorization-boundary.ts';
import type { WorkspaceInvitation } from '#lib/settings/settings-data.ts';
import { inviteLinkNote, type TeamRole } from './members.ts';

export const inviteLimit = 10;

export interface InviteResult {
	email: string;
	/** The invitation's link comes once, with what to do with it. */
	link?: { url: string; note: string };
	/** Why this address was not invited. */
	failure?: string;
}

/** The addresses in a text, without repeats: commas, spaces and lines part them. */
export function typedAddresses(text: string): string[] {
	const seen = new Map<string, string>();
	for (const part of text.split(/[\s,;]+/)) {
		if (part && !seen.has(part.toLowerCase())) seen.set(part.toLowerCase(), part);
	}
	return [...seen.values()];
}

/** What keeps the list from being sent, or nothing. */
export function addressProblem(addresses: readonly string[]): string {
	if (!addresses.length) return m.settings_invite_email_required();
	const wrong = addresses.find((address) => !/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(address));
	if (wrong) return m.postmovo_team_invite_not_address({ value: wrong });
	return addresses.length > inviteLimit
		? m.postmovo_team_invite_too_many({ count: inviteLimit })
		: '';
}

export function invited(
	email: string,
	invitation: Pick<WorkspaceInvitation, 'accept_url' | 'email_delivery_status'>
): InviteResult {
	const { accept_url: url, email_delivery_status: delivery } = invitation;
	return { email, link: url ? { url, note: inviteLinkNote(delivery) } : undefined };
}

/** Invites the people one after the other; one refusal does not stop the rest. */
export async function invitePeople(
	workspaceId: string,
	addresses: readonly string[],
	role: TeamRole
): Promise<InviteResult[]> {
	const results: InviteResult[] = [];
	for (const email of whileSamePerson(addresses)) {
		try {
			const result = await client.POST('/workspaces/{id}/invitations', {
				params: { path: { id: workspaceId } },
				body: { email, role }
			});
			if (result.error !== undefined) throw apiProblem(result);
			results.push(invited(email, result.data));
		} catch (cause) {
			results.push({ email, failure: toUserMessage(cause, m.settings_invite_failed()) });
		}
	}
	return results;
}
