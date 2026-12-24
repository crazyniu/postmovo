import { describe, expect, it } from 'vitest';
import {
	canOpenSettings,
	getSettingsDestination,
	getSettingsDestinations,
	normalizeSettingsTab,
	settingsOwnPage,
	type SettingsAccess
} from './settings-navigation.ts';

type Workspace = NonNullable<SettingsAccess['workspace']>;

function member(
	role: string,
	organizationRole: Workspace['organization_role'],
	extra: Partial<Workspace> = {}
): Workspace {
	return {
		role,
		can_edit: role === 'admin' || role === 'editor',
		can_approve: false,
		review_only_access: false,
		organization_role: organizationRole,
		...extra
	};
}

function access(workspace: Workspace): SettingsAccess {
	return { workspace, workspaceLoading: false };
}

function visible(context: SettingsAccess) {
	return getSettingsDestinations(context).map((destination) => destination.id);
}

const personal = [
	'profile',
	'preferences',
	'notifications',
	'security',
	'developer',
	'integrations',
	'refer'
];

describe('settings destinations by role', () => {
	it('gives an Organization owner every Workspace and Organization destination in order', () => {
		expect(visible(access(member('admin', 'owner')))).toEqual([
			...personal,
			'general',
			'members',
			'channels',
			'channel-groups',
			'tags',
			'saved-replies',
			'snippets',
			'webhooks',
			'plans'
		]);
	});

	it('gives an Organization admin Plans and billing too', () => {
		expect(visible(access(member('admin', 'admin')))).toContain('plans');
	});

	it('shows an Organization member only the Workspace destinations their role can use', () => {
		expect(visible(access(member('editor', 'member')))).toEqual([
			...personal,
			'members',
			'channels',
			'channel-groups',
			'tags',
			'saved-replies',
			'snippets',
			'webhooks'
		]);
		expect(visible(access(member('viewer', 'member')))).toEqual([
			...personal,
			'members',
			'channels'
		]);
		expect(visible(access(member('admin', 'member')))).toEqual([
			...personal,
			'general',
			'members',
			'channels',
			'channel-groups',
			'tags',
			'saved-replies',
			'snippets',
			'webhooks'
		]);
	});

	it('confines a review-only approver to personal destinations', () => {
		const confined = member('approver', 'member', { can_approve: true, review_only_access: true });
		expect(visible(access(confined))).toEqual([
			'profile',
			'preferences',
			'notifications',
			'security'
		]);
	});

	it('opens Plans and billing under its old names too', () => {
		const owner = access(member('admin', 'owner'));
		expect(visible(owner)).toContain('plans');
		for (const name of ['plans', 'billing', 'plan', 'organization']) {
			expect(normalizeSettingsTab(name, owner)).toBe('plans');
		}
	});
});

describe('normalizeSettingsTab', () => {
	it('resolves aliases', () => {
		const owner = access(member('admin', 'owner'));
		expect(normalizeSettingsTab('account', owner)).toBe('profile');
		expect(normalizeSettingsTab('appearance', owner)).toBe('preferences');
		expect(normalizeSettingsTab('workspace', owner)).toBe('general');
		expect(normalizeSettingsTab('apps', owner)).toBe('integrations');
	});

	it('opens Profile for everything else', () => {
		expect(normalizeSettingsTab(null, access(member('admin', 'owner')))).toBe('profile');
		expect(normalizeSettingsTab('general', access(member('viewer', 'member')))).toBe('profile');
		expect(normalizeSettingsTab('plans', access(member('editor', 'member')))).toBe('profile');
		expect(normalizeSettingsTab('channels', access(member('admin', 'owner')))).toBe('profile');
		expect(normalizeSettingsTab('nonsense', access(member('viewer', 'member')))).toBe('profile');
	});

	it('hides workspace and Organization destinations when there is no workspace', () => {
		const none: SettingsAccess = {
			workspace: null,
			workspaceLoading: false
		};
		expect(visible(none)).toEqual(personal);
		expect(normalizeSettingsTab('general', none)).toBe('profile');
	});

	it('keeps the requested destination while the workspace loads', () => {
		const loading: SettingsAccess = {
			workspace: null,
			workspaceLoading: true
		};
		expect(normalizeSettingsTab('plans', loading)).toBe('plans');
		expect(normalizeSettingsTab('nonsense', loading)).toBe('profile');
	});
});

describe('pages that left Settings', () => {
	it('knows the page an old address has become', () => {
		expect(settingsOwnPage('channels')).toBe('/connections');
		expect(settingsOwnPage('accounts')).toBe('/connections');
		expect(settingsOwnPage('team')).toBe('/members');
		expect(settingsOwnPage('tokens')).toBe('/api-keys');
		expect(settingsOwnPage('webhooks')).toBe('/webhooks');
		expect(settingsOwnPage('profile')).toBeNull();
		expect(settingsOwnPage(null)).toBeNull();
		expect(getSettingsDestination('members').href).toBe('/members');
		expect(getSettingsDestination('profile').href).toBe('/settings?tab=profile');
	});

	it('opens them for the people who can use them', () => {
		expect(canOpenSettings('webhooks', access(member('editor', 'member')))).toBe(true);
		expect(canOpenSettings('webhooks', access(member('viewer', 'member')))).toBe(false);
		expect(canOpenSettings('webhooks', { workspace: null, workspaceLoading: true })).toBe(true);
	});
});
