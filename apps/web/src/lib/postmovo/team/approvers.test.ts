import { describe, expect, it } from 'vitest';
import { approversFor } from './approvers.ts';

const member = (user_id: string, role: string, status = 'active') => ({ user_id, role, status });
const names = (members: { user_id: string }[]) => members.map((one) => one.user_id);

describe('approversFor', () => {
	it('lets an editor ask the admin of a team of two', () => {
		const team = [member('owner', 'admin'), member('writer', 'editor')];
		expect(names(approversFor(team, 'writer'))).toEqual(['owner']);
		expect(approversFor(team, 'owner')).toEqual([]);
	});

	it('leaves out people who cannot approve or no longer belong to the team', () => {
		const team = [
			member('client', 'approver'),
			member('former', 'approver', 'inactive'),
			member('reader', 'viewer'),
			member('second', 'admin'),
			member('writer', 'editor')
		];
		expect(names(approversFor(team, 'writer'))).toEqual(['client', 'second']);
		expect(names(approversFor(team, 'second'))).toEqual(['client']);
	});

	it('knows nobody before the team has loaded', () => {
		expect(approversFor(undefined, 'writer')).toEqual([]);
	});
});
