import { describe, expect, it } from 'vitest';
import {
	bottomEntries,
	developerEntries,
	frameEntryOf,
	frameEntryShown,
	frameTrail,
	inSettingsMenu,
	mainEntries,
	type FrameEntryID
} from './navigation.ts';

const editor = { role: 'editor', can_approve: false, can_edit: true };
const viewer = { role: 'viewer', can_approve: false, can_edit: false };
const approver = { role: 'approver', can_approve: true, can_edit: false };
const client = { ...approver, review_only_access: true };

function shown(workspace: Parameters<typeof frameEntryShown>[1], linksHidden = false) {
	return [...mainEntries, ...developerEntries, ...bottomEntries]
		.map((entry) => entry.id)
		.filter((id: FrameEntryID) => frameEntryShown(id, workspace, { linksHidden }));
}

describe('the sidebar', () => {
	it('shows an editor everything but approvals', () => {
		expect(shown(editor)).toEqual([
			'home',
			'connections',
			'posts',
			'analytics',
			'inbox',
			'create',
			'links',
			'media',
			'api-keys',
			'webhooks',
			'logs',
			'members',
			'settings'
		]);
	});

	it('leaves out what a member cannot use', () => {
		expect(shown(viewer, true)).toEqual([
			'home',
			'connections',
			'posts',
			'analytics',
			'inbox',
			'media',
			'api-keys',
			'logs',
			'members',
			'settings'
		]);
		expect(shown(approver)).toContain('approvals');
		expect(shown(client)).toEqual(['posts', 'approvals', 'settings']);
	});
});

describe('the top bar', () => {
	it.each([
		['/connections', 'connections'],
		['/channels/abc', 'connections'],
		['/', 'posts'],
		['/calendar', 'posts'],
		['/publications/abc', 'posts'],
		['/analytics/links/clicks', 'links'],
		['/settings', 'settings']
	])('knows where %s belongs', (pathname, id) => {
		expect(frameEntryOf(pathname)?.id).toBe(id);
	});

	it('names a page inside its section, and a page of its own alone', () => {
		expect(frameTrail('/settings', 'Profile')).toEqual(['Settings', 'Profile']);
		expect(frameTrail('/connections', 'Connections')).toEqual(['Connections']);
		expect(frameTrail('/inbox/notifications', 'Notifications')).toEqual(['Notifications']);
		expect(frameTrail('/media', '')).toEqual(['Media library']);
	});

	it('opens the Settings menu on Settings only', () => {
		expect(inSettingsMenu('/settings')).toBe(true);
		expect(inSettingsMenu('/members')).toBe(false);
		expect(inSettingsMenu('/home')).toBe(false);
	});
});
