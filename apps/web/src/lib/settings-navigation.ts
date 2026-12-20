import type { ReadonlyURL } from '$app/state';
import { settingsTabHidden } from '#lib/postmovo/settings-areas.ts';
import { postmovoSettingsLabel } from '#lib/postmovo/settings-groups.ts';
import { m } from '#lib/paraglide/messages.js';
import type { ThemeIconRole } from '@openpost/ui/themes/index';
import { isSettingsTabAvailable } from '#lib/app-navigation.ts';

export type SettingsDestinationGroup = 'you' | 'workspace' | 'organization' | 'instance';
export type SettingsLoadingVariant = 'profile' | 'cards' | 'list' | 'form';

/**
 * Who can use a destination, matching what the server refuses:
 * - everyone: any signed-in member.
 * - workspace-editor: Workspace admins and editors (`can_edit`).
 * - workspace-admin: Workspace admins.
 * - workspace-theme: Workspace admins and Organization owners and admins.
 * - organization-admin: Organization owners and admins.
 * - organization-owner: owners of any Organization. Audit and Ownership list
 *   every Organization the person owns, so the current workspace's
 *   Organization does not decide.
 * - instance-admin: instance admins.
 */
export type SettingsDestinationAccess =
	| 'everyone'
	| 'workspace-editor'
	| 'workspace-admin'
	| 'workspace-theme'
	| 'organization-admin'
	| 'organization-owner'
	| 'instance-admin';

/** The signed-in person's standing, as Settings needs it to pick destinations. */
export interface SettingsAccess {
	instanceAdmin: boolean;
	/** Hosted (Paddle) billing only exists on the cloud edition. */
	hostedBilling: boolean;
	/** True while the workspace list is still loading. */
	workspaceLoading: boolean;
	/** Whether the person owns any Organization, in any workspace they belong to. */
	ownsAnyOrganization: boolean;
	/** PostMovo: feature areas hidden from this person. */
	hiddenAreas?: readonly string[];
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
	/** Only the hosted edition offers this destination. */
	hostedOnly?: boolean;
	/**
	 * The destination lives elsewhere now. It never renders inside Settings;
	 * `settingsTabRedirect` sends visitors to its current home.
	 */
	moved?: boolean;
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
		access: 'everyone'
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
		label: m.settings_developer,
		loadingVariant: 'list',
		access: 'everyone',
		aliases: ['tokens']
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
		id: 'appearance',
		group: 'workspace',
		label: m.common_appearance,
		loadingVariant: 'cards',
		access: 'workspace-theme'
	},
	{
		id: 'brand',
		group: 'workspace',
		label: m.image_editor_brand,
		loadingVariant: 'form',
		access: 'workspace-editor'
	},
	{
		id: 'schedule',
		group: 'workspace',
		label: m.settings_posting_schedule,
		loadingVariant: 'list',
		access: 'workspace-admin'
	},
	{
		id: 'members',
		group: 'workspace',
		label: m.settings_members,
		loadingVariant: 'cards',
		access: 'everyone',
		aliases: ['team']
	},
	// PostMovo fork: Buffer's Settings › Channels.
	{
		id: 'channels',
		group: 'workspace',
		label: m.postmovo_sidebar_channels,
		loadingVariant: 'list',
		access: 'everyone'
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
		access: 'workspace-editor'
	},
	{
		id: 'people',
		group: 'organization',
		label: m.settings_people,
		loadingVariant: 'cards',
		access: 'organization-admin'
	},
	{
		id: 'branding',
		group: 'organization',
		label: m.settings_branding,
		loadingVariant: 'form',
		access: 'organization-admin',
		aliases: ['app-branding']
	},
	// PostMovo fork: Buffer's Plans and billing with per-channel pricing. It
	// links to upstream's plan page for the subscription itself.
	{
		id: 'plans',
		group: 'organization',
		label: m.postmovo_settings_billing,
		loadingVariant: 'cards',
		access: 'organization-admin',
		aliases: ['billing']
	},
	{
		id: 'plan',
		group: 'organization',
		label: m.settings_plan,
		loadingVariant: 'cards',
		access: 'organization-admin',
		aliases: ['organization'],
		hostedOnly: true
	},
	{
		id: 'sso',
		group: 'organization',
		label: m.settings_sso,
		loadingVariant: 'cards',
		access: 'organization-admin'
	},
	{
		id: 'audit',
		group: 'organization',
		label: m.settings_audit_title,
		loadingVariant: 'cards',
		access: 'organization-owner'
	},
	{
		id: 'ownership',
		group: 'organization',
		label: m.settings_ownership_heading,
		loadingVariant: 'form',
		access: 'organization-owner'
	},
	{
		id: 'instance',
		group: 'instance',
		label: m.settings_instance,
		loadingVariant: 'list',
		access: 'instance-admin'
	},
	{
		id: 'configuration',
		group: 'instance',
		label: m.settings_configuration,
		loadingVariant: 'list',
		access: 'instance-admin'
	},
	{
		id: 'ai-prompts',
		group: 'instance',
		label: m.settings_ai_prompts,
		loadingVariant: 'form',
		access: 'instance-admin'
	},
	{
		id: 'users',
		group: 'instance',
		label: m.settings_instance_users,
		loadingVariant: 'list',
		access: 'instance-admin'
	},
	{
		id: 'instance-audit',
		group: 'instance',
		label: m.settings_instance_audit_title,
		loadingVariant: 'form',
		access: 'instance-admin'
	},
	// Destinations that moved out of Settings. They stay addressable so old
	// `?tab=` URLs and aliases keep resolving, then redirect.
	{
		id: 'accounts',
		group: 'workspace',
		label: m.accounts_heading,
		loadingVariant: 'list',
		access: 'everyone',
		aliases: ['social-accounts'],
		moved: true
	},
	{
		id: 'reposts',
		group: 'workspace',
		label: m.common_reposts,
		loadingVariant: 'list',
		access: 'everyone',
		moved: true
	}
] as const satisfies readonly SettingsDestinationDefinition[];

