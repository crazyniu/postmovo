import { m } from '#lib/paraglide/messages.js';
import type { ThemeIconRole } from '@openpost/ui/themes/index';
import { isSettingsTabAvailable } from '#lib/app-navigation.ts';

export type SettingsDestinationGroup = 'you' | 'workspace' | 'organization';
export type SettingsLoadingVariant = 'profile' | 'cards' | 'list' | 'form';

/**
 * Who can use a destination, matching what the server refuses:
 * - everyone: any signed-in member.
 * - workspace-editor: Workspace admins and editors (`can_edit`).
 * - workspace-admin: Workspace admins.
 * - organization-admin: Organization owners and admins.
 */
export type SettingsDestinationAccess =
	| 'everyone'
	| 'workspace-editor'
	| 'workspace-admin'
	| 'organization-admin';

/** The signed-in person's standing, as Settings needs it to pick destinations. */
export interface SettingsAccess {
	/** True while the workspace list is still loading. */
	workspaceLoading: boolean;
	/** The current workspace, or null while it loads. */
	workspace:
		| {
				role: string;
				can_edit: boolean;
				can_approve: boolean;
				review_only_access?: boolean;
				organization_role: 'owner' | 'admin' | 'member';
		  }
		| null
		| undefined;
}

interface SettingsDestinationDefinition {
	id: string;
	group: SettingsDestinationGroup;
	label: () => string;
	loadingVariant: SettingsLoadingVariant;
	access: SettingsDestinationAccess;
	aliases?: readonly string[];
	/** A page of its own in the app's menu instead of a section of Settings. */
	path?: string;
}

const settingsDestinationDefinitions = [
	{
		id: 'profile',
		group: 'you',
		label: m.common_profile,
		loadingVariant: 'profile',
		access: 'everyone',
		aliases: ['account']
	},
	{
		id: 'preferences',
		group: 'you',
		label: m.common_preferences,
		loadingVariant: 'form',
		access: 'everyone',
		// PostMovo fork: light and dark are the only appearance choice.
		aliases: ['appearance']
	},
	{
		id: 'notifications',
		group: 'you',
		label: m.common_notifications,
		loadingVariant: 'cards',
		access: 'everyone'
	},
	{
		id: 'security',
		group: 'you',
		label: m.settings_security,
		loadingVariant: 'cards',
		access: 'everyone'
	},
	{
		id: 'developer',
		group: 'you',
		label: m.postmovo_apps_api,
		loadingVariant: 'list',
		access: 'everyone',
		aliases: ['tokens'],
		path: '/api-keys'
	},
	// PostMovo fork: connect AI assistants over MCP.
	{
		id: 'integrations',
		group: 'you',
		label: m.postmovo_settings_integrations,
		loadingVariant: 'cards',
		access: 'everyone'
	},
	// PostMovo fork: Buffer's Refer a Friend.
	{
		id: 'refer',
		group: 'you',
		label: m.postmovo_settings_refer,
		loadingVariant: 'cards',
		access: 'everyone'
	},
	// PostMovo fork: Buffer's Apps & Extras.
	{
		id: 'apps',
		group: 'you',
		label: m.postmovo_settings_apps,
		loadingVariant: 'cards',
		access: 'everyone'
	},
	{
		id: 'general',
		group: 'workspace',
		label: m.common_general,
		loadingVariant: 'form',
		access: 'workspace-admin',
		aliases: ['workspace', 'media']
	},
	{
		id: 'members',
		group: 'workspace',
		label: m.settings_members,
		loadingVariant: 'cards',
		access: 'everyone',
		aliases: ['team'],
		path: '/members'
	},
	// PostMovo fork: every connected account, with its state.
	{
		id: 'channels',
		group: 'workspace',
		label: m.postmovo_nav_connections,
		loadingVariant: 'list',
		access: 'everyone',
		aliases: ['accounts', 'social-accounts'],
		path: '/connections'
	},
	// PostMovo fork: Buffer's channel groups, picked together in the composer.
	{
		id: 'channel-groups',
		group: 'workspace',
		label: m.postmovo_groups_title,
		loadingVariant: 'list',
		access: 'workspace-editor'
	},
	// PostMovo fork: Buffer's tags for posts and ideas.
	{
		id: 'tags',
		group: 'workspace',
		label: m.common_tags,
		loadingVariant: 'list',
		access: 'workspace-editor'
	},
	// PostMovo fork: Buffer's saved replies, offered in Community.
	{
		id: 'saved-replies',
		group: 'workspace',
		label: m.postmovo_replies_title,
		loadingVariant: 'list',
		access: 'workspace-editor'
	},
	// PostMovo fork: Buffer's snippets, inserted from the composer.
	{
		id: 'snippets',
		group: 'workspace',
		label: m.postmovo_snippets_title,
		loadingVariant: 'list',
		access: 'workspace-editor'
	},
	// PostMovo fork: signed event deliveries to the workspace's own server.
	{
		id: 'webhooks',
		group: 'workspace',
		label: m.postmovo_settings_webhooks,
		loadingVariant: 'list',
		access: 'workspace-editor',
		path: '/webhooks'
	},
	// PostMovo fork: Buffer's Plans and billing with per-channel pricing.
	{
		id: 'plans',
		group: 'organization',
		label: m.postmovo_settings_billing,
		loadingVariant: 'cards',
		access: 'organization-admin',
		aliases: ['billing', 'plan', 'organization']
	}
] as const satisfies readonly SettingsDestinationDefinition[];

