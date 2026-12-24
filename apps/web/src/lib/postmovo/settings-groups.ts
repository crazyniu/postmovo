// PostMovo fork: the Settings menu. What is the person's own first, then the
// workspace; destinations with a page of their own stay out of it.
import { m } from '#lib/paraglide/messages.js';
import type { SettingsDestination } from '#lib/settings-navigation.ts';

export type PostmovoSettingsGroup = 'account' | 'workspace';

const groups: readonly PostmovoSettingsGroup[] = ['account', 'workspace'];

// Menu order inside each group; ids not listed come after these.
const order = [
	'profile',
	'security',
	'notifications',
	'integrations',
	'preferences',
	'apps',
	'refer',
	'general',
	'plans',
	'channel-groups',
	'tags',
	'saved-replies',
	'snippets'
];

export function postmovoSettingsRank(id: string): number {
	const index = order.indexOf(id);
	return index === -1 ? order.length : index;
}

export interface SettingsRailGroup {
	id: PostmovoSettingsGroup;
	label: string;
	entries: SettingsDestination[];
}

/** The sections of Settings a person can open, in menu order. */
export function settingsRailGroups(
	destinations: readonly SettingsDestination[]
): SettingsRailGroup[] {
	return groups
		.map((id) => ({
			id,
			label: id === 'account' ? m.common_account() : m.settings_workspace(),
			entries: destinations
				.filter(
					(destination) =>
						!destination.ownPage && (destination.group === 'you') === (id === 'account')
				)
				.toSorted((left, right) => postmovoSettingsRank(left.id) - postmovoSettingsRank(right.id))
		}))
		.filter((group) => group.entries.length > 0);
}