export type SettingsTabID = (typeof settingsDestinationDefinitions)[number]['id'];
export type SettingsDestinationID = SettingsTabID;
type DeclaredSettingsDestination = (typeof settingsDestinationDefinitions)[number];

export interface SettingsDestination {
	id: SettingsDestinationID;
	group: SettingsDestinationGroup;
	label: string;
	loadingVariant: SettingsLoadingVariant;
}

function meetsAccess(access: SettingsDestinationAccess, context: SettingsAccess): boolean {
	if (access === 'everyone') return true;
	if (access === 'instance-admin') return context.instanceAdmin;
	if (access === 'organization-owner')
		return context.ownsAnyOrganization || context.workspaceLoading;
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
		case 'workspace-theme':
			return workspace.role === 'admin' || organizationAdmin;
		case 'organization-admin':
			return organizationAdmin;
	}
}

function isVisible(destination: DeclaredSettingsDestination, context: SettingsAccess): boolean {
	if ('moved' in destination && destination.moved) return false;
	if (settingsTabHidden(destination.id, context.hiddenAreas)) return false;
	if ('hostedOnly' in destination && destination.hostedOnly && !context.hostedBilling) return false;
	if (destination.group === 'workspace' && !context.workspace && !context.workspaceLoading)
		return false;
	return (
		meetsAccess(destination.access, context) &&
		isSettingsTabAvailable(context.workspace, destination.id)
	);
}

/** The destinations this person can use, in rail order. */
export function getSettingsDestinations(context: SettingsAccess): SettingsDestination[] {
	return (
		settingsDestinationDefinitions
			.filter((destination) => isVisible(destination, context))
			// PostMovo fork: the subscription page opens from Plans and billing.
			.filter((destination) => destination.id !== 'plan')
			.map((destination) => resolveSettingsDestination(destination))
	);
}

