import { describe, expect, it } from 'vitest';
import type { TeamMember, WorkspaceInvitation } from '#lib/settings/settings-data.ts';
import { filterTeam, invitationState, isLastAdmin, teamRows } from './members.ts';

const member = (id: string, role: string, extra: Partial<TeamMember> = {}): TeamMember => ({
	user_id: id,
	email: `${id}@example.com`,
	role,
	status: 'active',
	created_at: '2026-12-01T00:00:00Z',
	updated_at: '2026-12-01T00:00:00Z',
	...extra
});
const invitation = (
	id: string,
	status: WorkspaceInvitation['status'],
	role = 'viewer'
): WorkspaceInvitation => ({
	id,
	workspace_id: 'w1',
	invited_by_user_id: 'ana',
	email: `${id}@example.com`,
	role,
	status,
	email_delivery_status: 'sent',
	last_sent_at: '2026-12-01T00:00:00Z',
	created_at: '2026-12-01T00:00:00Z',
	expires_at: '2026-12-08T00:00:00Z'
});
const all = { search: '', role: '', statuses: [] } as const;
const ids = (rows: { id: string }[]) => rows.map((row) => row.id);

const team = teamRows({
	members: [
		member('ana', 'admin', { display_name: 'Ana Lima' }),
		member('ben', 'editor'),
		member('cleo', 'editor', { status: 'inactive' })
	],
	invitations: [
		invitation('dan', 'sent'),
		invitation('eva', 'expired', 'editor'),
		invitation('fay', 'accepted'),
		invitation('gus', 'revoked')
	]
});

describe('teamRows', () => {
	it('puts members before the invitations that are still open', () => {
		expect(ids(team)).toEqual(['ana', 'ben', 'cleo', 'dan', 'eva']);
		expect(team.map((row) => row.name).slice(0, 2)).toEqual(['Ana Lima', 'ben@example.com']);
	});
});

describe('filterTeam', () => {
	it('finds people by name and by address', () => {
		expect(ids(filterTeam(team, { ...all, statuses: [], search: ' lima ' }))).toEqual(['ana']);
		expect(ids(filterTeam(team, { ...all, statuses: [], search: 'ANA@' }))).toEqual(['ana']);
	});

	it('combines role and status', () => {
		expect(ids(filterTeam(team, { ...all, statuses: [], role: 'editor' }))).toEqual([
			'ben',
			'cleo',
			'eva'
		]);
		expect(
			ids(filterTeam(team, { ...all, role: 'editor', statuses: ['inactive', 'pending'] }))
		).toEqual(['cleo', 'eva']);
	});
});

describe('isLastAdmin', () => {
	it('counts active admins only', () => {
		const ana = member('ana', 'admin');
		const former = member('former', 'admin', { status: 'inactive' });
		expect(isLastAdmin([ana, former, member('ben', 'editor')], ana)).toBe(true);
		expect(isLastAdmin([ana, former], former)).toBe(false);
		expect(isLastAdmin([ana, member('second', 'admin')], ana)).toBe(false);
	});
});

describe('invitationState', () => {
	it('marks the invitations that need another link', () => {
		expect(invitationState('delivered').tone).toBe('secondary');
		for (const status of ['expired', 'delivery_failed', 'delivery_unavailable'] as const)
			expect(invitationState(status).tone).toBe('warning');
	});
});
