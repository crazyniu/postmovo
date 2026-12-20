// PostMovo fork: Buffer's Settings rail. Destinations keep their upstream ids
// and panels; only their group, order and a few labels change.
import { m } from '#lib/paraglide/messages.js';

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
	'channel-groups',
	'schedule',
	'members',
	'people',
	'plan',
	'ownership',
	'developer',
	'webhooks',
	'integrations'
];

export function postmovoSettingsGroup(id: string, upstreamGroup: string): PostmovoSettingsGroup {
	switch (id) {
		case 'profile':
		case 'preferences':
		case 'notifications':
		case 'security':
			return 'account';
		case 'tags':
		case 'saved-replies':
			return 'features';
		case 'developer':
		case 'webhooks':
		case 'integrations':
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