export function getSettingsDestination(id: SettingsDestinationID): SettingsDestination {
	const destination = settingsDestinationDefinitions.find((candidate) => candidate.id === id);
	if (!destination) throw new Error(`Unknown settings destination: ${id}`);
	return resolveSettingsDestination(destination);
}

/**
 * The destination a `?tab=` value opens. A destination this person cannot use
 * opens the first one they can use in the same group, so a workspace link
 * lands on Members rather than leaving the workspace. Otherwise General,
 * Members, then Profile.
 */
export function normalizeSettingsTab(value: string | null, context: SettingsAccess): SettingsTabID {
	const destination = value
		? settingsDestinationDefinitions.find((candidate) => {
				const aliases: readonly string[] = 'aliases' in candidate ? candidate.aliases : [];
				return candidate.id === value || aliases.includes(value);
			})
		: undefined;
	if (
		destination &&
		(('moved' in destination && destination.moved) || isVisible(destination, context))
	)
		return destination.id;
	const sameGroup = destination
		? settingsDestinationDefinitions.find(
				(candidate) => candidate.group === destination.group && isVisible(candidate, context)
			)
		: undefined;
	if (sameGroup) return sameGroup.id;
	const fallback = settingsDestinationDefinitions.find(
		(candidate) =>
			(candidate.id === 'general' || candidate.id === 'members') && isVisible(candidate, context)
	);
	return fallback ? fallback.id : 'profile';
}

/**
 * Whether any workspace this person belongs to sits in an Organization they own.
 * An empty list means it is unknown (the Ownership route skips the workspace
 * bootstrap), so Audit and Ownership stay reachable and their panels decide.
 */
export function ownsAnyOrganization(
	workspaces: readonly { organization_role: 'owner' | 'admin' | 'member' }[]
): boolean {
	return (
		workspaces.length === 0 ||
		workspaces.some((workspace) => workspace.organization_role === 'owner')
	);
}

/** Whether this person can open a Settings destination; hide links to ones they cannot. */
export function canOpenSettingsTab(id: SettingsTabID, context: SettingsAccess): boolean {
	const destination = settingsDestinationDefinitions.find((candidate) => candidate.id === id);
	return Boolean(destination && isVisible(destination, context));
}

/**
 * Where a moved destination now lives, or null when the tab renders in
 * Settings. Query parameters survive the move so deep links and OAuth
 * callbacks keep working.
 */
export function settingsTabRedirect(id: SettingsDestinationID, url: ReadonlyURL): string | null {
	if (id === 'accounts') {
		const params = new URLSearchParams(url.search);
		params.delete('tab');
		const search = params.toString();
		return `/accounts${search ? `?${search}` : ''}${url.hash}`;
	}
	if (id === 'reposts') return '/workflows/reposts';
	return null;
}

function resolveSettingsDestination(destination: DeclaredSettingsDestination): SettingsDestination {
	// PostMovo fork: Buffer's names for Team, API and billing.
	const label = postmovoSettingsLabel(destination.id) ?? destination.label();
	return {
		id: destination.id,
		group: destination.group,
		label,
		loadingVariant: destination.loadingVariant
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
	apps: 'plugin',
	general: 'settings',
	brand: 'image',
	schedule: 'time',
	members: 'users',
	channels: 'plugin',
	'channel-groups': 'layout',
	tags: 'tag',
	'saved-replies': 'reply',
	snippets: 'file',
	webhooks: 'link',
	plans: 'billing',
	plan: 'billing',
	appearance: 'appearance',
	sso: 'key',
	audit: 'history',
	ownership: 'organization',
	people: 'users',
	branding: 'appearance',
	instance: 'storage',
	configuration: 'settings',
	'ai-prompts': 'sparkles',
	users: 'users',
	'instance-audit': 'history',
	accounts: 'settings',
	reposts: 'settings'
} satisfies Record<SettingsDestinationID, ThemeIconRole>;
