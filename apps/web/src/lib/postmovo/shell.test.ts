import { describe, expect, it } from 'vitest';
import { removedRoutePath } from './shell.ts';

describe('old addresses', () => {
	it('sends the addresses of removed pages to one that exists', () => {
		expect(removedRoutePath('/video-editor/abc')).toBe('/publications');
		expect(removedRoutePath('/studio')).toBe('/publications');
		expect(removedRoutePath('/templates')).toBe('/publications');
		expect(removedRoutePath('/record')).toBe('/publications');
		expect(removedRoutePath('/recordings')).toBeNull();
		expect(removedRoutePath('/prompts')).toBe('/publications');
		expect(removedRoutePath('/workflows/reposts')).toBe('/publications');
		expect(removedRoutePath('/automations')).toBe('/publications');
		expect(removedRoutePath('/grow')).toBe('/publications');
		expect(removedRoutePath('/themes')).toBe('/settings?tab=preferences');
		expect(removedRoutePath('/themes/custom')).toBe('/settings?tab=preferences');
	});

	it("sends upstream's pages to the ones that replaced them", () => {
		expect(removedRoutePath('/ideate/')).toBe('/create');
		expect(removedRoutePath('/inbox')).toBe('/community');
		expect(removedRoutePath('/inbox/engagement', '?item=comment-1')).toBe('/community');
		expect(removedRoutePath('/analytics')).toBe('/insights');
	});

	it("keeps a network's sign-in result on the way from the old Accounts page", () => {
		expect(removedRoutePath('/accounts')).toBe('/connections');
		expect(removedRoutePath('/accounts', '?oauth_status=failed&workspace_id=ws-1')).toBe(
			'/connections?oauth_status=failed&workspace_id=ws-1'
		);
	});
});
