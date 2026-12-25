// The rows of the Members page: people in the workspace, then open invitations.
import { m } from '#lib/paraglide/messages.js';
import type {
	TeamMember,
	WorkspaceInvitation,
	WorkspaceTeam
} from '#lib/settings/settings-data.ts';

export const teamRoles = ['admin', 'editor', 'approver', 'viewer'] as const;
export type TeamRole = (typeof teamRoles)[number];

export function isTeamRole(role: string): role is TeamRole {
	return teamRoles.some((known) => known === role);
}

const roleLabels = {
	admin: m.settings_role_admin,
	editor: m.settings_role_editor,
	approver: m.settings_role_approver,
	viewer: m.settings_role_viewer
} satisfies Record<TeamRole, () => string>;

export function roleLabel(role: string): string {
	return isTeamRole(role) ? roleLabels[role]() : role;
}

/** What a role may do; approvers can be limited to the posts they review. */
export function roleDescription(role: TeamRole, reviewOnly: boolean): string {
	switch (role) {
		case 'admin':
			return m.settings_role_admin_description();
		case 'editor':
			return m.settings_role_editor_description();
		case 'approver':
			return reviewOnly
				? m.settings_approver_review_only_description()
				: m.settings_role_approver_description();
		case 'viewer':
			return m.settings_role_viewer_description();
	}
}

export type TeamStatus = 'active' | 'inactive' | 'pending';
interface TeamRowBase {
	id: string;
	name: string;
	/** The address below the name, when there is a name. */
	email: string;
	role: string;
	status: TeamStatus;
}
export type TeamRow = TeamRowBase &
	(
		| { kind: 'member'; member: TeamMember }
		| { kind: 'invitation'; invitation: WorkspaceInvitation }
	);

/** An accepted invitation is a member, and a cancelled one is gone. */
function isOpen(invitation: WorkspaceInvitation): boolean {
	return invitation.status !== 'accepted' && invitation.status !== 'revoked';
}

export function teamRows(team: Pick<WorkspaceTeam, 'members' | 'invitations'>): TeamRow[] {
	return [
		...team.members.map(
			(member): TeamRow => ({
				kind: 'member',
				id: member.user_id,
				name: member.display_name || member.email,
				email: member.email,
				role: member.role,
				status: member.status,
				member
			})
		),
		...team.invitations.filter(isOpen).map(
			(invitation): TeamRow => ({
				kind: 'invitation',
				id: invitation.id,
				name: invitation.email,
				email: invitation.email,
				role: invitation.role,
				status: 'pending',
				invitation
			})
		)
	];
}

export interface TeamFilter {
	search: string;
	role: '' | TeamRole;
	statuses: string[];
}

export function filterTeam(rows: readonly TeamRow[], filter: TeamFilter): TeamRow[] {
	const wanted = filter.search.trim().toLocaleLowerCase();
	return rows.filter(
		(row) =>
			(!filter.role || row.role === filter.role) &&
			(!filter.statuses.length || filter.statuses.includes(row.status)) &&
			(!wanted || `${row.name} ${row.email}`.toLocaleLowerCase().includes(wanted))
	);
}

/** A workspace keeps at least one active admin, so the last one can't be changed. */
export function isLastAdmin(members: readonly TeamMember[], member: TeamMember): boolean {
	const isAdmin = (one: TeamMember) => one.role === 'admin' && one.status === 'active';
	return isAdmin(member) && members.filter(isAdmin).length === 1;
}

interface InvitationState {
	label: string;
	tone: 'secondary' | 'warning';
	hint?: string;
}

export function invitationState(status: WorkspaceInvitation['status']): InvitationState {
	switch (status) {
		case 'expired':
			return { label: m.settings_invitation_status_expired(), tone: 'warning' };
		case 'delivery_failed':
			return {
				label: m.settings_invitation_delivery_failed(),
				tone: 'warning',
				hint: m.settings_invitation_delivery_action()
			};
		case 'delivery_unavailable':
			return {
				label: m.settings_invitation_delivery_unavailable(),
				tone: 'warning',
				hint: m.settings_invitation_delivery_action()
			};
		default:
			return { label: m.common_pending(), tone: 'secondary' };
	}
}

/** What to do with a new invitation's link, which is shown once. */
export function inviteLinkNote(delivery: WorkspaceInvitation['email_delivery_status']): string {
	switch (delivery) {
		case 'created':
		case 'queued':
			return m.settings_invite_delivery_queued();
		case 'sent':
		case 'delivered':
			return m.settings_invite_delivery_sent();
		case 'failed':
			return m.settings_invite_delivery_failed();
		default:
			return m.settings_invite_delivery_unavailable();
	}
}
