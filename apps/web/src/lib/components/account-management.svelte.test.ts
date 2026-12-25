import { QueryClientProvider } from '@tanstack/svelte-query';
import { afterEach, expect, it, vi } from 'vitest';
import { page } from 'vitest/browser';
import { cleanup, render } from 'vitest-browser-svelte';
import { client, type SocialAccount, type Workspace } from '#lib/api/client.ts';
import { queryClient } from '#lib/query/client.ts';
import { auth } from '#lib/stores/auth.ts';
import { userProfileDefaults } from '#lib/test-fixtures/user-profile.ts';
import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
import AccountManagement from './account-management.svelte';
import '../../routes/layout.css';

afterEach(() => {
	cleanup();
	workspaceCtx.currentWorkspace = null;
	vi.restoreAllMocks();
	queryClient.clear();
});

function setupWorkspace(instanceAdmin = false) {
	const workspace = {
		id: 'workspace-google-business',
		name: 'Google Business test',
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
		id: 'google-business-user',
		email: 'google-business@example.com',
		username: 'google-business',
		is_admin: instanceAdmin,
		is_managed: false,
		has_password: true,
		legal_acceptance_required: false,
		email_verified: true,
		created_at: workspace.created_at
	});
	return workspace;
}

const links = {
	billingHref: '/settings?tab=billing',
	mastodonCallbackHref: '/accounts/mastodon/callback',
	pixelfedCallbackHref: '/accounts/pixelfed/callback'
};

it('starts Google Business OAuth in the selected workspace', async () => {
	const workspace = setupWorkspace();
	const url = 'https://accounts.google.com/o/oauth2/v2/auth?state=test-state';
	const get = vi.spyOn(client, 'GET').mockImplementation(async (path) => {
		const response = new Response();
		switch (path) {
			case '/accounts':
				return { data: [], response };
			case '/accounts/providers':
				return {
					data: [
						{
							platform: 'googlebusiness',
							display_name: 'Google Business',
							auth_mode: 'oauth',
							configured: true,
							status: 'available',
							readiness: { state: 'healthy', connectable: true }
						}
					],
					response
				};
			case '/accounts/{platform}/auth-url':
				return { data: { url }, response };
			default:
				throw new Error(`Unexpected account endpoint: ${path}`);
		}
	});
	const onContinue = vi.fn();

	render(
		AccountManagement,
		{
			workspace,
			links,
			onContinue,
			onConnected: vi.fn()
		},
		{ wrapper: QueryClientProvider, wrapperProps: { client: queryClient } }
	);

	await page.getByTestId('provider-card-googlebusiness').click();
	// No step in between: the tile leads straight to the network's sign-in.
	await expect.poll(() => onContinue.mock.calls.length).toBe(1);
	await expect.element(page.getByRole('dialog')).not.toBeInTheDocument();
	expect(get).toHaveBeenCalledWith(
		'/accounts/{platform}/auth-url',
		expect.objectContaining({
			params: {
				path: { platform: 'googlebusiness' },
				query: expect.objectContaining({ workspace_id: workspace.id })
			}
		})
	);
	await expect
		.poll(() => onContinue.mock.calls)
		.toEqual([[{ kind: 'external-oauth', url, workspaceID: workspace.id }]]);
});

it('names a network that still reviews the app as coming soon and offers nothing to press', async () => {
	vi.spyOn(client, 'GET').mockImplementation(async (path) => {
		const response = new Response();
		if (path === '/accounts') return { data: [], response };
		if (path !== '/accounts/providers') throw new Error('Unexpected request');
		return {
			response,
			data: ['tiktok', 'instagram', 'x'].map((platform) => {
				const open = platform === 'tiktok';
				return {
					platform,
					auth_mode: 'oauth',
					status: open ? 'available' : 'planned',
					configured: open,
					readiness: { state: open ? 'healthy' : 'degraded', connectable: open }
				};
			})
		};
	});
	render(
		AccountManagement,
		{ workspace: setupWorkspace(), links, onContinue: vi.fn(), onConnected: vi.fn() },
		{ wrapper: QueryClientProvider, wrapperProps: { client: queryClient } }
	);

	await expect.element(page.getByTestId('provider-card-tiktok')).toBeEnabled();
	for (const platform of ['instagram', 'x']) {
		const network = page.getByTestId(`provider-card-${platform}`);
		await expect.element(network).toHaveTextContent('Coming soon');
		await expect.element(network).toBeDisabled();
	}
});

