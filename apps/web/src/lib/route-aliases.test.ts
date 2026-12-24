import { describe, expect, it } from 'vitest';
import { redirectOwnSettingsPage } from './route-aliases.ts';

function target(address: string): string | null {
	try {
		redirectOwnSettingsPage(new URL(address, 'https://app.example.com'));
		return null;
	} catch (thrown) {
		// SAFETY: the function throws nothing but SvelteKit's redirect.
		return (thrown as { location: string }).location;
	}
}

describe('old Settings addresses', () => {
	it('lead to the page the section has become, with the rest of the query', () => {
		expect(target('/settings?tab=channels')).toBe('/connections');
		expect(target('/settings?tab=channels&oauth_status=failed&workspace_id=ws-1')).toBe(
			'/connections?oauth_status=failed&workspace_id=ws-1'
		);
		expect(target('/settings?tab=tokens')).toBe('/api-keys');
	});

	it('stay where the section is still in Settings', () => {
		expect(target('/settings')).toBeNull();
		expect(target('/settings?tab=security')).toBeNull();
	});
});
