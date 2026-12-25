import { describe, expect, it } from 'vitest';
import {
	bottomEntries,
	developerEntries,
	frameEntryOf,
	frameEntryShown,
	framePageOf,
	framePages,
	frameSection,
	frameTitle,
	inSettingsMenu,
	mainEntries,
	type FrameEntryID
} from './navigation.ts';

const admin = { role: 'admin', can_approve: true, can_edit: true };
const editor = { role: 'editor', can_approve: false, can_edit: true };
const viewer = { role: 'viewer', can_approve: false, can_edit: false };
const approver = { role: 'approver', can_approve: true, can_edit: false };
const client = { ...approver, review_only_access: true };

function shown(
	workspace: Parameters<typeof frameEntryShown>[1],
	{ linksHidden = false, hasTeam = false } = {}
) {
	return [...mainEntries, ...developerEntries, ...bottomEntries]
		.map((entry) => entry.id)
		.filter((id: FrameEntryID) => frameEntryShown(id, workspace, { linksHidden, hasTeam }));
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

	it('opens the pages of a section, unless there is only one to open', () => {
		const posts = frameEntryOf('/channels/abc');
		expect(framePages(posts, editor).map((page) => page.id)).toEqual(['all', 'queues']);
		expect(framePageOf(posts, '/channels/abc')?.id).toBe('queues');
		expect(framePageOf(posts, '/calendar')?.id).toBe('all');
		expect(framePages(posts, client)).toEqual([]);
		const inbox = frameEntryOf('/community/mentions');
		expect(framePageOf(inbox, '/community/mentions')?.id).toBe('mentions');
		expect(framePageOf(inbox, '/community')?.id).toBe('comments');
		expect(framePageOf(frameEntryOf('/insights/inbox'), '/insights/inbox')?.id).toBe('inbox');
		expect(framePageOf(frameEntryOf('/create/feeds'), '/create/feeds')?.id).toBe('feeds');
		expect(framePages(frameEntryOf('/media'), editor)).toEqual([]);
	});

	it('leaves out what a member cannot use', () => {
		expect(shown(viewer, { linksHidden: true })).toEqual([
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

	it('shows an admin approvals once somebody else can ask for one', () => {
		expect(shown(admin)).not.toContain('approvals');
		expect(shown(admin, { hasTeam: true })).toContain('approvals');
		expect(shown(editor, { hasTeam: true })).not.toContain('approvals');
	});
});

describe('the top bar', () => {
	it.each([
		['/connections', 'connections'],
		['/channels/abc', 'posts'],
		['/queues', 'posts'],
		['/', 'posts'],
		['/calendar', 'posts'],
		['/publications/abc', 'posts'],
		['/analytics/links/clicks', 'links'],
		['/settings', 'settings']
	])('knows where %s belongs', (pathname, id) => {
		expect(frameEntryOf(pathname)?.id).toBe(id);
	});

	it('writes the section before its further pages', () => {
		expect(frameSection('/publications')).toBeNull();
		expect(frameSection('/queues')?.id).toBe('posts');
		expect(frameSection('/media')).toBeNull();
	});

	it('names the page, or its section until the page has said its name', () => {
		expect(frameTitle('/settings', 'Profile')).toBe('Profile');
		expect(frameTitle('/connections', 'Connections')).toBe('Connections');
		expect(frameTitle('/inbox/notifications', 'Notifications')).toBe('Notifications');
		expect(frameTitle('/media', '')).toBe('Media library');
	});

	it('opens the Settings menu on Settings only', () => {
		expect(inSettingsMenu('/settings')).toBe(true);
		expect(inSettingsMenu('/members')).toBe(false);
		expect(inSettingsMenu('/home')).toBe(false);
	});
});
