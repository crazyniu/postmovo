import { beforeEach, describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { client } from '#lib/api/client.ts';
import CallbackPage from './accounts-callback-page.svelte';

const mocks = {
	goto: vi.fn(),
	get: vi.fn(),
	post: vi.fn()
};
vi.spyOn(client, 'GET').mockImplementation(mocks.get);
vi.spyOn(client, 'POST').mockImplementation(mocks.post);

const pendingSelection = {
	id: 'conn_123',
	platform: 'facebook',
	workspace_id: 'workspace_123',
	expires_at: '2026-07-13T18:00:00Z',
	options: [
		{
			id: 'page_1',
			display_name: 'PostMovo Page',
			username: 'openpost',
			kind: 'page',
			description: '2400 subscribers',
			avatar_url: 'https://example.com/avatar.jpg',
			extra: { page_id: 'page_1' }
		},
		{
			id: 'account_2',
			display_name: 'Personal Profile',
			username: 'person'
		}
	]
};

function setCallbackUrl(query: string) {
	History.prototype.pushState.call(window.history, {}, '', `/accounts/callback?${query}`);
}

function renderCallbackPage() {
	return render(CallbackPage, { navigate: mocks.goto });
}

function deferred<T>() {
	let resolve!: (value: T) => void;
	const promise = new Promise<T>((resolvePromise) => {
		resolve = resolvePromise;
	});
	return { promise, resolve };
}

describe('account OAuth callback selection flow', () => {
	beforeEach(() => {
		vi.clearAllMocks();
		mocks.get.mockResolvedValue({ data: pendingSelection, error: null });
		mocks.post.mockResolvedValue({
			data: {
				id: 'saved_account',
				workspace_id: 'workspace_123',
				account_ids: ['saved_account'],
				open_fresh_composer: true
			},
			error: null
		});
	});

	it('posts the chosen selection and only then transitions to success', async () => {
		const post = deferred<{
			data: {
				id: string;
				workspace_id: string;
				account_ids: string[];
				open_fresh_composer: boolean;
			};
			error: null;
		}>();
		mocks.post.mockReturnValue(post.promise);
		setCallbackUrl('status=selection_required&platform=facebook&connection_id=conn_123');

		const screen = await renderCallbackPage();

		await expect
			.element(
				screen.getByRole('heading', {
					level: 1,
					name: 'Choose Facebook account'
				})
			)
			.toBeVisible();
		await expect.element(screen.getByText('PostMovo Page')).toBeVisible();
		expect(screen.container.textContent).toMatch(/Facebook\s*·\s*openpost/);
		await expect.element(screen.getByText('2400 subscribers')).toBeVisible();
		// What the network calls things is for the server, not for the person choosing.
		expect(screen.container.textContent).not.toMatch(/page_1|page id/);
		expect(screen.container.textContent).not.toContain('Account connected');
		expect(mocks.goto).not.toHaveBeenCalled();
		expect(mocks.get).toHaveBeenCalledWith('/accounts/selections/{connection_id}', {
			params: { path: { connection_id: 'conn_123' } }
		});
		await screen.getByRole('radio', { name: /PostMovo Page/ }).click();
		await screen.getByRole('button', { name: 'Connect selected account' }).click();

		expect(mocks.post).toHaveBeenCalledWith('/accounts/selections/{connection_id}/complete', {
			params: { path: { connection_id: 'conn_123' } },
			body: { selection_id: 'page_1' }
		});
		expect(screen.container.textContent).not.toContain('Account connected');
		expect(screen.container.textContent).not.toContain('Redirecting you back to Settings');

		post.resolve({
			data: {
				id: 'saved_account',
				workspace_id: 'workspace_123',
				account_ids: ['saved_account'],
				open_fresh_composer: true
			},
			error: null
		});
		await vi.waitFor(() =>
			expect(mocks.goto).toHaveBeenCalledWith(
				'/home?workspace_id=workspace_123&new_channels=saved_account'
			)
		);
		expect(screen.container.textContent).not.toContain('Account connected');
		expect(screen.container.textContent).not.toContain('Create first post');
	});

	it('returns later channels and re-authorization to the channel list', async () => {
		mocks.post.mockResolvedValue({
			data: {
				id: 'saved_account',
				workspace_id: 'workspace_123',
				account_ids: ['saved_account'],
				open_fresh_composer: false
			},
			error: null
		});
		setCallbackUrl('status=selection_required&platform=facebook&connection_id=conn_123');

		const screen = await renderCallbackPage();
		await screen.getByRole('radio', { name: /PostMovo Page/ }).click();
		await screen.getByRole('button', { name: 'Connect selected account' }).click();

		await vi.waitFor(() =>
			expect(mocks.goto).toHaveBeenCalledWith(
				'/settings?tab=channels&workspace_id=workspace_123&new_channels=saved_account'
			)
		);
		expect(screen.container.textContent).not.toContain('Account connected');
	});

	it('finds and connects several Slack channels at once', async () => {
		mocks.get.mockResolvedValue({
			data: {
				...pendingSelection,
				platform: 'slack',
				options: Array.from({ length: 12 }, (_, index) => ({
					id: `C${index}`,
					display_name: index === 11 ? '#launches' : `#team-${index}`,
					username: 'Orchard'
				}))
			},
			error: null
		});
		setCallbackUrl('status=selection_required&platform=slack&connection_id=conn_123');

		const screen = await renderCallbackPage();
		await screen.getByRole('checkbox').nth(3).click();
		await screen.getByRole('searchbox', { name: 'Search channels' }).fill('LAUNCH');
		await expect.element(screen.getByText('#team-3')).not.toBeInTheDocument();
		await screen.getByRole('checkbox').click();
		await screen.getByRole('button', { name: /Connect/ }).click();

		expect(mocks.post).toHaveBeenCalledWith('/accounts/selections/{connection_id}/complete', {
			params: { path: { connection_id: 'conn_123' } },
			body: { selection_ids: ['C3', 'C11'] }
		});
	});

	it('returns rejected account-selection completion to scoped account management', async () => {
		mocks.post.mockRejectedValueOnce(new Error('Connection interrupted.'));
		setCallbackUrl('status=selection_required&platform=instagram&connection_id=conn_123');

		const screen = await renderCallbackPage();

		await screen.getByRole('radio', { name: /PostMovo Page/ }).click();
		await screen.getByRole('button', { name: 'Connect selected account' }).click();

		await vi.waitFor(() =>
			expect(mocks.goto).toHaveBeenCalledWith(
				'/settings?tab=channels&oauth_status=failed&workspace_id=workspace_123'
			)
		);
	});
});
