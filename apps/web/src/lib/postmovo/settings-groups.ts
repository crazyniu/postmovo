// PostMovo fork: Buffer's Settings rail. Destinations keep their upstream ids
// and panels; only their group, order and a few labels change.
import { m } from '#lib/paraglide/messages.js';
import type { SettingsDestination } from '#lib/settings-navigation.ts';

export type PostmovoSettingsGroup = 'account' | 'organization' | 'features' | 'other' | 'instance';

export const postmovoSettingsGroups: readonly PostmovoSettingsGroup[] = [
	'account',
	'organization',
	'features',
	'other',
	'instance'
];

// Rail order inside each group; ids not listed keep their upstream order after these.
const order = [
	'profile',
	'preferences',
	'notifications',
	'security',
	'general',
	'channels',
	'schedule',
	'members',
	'people',
	'plans',
	'plan',
	'ownership',
	'tags',
	'channel-groups',
	'saved-replies',
	'snippets',
	'developer',
	'webhooks',
	'refer',
	'integrations',
	'apps'
];

export function postmovoSettingsGroup(id: string, upstreamGroup: string): PostmovoSettingsGroup {
	switch (id) {
		case 'profile':
		case 'preferences':
		case 'notifications':
		case 'security':
			return 'account';
		case 'tags':
		case 'channel-groups':
		case 'saved-replies':
		case 'snippets':
			return 'features';
		case 'developer':
		case 'webhooks':
		case 'refer':
		case 'integrations':
		case 'apps':
			return 'other';
	}
	return upstreamGroup === 'instance' ? 'instance' : 'organization';
}

export function postmovoSettingsRank(id: string): number {
	const index = order.indexOf(id);
	return index === -1 ? order.length : index;
}

export function postmovoSettingsLabel(id: string): string | undefined {
	switch (id) {
		case 'members':
			return m.postmovo_settings_team();
		case 'developer':
			return m.postmovo_settings_api();
		case 'plan':
			return m.postmovo_settings_billing();
	}
	return undefined;
}

function groupLabel(group: PostmovoSettingsGroup): string {
	switch (group) {
		case 'account':
			return m.common_account();
		case 'organization':
			return m.settings_audit_organization();
		case 'features':
			return m.settings_configuration_features();
		case 'other':
			return m.postmovo_settings_other();
		case 'instance':
			return m.settings_instance();
	}
}

export interface SettingsRailGroup {
	id: PostmovoSettingsGroup;
	label: string;
	entries: SettingsDestination[];
}

/** The destinations a person can open, in Buffer's groups and order. */
export function settingsRailGroups(
	destinations: readonly SettingsDestination[]
): SettingsRailGroup[] {
	return postmovoSettingsGroups
		.map((id) => ({
			id,
			label: groupLabel(id),
			entries: destinations
				.filter((destination) => postmovoSettingsGroup(destination.id, destination.group) === id)
				.toSorted((left, right) => postmovoSettingsRank(left.id) - postmovoSettingsRank(right.id))
		}))
		.filter((group) => group.entries.length > 0);
}
