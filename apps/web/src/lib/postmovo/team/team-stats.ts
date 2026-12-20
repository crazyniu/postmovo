// PostMovo fork: counts for the team summary. Deactivated members are left
// out: they hold no seat.
export type TeamRole = 'admin' | 'editor' | 'approver' | 'viewer';

export type RoleCounts = { total: number } & { [role in TeamRole]: number };

function isTeamRole(role: string): role is TeamRole {
	return role === 'admin' || role === 'editor' || role === 'approver' || role === 'viewer';
}

export function roleCounts(members: readonly { role: string; status: string }[]): RoleCounts {
	const counts: RoleCounts = { total: 0, admin: 0, editor: 0, approver: 0, viewer: 0 };
	for (const member of members) {
		if (member.status !== 'active') continue;
		counts.total++;
		if (isTeamRole(member.role)) counts[member.role]++;
	}
	return counts;
}
