import { beforeEach, describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import { QueryClient } from '@tanstack/svelte-query';
import AuthorizePage from './oauth-authorize-page.svelte';
import type { SocialAccount, Workspace } from '#lib/api/client.ts';
import '../../layout.css';

function workspace(id: string, name: string): Workspace {
	return {
		id,
		name,
		role: 'admin',
		avatar_url: '',
		can_edit: true,
		can_connect: true,
		can_approve: true,
		color: '',
		created_at: '2026-01-01T00:00:00Z',
		organization_id: '',
		organization_name: '',
		organization_role: 'owner',
		sso_authenticated: true,
		sso_identity_linked: true,
		review_only_access: false,
		sso_required: false
	};
}

const mocks = (() => {
	type PageValue = { url: URL };
	type Subscriber<T> = (value: T) => void;

	const pageValue = $state<PageValue>({
		url: new URL(
			'http://localhost/oauth/authorize?response_type=code&redirect_uri=https%3A%2F%2Fclient.example%2Fcallback&code_challenge=challenge&code_challenge_method=S256'
		)
	});
	const authValue = {
		user: { id: 'user-1' },
		isLoading: false,
		isAuthenticated: true
	};
	const authStore = {
		subscribe(run: Subscriber<typeof authValue>) {
			run(authValue);
			return () => undefined;
		}
	};

	return {
		goto: vi.fn(),
		// Opening an editor's link for real leaves the browser deaf to later clicks.
		leave: vi.fn(),
		get: vi.fn(),
		post: vi.fn(),
		pageValue,
		authStore,
		workspace: {
			currentWorkspace: workspace('workspace-1', 'Workspace One'),
			workspaces: [
				workspace('workspace-1', 'Workspace One'),
				workspace('workspace-2', 'Workspace Two'),
				workspace('workspace-empty', 'Empty Workspace')
			]
		}
	};
})();

function renderAuthorizePage() {
	return render(AuthorizePage, {
		dependencies: {
			page: mocks.pageValue,
			auth: mocks.authStore,
			workspace: mocks.workspace,
			get: mocks.get,
			post: mocks.post,
			cache: new QueryClient({ defaultOptions: { queries: { retry: false } } }),
			navigate: mocks.goto,
			leave: mocks.leave
		}
	});
}

function deferred<T>() {
	let resolve!: (value: T) => void;
	const promise = new Promise<T>((resolvePromise) => {
		resolve = resolvePromise;
	});
	return { promise, resolve };
}

describe('OAuth authorization request validation', () => {
	beforeEach(() => {
		vi.clearAllMocks();
		mocks.pageValue.url = new URL(
			'http://localhost/oauth/authorize?response_type=code&redirect_uri=https%3A%2F%2Fclient.example%2Fcallback&code_challenge=challenge&code_challenge_method=S256'
		);
	});

	it('explains a broken link instead of asking for consent when the request has no client ID', async () => {
		const screen = await renderAuthorizePage();

		await expect
			.element(screen.getByRole('heading', { name: "This link didn't work" }))
			.toBeVisible();
		await expect.element(screen.getByRole('link', { name: 'Go to PostMovo' })).toBeVisible();
		await expect
			.element(screen.getByRole('button', { name: 'Allow access' }))
			.not.toBeInTheDocument();
		expect(mocks.post).not.toHaveBeenCalled();
	});

	it('waits for the name of the app before it asks for a decision', async () => {
		mocks.pageValue.url = new URL(
			'http://localhost/oauth/authorize?response_type=code&client_id=https%3A%2F%2Fchatgpt.com%2Foauth%2Fcodex%2Fclient.json&redirect_uri=http%3A%2F%2F127.0.0.1%3A33421%2Fcallback&scope=mcp%3Afull&code_challenge=challenge&code_challenge_method=S256'
		);
		const answer = deferred<{ data: object; error: undefined; response: Response }>();
		mocks.get.mockReturnValue(answer.promise);

		const screen = await renderAuthorizePage();
		await expect
			.element(
				screen.getByRole('heading', { name: 'An app wants to access your PostMovo account' })
			)
			.toBeVisible();
		await expect
			.element(screen.getByRole('button', { name: 'Allow access' }))
			.not.toBeInTheDocument();

		answer.resolve({
			data: { name: 'Codex', redirect_host: '127.0.0.1', local: true },
			error: undefined,
			response: new Response(null, { status: 200 })
		});
		await expect
			.element(screen.getByRole('heading', { name: 'Codex wants to access your PostMovo account' }))
			.toBeVisible();
		await expect.element(screen.getByRole('button', { name: 'Allow access' })).toBeVisible();
	});

	it.each(['mcp_client_forged.signature', 'op_app_unknown'])(
		'calls the link broken when the server does not know %s',
		async (clientID) => {
			mocks.pageValue.url = new URL(
				`http://localhost/oauth/authorize?response_type=code&client_id=${clientID}&redirect_uri=https%3A%2F%2Fclient.example%2Fcallback&code_challenge=challenge&code_challenge_method=S256`
			);
			mocks.get.mockResolvedValue({
				data: undefined,
				error: { status: 400, detail: 'Invalid OAuth client' },
				response: new Response(null, { status: 400 })
			});

			const screen = await renderAuthorizePage();
			await expect
				.element(screen.getByRole('heading', { name: "This link didn't work" }))
				.toBeVisible();
			expect(mocks.post).not.toHaveBeenCalled();
		}
	);

	it('names the assistant, lists what it can do and can share every workspace', async () => {
		const url = new URL('http://localhost/oauth/authorize');
		url.search = new URLSearchParams({
			response_type: 'code',
			client_id: 'https://claude.ai/oauth/claude-code-client-metadata',
			redirect_uri: 'http://127.0.0.1:54123/callback',
			scope: 'mcp:read',
			code_challenge: '3rgf7n37A6IgrmPpqiynur2As3KRmee9Zl1gtrIEXRg',
			code_challenge_method: 'S256'
		}).toString();
		mocks.pageValue.url = url;
		mocks.get.mockImplementation(async (path) =>
			path === '/mcp/oauth/client'
				? {
						data: { name: 'Claude Code', redirect_host: '127.0.0.1', local: true },
						error: undefined,
						response: new Response(null, { status: 200 })
					}
				: { data: [], error: undefined, response: new Response(null, { status: 200 }) }
		);
		mocks.post.mockResolvedValue({ data: undefined, error: { detail: 'stop redirect' } });

		const screen = await renderAuthorizePage();
		await expect
			.element(
				screen.getByRole('heading', { name: 'Claude Code wants to access your PostMovo account' })
			)
			.toBeVisible();
		await expect
			.element(screen.getByText('See your channels, posts, queue and results'))
			.toBeVisible();
		await expect
			.element(screen.getByText('Schedule, publish and delete posts'))
			.not.toBeInTheDocument();
		await expect.element(screen.getByText('Change anything in PostMovo')).toBeVisible();
		await expect.element(screen.getByText(/go back to Claude Code on this computer/)).toBeVisible();

		await screen.getByRole('combobox', { name: 'Workspace' }).click();
		await page.getByRole('option', { name: 'All my workspaces' }).click();
		await screen.getByRole('button', { name: 'Allow access' }).click();
		expect(mocks.post).toHaveBeenCalledTimes(1);
		const [path, { body }] = mocks.post.mock.calls[0];
		expect(path).toBe('/mcp/oauth/authorize');
		expect(body).toMatchObject({ scope: 'mcp:read' });
		expect(body).not.toHaveProperty('workspace_id');
	});

	it('reviews Grok metadata clients as MCP when they request the advertised REST scopes too', async () => {
		const url = new URL('http://localhost/oauth/authorize');
		url.search = new URLSearchParams({
			response_type: 'code',
			client_id: 'https://grok.com/oauth/mcp-client.json',
			redirect_uri: 'https://grok.com/connectors-oauth-exchange-code/',
			scope:
				'mcp:read mcp:full accounts:read drafts:write events:subscribe media:read media:write publications:cancel publications:publish publications:read publications:schedule workspace:read',
			code_challenge: '3rgf7n37A6IgrmPpqiynur2As3KRmee9Zl1gtrIEXRg',
			code_challenge_method: 'S256',
			resource: 'http://localhost/mcp'
		}).toString();
		mocks.pageValue.url = url;
		mocks.get.mockImplementation(async (path) =>
			path === '/external-applications/oauth/request'
				? {
						data: undefined,
						error: { detail: 'invalid external application client' },
						response: new Response(null, { status: 400 })
					}
				: { data: [], error: undefined, response: new Response(null, { status: 200 }) }
		);
		mocks.post.mockResolvedValue({ data: undefined, error: { detail: 'stop redirect' } });

		const screen = await renderAuthorizePage();
		await expect
			.element(
				screen.getByRole('heading', { name: 'grok.com wants to access your PostMovo account' })
			)
			.toBeVisible();
		await expect
			.element(screen.getByText('accounts:read', { exact: true }))
			.not.toBeInTheDocument();
		await screen.getByRole('button', { name: 'Allow access' }).click();
		expect(mocks.post).toHaveBeenCalledWith('/mcp/oauth/authorize', {
			body: expect.objectContaining({
				client_id: 'https://grok.com/oauth/mcp-client.json',
				redirect_uri: 'https://grok.com/connectors-oauth-exchange-code/',
				scope: 'mcp:read mcp:full',
				workspace_id: 'workspace-1'
			})
		});
	});

	it('leads back to an editor that registered itself and opens through its own link', async () => {
		const url = new URL('http://localhost/oauth/authorize');
		url.search = new URLSearchParams({
			response_type: 'code',
			client_id: 'mcp_client_eyJuYW1lIjoiQ3Vyc29yIn0.signature',
			redirect_uri: 'cursor://anysphere.cursor-mcp/oauth/callback',
			scope: 'openid email profile',
			code_challenge: '3rgf7n37A6IgrmPpqiynur2As3KRmee9Zl1gtrIEXRg',
			code_challenge_method: 'S256'
		}).toString();
		mocks.pageValue.url = url;
		mocks.get.mockResolvedValue({
			data: { name: 'Cursor', redirect_host: 'anysphere.cursor-mcp', local: true },
			error: undefined,
			response: new Response(null, { status: 200 })
		});
		const back = 'cursor://anysphere.cursor-mcp/oauth/callback?code=one-use';
		mocks.post.mockResolvedValue({ data: { redirect_url: back }, error: undefined });

		const screen = await renderAuthorizePage();
		await expect.element(screen.getByText(/go back to Cursor on this computer/)).toBeVisible();
		await screen.getByRole('button', { name: 'Allow access' }).click();
		expect(mocks.post).toHaveBeenCalledWith('/mcp/oauth/authorize', {
			body: expect.objectContaining({ scope: 'mcp:full', workspace_id: 'workspace-1' })
		});
		await expect.element(screen.getByRole('heading', { name: 'Back to Cursor' })).toBeVisible();
		await expect
			.element(screen.getByRole('link', { name: 'Open Cursor' }))
			.toHaveAttribute('href', back);
		expect(mocks.leave).toHaveBeenCalledWith(back);
	});

	it('authorizes every eligible current workspace when selected', async () => {
		mocks.pageValue.url = new URL(
			'http://localhost/oauth/authorize?response_type=code&client_id=op_app_1&redirect_uri=https%3A%2F%2Fclient.example%2Fcallback&scope=workspace%3Aread+accounts%3Aread&code_challenge=challenge&code_challenge_method=S256'
		);
		mocks.get.mockImplementation(async (path, options) => {
			if (path === '/external-applications/oauth/request') {
				return { data: { application: { name: 'Workflow app' } }, error: undefined };
			}
			const workspaceID = options?.params?.query?.workspace_id;
			if (workspaceID === 'workspace-empty') return { data: [], error: undefined };
			const account: Pick<SocialAccount, 'id' | 'account_username' | 'platform' | 'is_active'> &
				Partial<Pick<SocialAccount, 'account_avatar_url'>> = {
				id: `account-${workspaceID}`,
				account_username: `account-${workspaceID}`,
				platform: 'x',
				is_active: true
			};
			// Only the first workspace carries a photo; its consent row must render it.
			if (workspaceID === 'workspace-1') {
				account.account_avatar_url = 'https://example.com/photo.png';
			}
			return {
				data: [account],
				error: undefined
			};
		});
		mocks.post.mockResolvedValue({ data: undefined, error: { detail: 'stop redirect' } });

		const screen = await renderAuthorizePage();
		await expect.element(screen.getByText('Workflow app', { exact: true })).toBeVisible();
		await screen.getByText('Select all eligible workspaces').click();
		await expect.element(screen.getByText('account-workspace-2')).toBeVisible();
		// The consent row shows the caller-supplied photo; the grant payload below stays identical.
		const photoRow = screen
			.getByText('@account-workspace-1', { exact: true })
			.element()
			.closest('label');
		if (!photoRow) throw new Error('Consent account row is unavailable');
		expect(photoRow.querySelector('img[src="https://example.com/photo.png"]')).not.toBeNull();
		await expect.element(screen.getByText('Empty Workspace')).toBeVisible();
		await screen.getByRole('button', { name: 'Authorize' }).click();

		expect(mocks.post).toHaveBeenCalledWith('/external-applications/oauth/authorize', {
			body: expect.objectContaining({
				workspace_grants: [
					expect.objectContaining({
						workspace_id: 'workspace-1',
						account_ids: ['account-workspace-1']
					}),
					expect.objectContaining({
						workspace_id: 'workspace-2',
						account_ids: ['account-workspace-2']
					}),
					expect.objectContaining({
						workspace_id: 'workspace-empty',
						account_ids: []
					})
				]
			})
		});
	});

	it('blocks approval until every selected workspace account list is loaded', async () => {
		mocks.pageValue.url = new URL(
			'http://localhost/oauth/authorize?response_type=code&client_id=op_app_1&redirect_uri=https%3A%2F%2Fclient.example%2Fcallback&scope=workspace%3Aread+accounts%3Aread&code_challenge=challenge&code_challenge_method=S256'
		);
		let resolveAccounts: ((value: { data: never[]; error: undefined }) => void) | undefined;
		mocks.get.mockImplementation(async (path) => {
			if (path === '/external-applications/oauth/request') {
				return { data: { application: { name: 'Workflow app' } }, error: undefined };
			}
			return new Promise((resolve) => {
				resolveAccounts = resolve;
			});
		});

		const screen = await renderAuthorizePage();
		await expect.element(screen.getByText('Workflow app', { exact: true })).toBeVisible();
		await expect.element(screen.getByRole('button', { name: 'Authorize' })).toBeDisabled();
		expect(mocks.post).not.toHaveBeenCalled();

		resolveAccounts?.({ data: [], error: undefined });
		await expect.element(screen.getByRole('button', { name: 'Authorize' })).toBeEnabled();
	});

	it('does not submit a second authorization while the first request is pending', async () => {
		mocks.pageValue.url = new URL(
			'http://localhost/oauth/authorize?response_type=code&client_id=executor.sh&redirect_uri=https%3A%2F%2Fexecutor.sh%2Fcallback&scope=mcp%3Afull&code_challenge=challenge&code_challenge_method=S256'
		);
		mocks.get.mockResolvedValue({
			data: { name: 'Executor', redirect_host: 'executor.sh', local: false },
			error: undefined,
			response: new Response(null, { status: 200 })
		});
		const post = deferred<{ data: undefined; error: { detail: string }; response: Response }>();
		mocks.post.mockReturnValue(post.promise);

		const screen = await renderAuthorizePage();
		const authorize = screen.getByRole('button', { name: /Allow access|Authorizing/ });
		await authorize.click();
		await expect.element(authorize).toBeDisabled();

		authorize.element().dispatchEvent(new MouseEvent('click', { bubbles: true }));
		expect(mocks.post).toHaveBeenCalledTimes(1);

		post.resolve({
			data: undefined,
			error: { detail: 'pq: connection refused' },
			response: new Response(null, { status: 500 })
		});
		await expect
			.element(screen.getByText(/Could not finish authorizing this application/))
			.toBeVisible();
		await expect.element(screen.getByText(/connection refused/)).not.toBeInTheDocument();
	});
});
