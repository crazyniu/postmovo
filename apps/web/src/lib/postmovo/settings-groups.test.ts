import { describe, expect, it } from 'vitest';
import { postmovoSettingsGroup, postmovoSettingsRank } from './settings-groups.ts';

describe('postmovoSettingsGroup', () => {
	it('regroups the rail like Buffer and keeps instance settings apart', () => {
		expect(postmovoSettingsGroup('security', 'you')).toBe('account');
		expect(postmovoSettingsGroup('developer', 'you')).toBe('other');
		expect(postmovoSettingsGroup('refer', 'you')).toBe('other');
		expect(postmovoSettingsGroup('apps', 'you')).toBe('other');
		expect(postmovoSettingsGroup('members', 'workspace')).toBe('organization');
		expect(postmovoSettingsGroup('plan', 'organization')).toBe('organization');
		expect(postmovoSettingsGroup('users', 'instance')).toBe('instance');
	});

	it('orders Team before billing and unlisted ids last', () => {
		expect(postmovoSettingsRank('members')).toBeLessThan(postmovoSettingsRank('plan'));
		expect(postmovoSettingsRank('refer')).toBeLessThan(postmovoSettingsRank('integrations'));
		expect(postmovoSettingsRank('unlisted')).toBeGreaterThan(postmovoSettingsRank('ownership'));
	});
});