async function openNetwork(platform: string, authMode = 'oauth', reconnecting?: SocialAccount) {
	const workspace = { ...setupWorkspace(), can_edit: false };
	const onContinue = vi.fn();
	const onCancel = vi.fn();
	vi.spyOn(client, 'GET').mockImplementation(async (path) => {
		const response = new Response();
		if (path === '/accounts') return { data: [], response };
		if (path === '/accounts/{platform}/auth-url') {
			return { data: { url: 'https://native.example/login' }, response };
		}
		if (path !== '/accounts/providers') throw new Error('Unexpected request');
		return {
			response,
			data: [
				{
					platform,
					auth_mode: authMode,
					status: 'available',
					configured: true,
					configured_connection_modes: ['instagram_login', 'oauth'],
					readiness: { state: 'healthy', connectable: true }
				}
			]
		};
	});
	render(
		AccountManagement,
		{ workspace, links, onContinue, onConnected: vi.fn(), reconnecting, onCancel },
		{ wrapper: QueryClientProvider, wrapperProps: { client: queryClient } }
	);
	if (!reconnecting) await page.getByTestId(`provider-card-${platform}`).click();
	return { workspace, onContinue, onCancel };
}

it('names an account that signs in again, asks only for its password and ends when closed', async () => {
	// SAFETY: the sign-in reads only these fields of an account.
	const signedOut = {
		id: 'account-1',
		platform: 'lemmy',
		account_username: 'juniper',
		instance_url: 'https://lemmy.example'
	} as SocialAccount;
	const { onCancel } = await openNetwork('lemmy', 'app_password', signedOut);
	const dialog = page.getByRole('dialog', { name: 'Reconnect juniper · Lemmy' });
	await expect
		.element(dialog.getByLabelText('Server address'))
		.toHaveValue('https://lemmy.example');
	await expect.element(dialog.getByLabelText('Username')).toHaveValue('juniper');
	const password = dialog.getByLabelText('Password', { exact: true });
	await expect.element(password).toHaveValue('');
	await password.fill('correct horse');
	await expect.element(password).toHaveAttribute('type', 'password');
	await dialog.getByRole('button', { name: 'Show password' }).click();
	await expect.element(password).toHaveAttribute('type', 'text');
	expect(onCancel).not.toHaveBeenCalled();
	await dialog.getByRole('button', { name: 'Cancel' }).click();
	await expect.poll(() => onCancel.mock.calls.length).toBe(1);
});

it('goes on to the network after the Instagram method is chosen again', async () => {
	// SAFETY: the sign-in reads only these fields of an account.
	const signedOut = {
		id: 'account-2',
		platform: 'instagram',
		account_username: 'juniper',
		instance_url: ''
	} as SocialAccount;
	const { onContinue, onCancel } = await openNetwork('instagram', 'oauth', signedOut);
	await page.getByRole('button', { name: /Continue with Instagram/ }).click();
	await expect.poll(() => onContinue.mock.calls.length).toBe(1);
	expect(onCancel).not.toHaveBeenCalled();
});

it('offers both Instagram sign-ins, the direct one first', async () => {
	await openNetwork('instagram');
	const dialog = page.getByRole('dialog', { name: 'Connect Instagram' });
	await expect
		.element(dialog.getByRole('button', { name: /Continue with Instagram/ }))
		.toHaveFocus();
	await expect
		.element(dialog.getByRole('button', { name: /Continue with Facebook/ }))
		.toBeEnabled();
});

it('signs in with the Instagram method that was chosen', async () => {
	const { workspace, onContinue } = await openNetwork('instagram');
	await page.getByRole('button', { name: /Continue with Instagram/ }).click();
	await expect
		.poll(() => onContinue.mock.calls)
		.toEqual([
			[
				{
					kind: 'external-oauth',
					url: 'https://native.example/login',
					workspaceID: workspace.id
				}
			]
		]);
	expect(client.GET).toHaveBeenCalledWith(
		'/accounts/{platform}/auth-url',
		expect.objectContaining({
			params: {
				path: { platform: 'instagram' },
				query: { workspace_id: workspace.id, connection_mode: 'instagram_login' }
			}
		})
	);
});

it('asks for an app password to connect Bluesky', async () => {
	await openNetwork('bluesky', 'app_password');
	await expect.element(page.getByRole('dialog', { name: 'Connect Bluesky' })).toBeVisible();
	await expect.element(page.getByLabelText(/App password/i)).toBeVisible();
});
