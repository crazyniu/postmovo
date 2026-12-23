import { QueryClientProvider } from '@tanstack/svelte-query';
import { afterEach, expect, it, vi } from 'vitest';
import { page } from 'vitest/browser';
import { cleanup, render } from 'vitest-browser-svelte';
import { client, type Workspace } from '#lib/api/client.ts';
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
			onAccountsChanged: vi.fn(),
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

async function openNetwork({
	platform = 'instagram',
	authMode = 'oauth',
	native = false,
	available = true,
	readiness = native ? 'healthy' : 'needs_configuration'
}: {
	platform?: string;
	authMode?: string;
	native?: boolean;
	available?: boolean;
	readiness?: string;
} = {}) {
	const workspace = { ...setupWorkspace(), can_edit: false };
	const onContinue = vi.fn();
	const onConnected = vi.fn();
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
					status: native ? 'available' : readiness,
					configured: native,
					configured_connection_modes: native ? ['instagram_login', 'oauth'] : [],
					readiness: { state: readiness, connectable: native },
					zernio_available: available
				}
			]
		};
	});
	render(
		AccountManagement,
		{
			workspace,
			links,
			onContinue,
			onConnected,
			onAccountsChanged: vi.fn()
		},
		{ wrapper: QueryClientProvider, wrapperProps: { client: queryClient } }
	);
	await page.getByTestId(`provider-card-${platform}`).click();
	return { workspace, onContinue, onConnected };
}

const viaZernio = () =>
	page.getByRole('dialog').getByRole('button', { name: /Continue with Zernio/ });

it('keeps native Instagram sign-in options when Zernio is unavailable', async () => {
	await openNetwork({ native: true, available: false });
	await expect.element(page.getByRole('button', { name: /Continue with Instagram/ })).toBeEnabled();
	await expect.element(page.getByRole('button', { name: /Continue with Facebook/ })).toBeEnabled();
	await expect
		.element(page.getByRole('button', { name: /Continue with Zernio/ }))
		.not.toBeInTheDocument();
});

it('keeps native Instagram sign-in first and all connection choices in view on a small phone', async () => {
	await page.viewport(320, 568);
	try {
		await openNetwork({ native: true });
		const dialog = page.getByRole('dialog', { name: 'Connect Instagram' });
		await expect.element(viaZernio()).toBeVisible();
		await expect
			.element(dialog.getByRole('button', { name: /Continue with Instagram/ }))
			.toHaveFocus();
		await expect
			.element(dialog.getByRole('button', { name: /Continue with Facebook/ }))
			.toBeEnabled();
		const panel = dialog.element();
		expect(panel.scrollHeight).toBeLessThanOrEqual(panel.clientHeight);
		expect(panel.scrollWidth).toBeLessThanOrEqual(panel.clientWidth);
	} finally {
		await page.viewport(1280, 800);
	}
});

it.each([
	{ platform: 'instagram', authMode: 'oauth', readiness: 'needs_configuration' },
	{ platform: 'linkedin', authMode: 'oauth', readiness: 'disabled' },
	{ platform: 'slack', authMode: 'zernio', readiness: 'healthy' },
	{ platform: 'whatsapp', authMode: 'zernio', readiness: 'healthy' }
])('lets a member sign in to $platform through Zernio without key access', async (network) => {
	const url = 'https://login.example/authorize';
	const post = vi.spyOn(client, 'POST').mockResolvedValue({
		data: { auth_url: url },
		response: new Response()
	});
	const { workspace, onContinue, onConnected } = await openNetwork({
		...network,
		native: network.readiness === 'healthy'
	});
	await expect
		.element(page.getByRole('button', { name: /Set up Zernio|Manage Zernio|Continue to / }))
		.not.toBeInTheDocument();
	await viaZernio().click();
	expect(post).toHaveBeenCalledWith(
		'/accounts/zernio/connect',
		expect.objectContaining({
			body: { workspace_id: workspace.id, platform: network.platform }
		})
	);
	await expect
		.poll(() => onContinue.mock.calls)
		.toEqual([
			[
				{
					kind: 'external-oauth',
					url,
					workspaceID: workspace.id
				}
			]
		]);
	expect(onConnected).not.toHaveBeenCalled();
});

