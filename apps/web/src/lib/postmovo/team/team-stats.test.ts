import { describe, expect, it } from 'vitest';
import { roleCounts } from './team-stats.ts';

describe('roleCounts', () => {
	it('counts active members by role and leaves deactivated ones out', () => {
		expect(
			roleCounts([
				{ role: 'admin', status: 'active' },
				{ role: 'editor', status: 'active' },
				{ role: 'editor', status: 'inactive' },
				{ role: 'viewer', status: 'active' }
			])
		).toEqual({ total: 3, admin: 1, editor: 1, approver: 0, viewer: 1 });
	});
});