export type SettingsTabID = (typeof settingsDestinationDefinitions)[number]['id'];
export type SettingsDestinationID = SettingsTabID;
type DeclaredSettingsDestination = (typeof settingsDestinationDefinitions)[number];
/** What the Settings page shows itself, without the pages of their own. */
export type SettingsPanelID = Exclude<DeclaredSettingsDestination, { readonly path: string }>['id'];

export interface SettingsDestination {
	id: SettingsDestinationID;
	group: SettingsDestinationGroup;
	label: string;
	loadingVariant: SettingsLoadingVariant;
	/** Where it opens: its own page, or its section of Settings. */
	href: string;
	/** Whether it is a page of its own, outside the Settings menu. */
	ownPage: boolean;
}

function meetsAccess(access: SettingsDestinationAccess, context: SettingsAccess): boolean {
	if (access === 'everyone') return true;
	const workspace = context.workspace;
	// Until the workspace loads, keep the requested destination so a deep link
	// does not bounce away. With no workspace at all, nothing scoped to one shows.
	if (!workspace) return context.workspaceLoading;
	const organizationAdmin =
		workspace.organization_role === 'owner' || workspace.organization_role === 'admin';
	switch (access) {
		case 'workspace-editor':
			return workspace.can_edit;
		case 'workspace-admin':
			return workspace.role === 'admin';
		case 'organization-admin':
			return organizationAdmin;
	}
}

function isVisible(destination: DeclaredSettingsDestination, context: SettingsAccess): boolean {
	if (destination.group === 'workspace' && !context.workspace && !context.workspaceLoading)
		return false;
	return (
		meetsAccess(destination.access, context) &&
		isSettingsTabAvailable(context.workspace, destination.id)
	);
}

/** The destinations this person can use, in rail order. */
export function getSettingsDestinations(context: SettingsAccess): SettingsDestination[] {
	return settingsDestinationDefinitions
		.filter((destination) => isVisible(destination, context))
		.map((destination) => resolveSettingsDestination(destination));
}

export function getSettingsDestination(id: SettingsDestinationID): SettingsDestination {
	const destination = settingsDestinationDefinitions.find((candidate) => candidate.id === id);
	if (!destination) throw new Error(`Unknown settings destination: ${id}`);
	return resolveSettingsDestination(destination);
}

function declaredDestination(value: string | null): DeclaredSettingsDestination | undefined {
	if (!value) return undefined;
	return settingsDestinationDefinitions.find((candidate) => {
		const aliases: readonly string[] = 'aliases' in candidate ? candidate.aliases : [];
		return candidate.id === value || aliases.includes(value);
	});
}

function ownPath(destination: DeclaredSettingsDestination): string | undefined {
	return 'path' in destination ? destination.path : undefined;
}

/** The page a `?tab=` value of the old Settings menu has become, or null. */
export function settingsOwnPage(value: string | null): string | null {
	const destination = declaredDestination(value);
	return (destination && ownPath(destination)) ?? null;
}

/** Whether this person may open a destination, also while the workspace loads. */
export function canOpenSettings(id: SettingsTabID, context: SettingsAccess): boolean {
	return settingsDestinationDefinitions.some(
		(destination) => destination.id === id && isVisible(destination, context)
	);
}

/**
 * The section of Settings a `?tab=` value opens. A section this person cannot
 * use, and any other value, opens Profile.
 */
export function normalizeSettingsTab(
	value: string | null,
	context: SettingsAccess
): SettingsPanelID {
	const destination = declaredDestination(value);
	if (destination && !('path' in destination) && isVisible(destination, context))
		return destination.id;
	return 'profile';
}

function resolveSettingsDestination(destination: DeclaredSettingsDestination): SettingsDestination {
	const path = ownPath(destination);
	return {
		id: destination.id,
		group: destination.group,
		label: destination.label(),
		loadingVariant: destination.loadingVariant,
		href: path ?? `/settings?tab=${destination.id}`,
		ownPage: path !== undefined
	};
}

/** The rail and page-header icon for each destination. */
export const settingsDestinationIcons = {
	profile: 'user',
	preferences: 'controls',
	notifications: 'notification',
	security: 'security',
	developer: 'code',
	integrations: 'sparkles',
	refer: 'share',
	apps: 'devices',
	general: 'settings',
	members: 'users',
	channels: 'plugin',
	'channel-groups': 'layout',
	tags: 'tag',
	'saved-replies': 'reply',
	snippets: 'file',
	webhooks: 'swap',
	plans: 'billing'
} satisfies Record<SettingsDestinationID, ThemeIconRole>;