it('offers Facebook Login for an Instagram account originally linked that way through Zernio', async () => {
	const { workspace } = await openNetwork();
	const post = vi
		.spyOn(client, 'POST')
		.mockResolvedValue({ data: { auth_url: 'https://login.example/' }, response: new Response() });
	await page
		.getByRole('button', { name: 'Use Facebook Login through Zernio' })
		.click({ timeout: 1000 });
	expect(post).toHaveBeenCalledWith(
		'/accounts/zernio/connect',
		expect.objectContaining({
			body: { workspace_id: workspace.id, platform: 'instagram', login_method: 'facebook_login' }
		})
	);
});

it.each([
	['linkedin', 'LinkedIn'],
	['tiktok', 'TikTok']
])('offers direct %s sign-in alongside Zernio', async (platform, name) => {
	const { onContinue } = await openNetwork({ platform, native: true });
	await expect.element(viaZernio()).toBeEnabled();
	await page.getByRole('button', { name: 'Continue to ' + name }).click();
	await expect.poll(() => onContinue.mock.calls[0]?.[0].url).toBe('https://native.example/login');
});

it('keeps native Instagram OAuth independent of the Zernio choice', async () => {
	const post = vi.spyOn(client, 'POST').mockRejectedValue(new Error('Unexpected request'));
	const { workspace, onContinue } = await openNetwork({ native: true });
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
	expect(post).not.toHaveBeenCalled();
});

it('keeps Bluesky on its native app password flow', async () => {
	await openNetwork({
		platform: 'bluesky',
		authMode: 'app_password',
		native: true,
		available: false
	});
	await expect.element(viaZernio()).not.toBeInTheDocument();
	await expect.element(page.getByRole('dialog', { name: 'Connect Bluesky' })).toBeVisible();
	await expect.element(page.getByLabelText(/App password/i)).toBeVisible();
});

it('rejects unsafe authorization URLs without reflecting provider data', async () => {
	const { onContinue } = await openNetwork();
	vi.spyOn(client, 'POST').mockResolvedValue({
		data: { auth_url: 'javascript:alert("secret")' },
		response: new Response()
	});
	await viaZernio().click();
	await expect
		.element(page.getByTestId('provider-connection-error'))
		.toHaveTextContent(/Couldn’t connect through Zernio/);
	expect(document.body.textContent).not.toContain('secret');
	expect(onContinue).not.toHaveBeenCalled();
});

it('connects one Slack channel without reflecting errors containing a bot token', async () => {
	const workspace = setupWorkspace(true);
	const onConnected = vi.fn();
	vi.spyOn(client, 'GET').mockImplementation(async (path) => {
		const response = new Response();
		if (path === '/accounts') return { data: [], response };
		if (path !== '/accounts/providers') throw new Error('Unexpected request');
		return {
			data: [
				{
					platform: 'slack',
					display_name: 'Slack',
					auth_mode: 'bot',
					status: 'available',
					configured: true,
					readiness: { state: 'healthy', connectable: true }
				}
			],
			response
		};
	});
	const post = vi
		.spyOn(client, 'POST')
		.mockRejectedValueOnce(new Error('xoxb-fake'))
		.mockResolvedValueOnce({
			data: { account_ids: ['channel-1'], workspace_id: workspace.id, open_fresh_composer: true },
			response: new Response()
		});
	render(
		AccountManagement,
		{
			workspace,
			links,
			onContinue: vi.fn(),
			onAccountsChanged: vi.fn(),
			onConnected
		},
		{ wrapper: QueryClientProvider, wrapperProps: { client: queryClient } }
	);
	await page.getByTestId('provider-card-slack').click();
	await page.getByLabelText('Channel ID').fill('C0123456789');
	const token = page.getByLabelText('Slack bot token');
	await expect.element(token).toHaveAttribute('type', 'password');
	await token.fill('xoxb-fake');
	const submit = page.getByRole('dialog').getByRole('button', { name: 'Connect', exact: true });
	await submit.click();
	await expect.element(page.getByText(/Check the bot token/)).toBeVisible();
	await expect.element(page.getByText('xoxb-fake')).not.toBeInTheDocument();
	await submit.click();
	expect(post).toHaveBeenLastCalledWith(
		'/accounts/slack/channel',
		expect.objectContaining({
			body: { channel_id: 'C0123456789', bot_token: 'xoxb-fake', workspace_id: workspace.id },
			cache: 'no-store'
		})
	);
	await vi.waitFor(() => expect(onConnected).toHaveBeenCalledWith(['channel-1']));
});
