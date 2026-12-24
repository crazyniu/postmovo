import { afterEach, expect, it, vi } from 'vitest';
import { page } from 'vitest/browser';
import { cleanup, render } from 'vitest-browser-svelte';
import type { Workspace } from '#lib/api/client.ts';
import { auth } from '#lib/stores/auth.ts';
import { userProfileDefaults } from '#lib/test-fixtures/user-profile.ts';
import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
import ConnectionReturn from './connection-return.svelte';
import '../../../routes/layout.css';

// A shallow navigation updates page.shallow while page.url remains the loaded URL.
type AccountRoute = {
	url: URL;
	shallow: { url: URL } | null;
};
const route = vi.hoisted(
	(): AccountRoute => ({
		url: new URL('https://app.example/settings?tab=channels'),
		shallow: null
	})
);
const navigate = vi.hoisted(() =>
	vi.fn(async (href: string, options?: { shallow?: boolean }) => {
		await Promise.resolve();
		if (options?.shallow) route.shallow = { url: new URL(href, route.url) };
		else route.url = new URL(href, route.url);
	})
);
// oxlint-disable-next-line anti-slop/no-module-mocking
vi.mock('$app/state', () => ({ page: route }));
// oxlint-disable-next-line anti-slop/no-module-mocking
vi.mock('$app/navigation', () => ({ goto: navigate }));

afterEach(() => {
	cleanup();
	workspaceCtx.currentWorkspace = null;
	route.shallow = null;
	navigate.mockClear();
	vi.restoreAllMocks();
});

function setupWorkspace() {
	const workspace = {
		id: 'workspace-channels',
		name: 'Channels test',
		avatar_url: '',
		color: '',
		created_at: '2026-09-01T10:00:00Z',
		organization_id: '',
		organization_name: '',
		organization_role: 'owner',
		role: 'admin',
		can_edit: true,
		can_connect: true,
		can_approve: true,
		sso_required: false,
		sso_authenticated: true,
		sso_identity_linked: true,
		review_only_access: false
	} satisfies Workspace;
	auth.setUser({
		...userProfileDefaults,
		id: 'channels-user',
		email: 'channels@example.com',
		username: 'channels',
		is_admin: false,
		is_managed: false,
		has_password: true,
		legal_acceptance_required: false,
		email_verified: true,
		created_at: workspace.created_at
	});
	return workspace;
}

it('shows why a sign-in failed and keeps the Channels address without the result', async () => {
	setupWorkspace();
	route.url = new URL(
		'https://app.example/settings?tab=channels&oauth_status=failed&oauth_reason=facebook_no_pages'
	);
	render(ConnectionReturn);
	const notice = page.getByText(/Facebook/);
	await expect.element(notice).toBeVisible();
	expect((route.shallow?.url ?? route.url).href).toBe('https://app.example/settings?tab=channels');
	await page.getByRole('button', { name: 'Dismiss' }).click();
	await expect.element(notice).not.toBeInTheDocument();
});
