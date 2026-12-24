import { describe, expect, it } from 'vitest';
import { getSettingsDestinations } from '#lib/settings-navigation.ts';
import { postmovoSettingsRank, settingsRailGroups } from './settings-groups.ts';

describe('the Settings menu', () => {
	it("lists the person's own sections, then the workspace's, without the pages of their own", () => {
		const groups = settingsRailGroups(
			getSettingsDestinations({
				workspaceLoading: false,
				workspace: {
					role: 'admin',
					can_edit: true,
					can_approve: false,
					organization_role: 'owner'
				}
			})
		);
		expect(groups.map(({ id, entries }) => [id, entries.map((entry) => entry.id)])).toEqual([
			[
				'account',
				['profile', 'security', 'notifications', 'integrations', 'preferences', 'apps', 'refer']
			],
			['workspace', ['general', 'plans', 'channel-groups', 'tags', 'saved-replies', 'snippets']]
		]);
	});

	it('puts unlisted ids last', () => {
		expect(postmovoSettingsRank('unlisted')).toBeGreaterThan(postmovoSettingsRank('snippets'));
	});
});
