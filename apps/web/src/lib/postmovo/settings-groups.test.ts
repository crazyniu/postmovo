import { describe, expect, it } from 'vitest';
import { postmovoSettingsGroup, postmovoSettingsRank } from './settings-groups.ts';

describe('postmovoSettingsGroup', () => {
	it('regroups the rail like Buffer', () => {
		expect(postmovoSettingsGroup('security')).toBe('account');
		expect(postmovoSettingsGroup('developer')).toBe('other');
		expect(postmovoSettingsGroup('refer')).toBe('other');
		expect(postmovoSettingsGroup('apps')).toBe('other');
		expect(postmovoSettingsGroup('members')).toBe('organization');
		expect(postmovoSettingsGroup('plans')).toBe('organization');
	});

	it('orders Team before billing and unlisted ids last', () => {
		expect(postmovoSettingsRank('members')).toBeLessThan(postmovoSettingsRank('plans'));
		expect(postmovoSettingsRank('refer')).toBeLessThan(postmovoSettingsRank('integrations'));
		expect(postmovoSettingsRank('unlisted')).toBeGreaterThan(postmovoSettingsRank('plans'));
	});
});
