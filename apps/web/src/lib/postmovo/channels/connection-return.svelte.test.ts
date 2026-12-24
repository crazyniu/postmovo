import { afterEach, expect, it, vi } from 'vitest';
import { page } from 'vitest/browser';
import { cleanup, render } from 'vitest-browser-svelte';
import { client, type Workspace } from '#lib/api/client.ts';
import { queryClient } from '#lib/query/client.ts';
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
	queryClient.clear();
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

function renderZernioReturn(query: string) {
	const workspace = setupWorkspace();
	workspaceCtx.currentWorkspace = workspace;
	route.url = new URL(`https://app.example/settings?tab=channels&${query}`);
	const post = vi.spyOn(client, 'POST').mockRejectedValue(new Error('Unexpected request'));
	return { post, workspace, renderPage: () => render(ConnectionReturn) };
}

it('clears provider data before completing and names a first channel only by server IDs', async () => {
	const { post, workspace, renderPage } = renderZernioReturn(
		'zernio_state=opaque&connected=true&connectionId=remote&account_id=fake&account_ids=fake&workspace_id=other&username=private#profile'
	);
	const accountURLs: string[] = [];
	post.mockImplementation(async () => {
		accountURLs.push((route.shallow?.url ?? route.url).href);
		return {
			data: { workspace_id: workspace.id, account_ids: ['saved'], open_fresh_composer: true },
			response: new Response()
		};
	});
	renderPage();
	await expect.poll(() => navigate.mock.calls.length).toBe(2);
	expect(accountURLs).toEqual(['https://app.example/settings?tab=channels']);
	expect(navigate).toHaveBeenNthCalledWith(1, '/settings?tab=channels', {
		shallow: true,
		replace: true
	});
	expect(post).toHaveBeenCalledWith(
		'/accounts/zernio/complete',
		expect.objectContaining({ body: { state: 'opaque' } })
	);
	expect(route.url.pathname).toBe('/home');
	expect(route.url.searchParams.get('workspace_id')).toBe(workspace.id);
	expect(route.url.searchParams.get('new_channels')).toBe('saved');
});

it.each([
	['zernio_state=opaque&error=access_denied&error_description=private', /Connection cancelled/],
	['connected=true&connectionId=private&account_id=fake', /Couldn’t connect through Zernio/],
	['zernio_state=&connected=true&connectionId=private', /Couldn’t connect through Zernio/],
	['zernio_state=opaque&zernio_state=private', /Couldn’t connect through Zernio/]
] as const)(
	'discards failed and ambiguous callbacks without posting %s',
	async (query, message) => {
		const { post, renderPage } = renderZernioReturn(query);
		renderPage();
		await expect.element(page.getByText(message)).toBeVisible();
		expect(document.body.textContent).not.toContain('private');
		expect((route.shallow?.url ?? route.url).href).toBe(
			'https://app.example/settings?tab=channels'
		);
		expect(post).not.toHaveBeenCalled();
	}
);

it('retries a pending connection and ignores the callback’s request for a new composer', async () => {
	const { post, workspace, renderPage } = renderZernioReturn(
		'zernio_state=opaque&open_fresh_composer=true'
	);
	post
		.mockResolvedValueOnce({
			error: { code: 'zernio_pending' },
			response: new Response(null, { status: 409 })
		})
		.mockResolvedValueOnce({
			data: { workspace_id: workspace.id, account_ids: ['saved'], open_fresh_composer: false },
			response: new Response()
		});
	renderPage();
	await expect.element(page.getByText('Account connected through Zernio.')).toBeVisible();
	expect(post).toHaveBeenCalledTimes(2);
	expect((route.shallow?.url ?? route.url).href).toBe('https://app.example/settings?tab=channels');
});

it('rechecks the original pending connection without opening another login', async () => {
	const { post, workspace, renderPage } = renderZernioReturn('zernio_state=opaque');
	post.mockResolvedValue({
		error: { code: 'zernio_pending' },
		response: new Response(null, { status: 409 })
	});
	renderPage();
	const retry = page.getByRole('button', { name: 'Try again' });
	await expect.element(retry, { timeout: 4500 }).toBeVisible();
	post.mockResolvedValueOnce({
		data: { workspace_id: workspace.id, account_ids: ['saved'] },
		response: new Response()
	});
	await retry.click();
	await expect.element(page.getByText('Account connected through Zernio.')).toBeVisible();
	expect(post).toHaveBeenCalledTimes(4);
	expect(post).toHaveBeenLastCalledWith(
		'/accounts/zernio/complete',
		expect.objectContaining({ body: { state: 'opaque' } })
	);
}, 8000);

it('discards the callback when the signed-in session expires during URL cleanup', async () => {
	const { post, renderPage } = renderZernioReturn('zernio_state=opaque');
	navigate.mockImplementationOnce(async (href) => {
		auth.expireSession();
		route.url = new URL(href, route.url);
	});
	try {
		await renderPage();
		expect((route.shallow?.url ?? route.url).href).toBe(
			'https://app.example/settings?tab=channels'
		);
		expect(post).not.toHaveBeenCalled();
	} finally {
		auth.setUser(null);
	}
});

it('does not retry a rejected connection or display provider details', async () => {
	const { post, renderPage } = renderZernioReturn('zernio_state=opaque&connected=true');
	post.mockResolvedValueOnce({
		error: { code: 'conflict', detail: 'private' },
		response: new Response(null, { status: 409 })
	});
	renderPage();
	await expect.element(page.getByText(/Couldn’t connect through Zernio/)).toBeVisible();
	expect(post).toHaveBeenCalledTimes(1);
	expect(document.body.textContent).not.toContain('private');
});
