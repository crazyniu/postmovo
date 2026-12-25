import { afterEach, beforeEach, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import { client } from '#lib/api/client.ts';
import { registerQueryAuthorizationBoundary } from '#lib/query/authorization-boundary.ts';
import { accepted, clearPage, inApp, serve } from '../kit/page.test-support.ts';
import ConnectLinksDrawer from './connect-links-drawer.svelte';
import ConnectPage from './connect-page.svelte';
import { createConnectLink } from './links.ts';
import '../../../routes/layout.css';

// oxlint-disable-next-line anti-slop/no-module-mocking
vi.mock('$app/state', () => ({
	page: { url: new URL('https://app.example/connect/one'), params: { token: 'one' }, shallow: null }
}));

const link = (id: string, fields: Record<string, string | string[]>) => ({
	id,
	workspace_id: 'workspace-1',
	return_url: '',
	platforms: ['youtube'],
	account_ids: [],
	status: 'open',
	created_at: '2026-12-25T00:00:00Z',
	expires_at: '2027-01-01T00:00:00Z',
	...fields
});

beforeEach(async () => {
	await page.viewport(1200, 900);
	serve({
		'/connect-links': {
			platforms: ['youtube', 'slack'],
			items: [
				link('open', { url: 'https://app.example/connect/one' }),
				link('used', { status: 'connected', platform: 'slack', platforms: ['youtube', 'slack'] }),
				link('late', { status: 'expired', platforms: ['youtube', 'slack'] })
			]
		}
	});
});
afterEach(() => {
	registerQueryAuthorizationBoundary(undefined);
	vi.unstubAllGlobals();
	clearPage();
});

it('makes a link for one network and copies it, and copies or revokes only one that works', async () => {
	const copied = vi.spyOn(navigator.clipboard, 'writeText').mockResolvedValue();
	const create = vi
		.spyOn(client, 'POST')
		.mockResolvedValue(accepted({ url: 'https://app.example/connect/new' }));
	const revoke = vi.spyOn(client, 'DELETE').mockResolvedValue(accepted());
	await render(ConnectLinksDrawer, { open: true, workspaceId: 'workspace-1' }, inApp);
	const rows = page.getByTestId('connect-link');
	await expect.element(rows.nth(1)).toHaveTextContent('Connected');
	await expect.element(rows.nth(2)).toHaveTextContent('Any network');
	await expect.element(rows.nth(2)).toHaveTextContent('Expired');

	await page.getByRole('combobox', { name: 'Platform' }).click();
	await page.getByRole('option', { name: 'Slack' }).click();
	await page.getByRole('button', { name: 'Create link' }).click();
	await expect.poll(() => copied.mock.calls).toEqual([['https://app.example/connect/new']]);
	expect(create).toHaveBeenCalledExactlyOnceWith('/connect-links', {
		body: { workspace_id: 'workspace-1', platforms: ['slack'], expires_in_days: 7 }
	});

	const copy = page.getByRole('button', { name: 'Copy link' });
	expect(copy.elements()).toHaveLength(1);
	await copy.click();
	await expect.poll(() => copied.mock.calls.at(-1)).toEqual(['https://app.example/connect/one']);

	const more = page.getByRole('button', { name: 'More actions' });
	expect(more.elements()).toHaveLength(1);
	await more.click();
	await page.getByRole('menuitem', { name: 'Revoke' }).click();
	expect(revoke).not.toHaveBeenCalled();
	await page.getByRole('alertdialog').getByRole('button', { name: 'Revoke' }).click();
	await expect.poll(() => revoke.mock.calls).toHaveLength(1);
	expect(revoke).toHaveBeenCalledWith('/connect-links/{id}', {
		params: { path: { id: 'open' }, query: { workspace_id: 'workspace-1' } }
	});
});

it('keeps a link that arrives late from the person who signed in meanwhile', async () => {
	let person = 'mia';
	registerQueryAuthorizationBoundary({
		captureIdentity: () => ({ userID: person, epoch: 1 }),
		isIdentityCurrent: (identity) => identity?.userID === person,
		settleUnauthorized: () => {}
	});
	const copied = vi.spyOn(navigator.clipboard, 'writeText').mockResolvedValue();
	vi.spyOn(client, 'POST').mockImplementation(async () => {
		person = 'noah';
		return accepted({ url: 'https://app.example/connect/new' });
	});
	expect(await createConnectLink('workspace-1', [])).toBe(false);
	expect(copied).not.toHaveBeenCalled();
});

it('shows that a link ended while its pages were chosen', async () => {
	const choosing = {
		workspace_name: 'Little Joy',
		status: 'selecting',
		platforms: ['facebook'],
		platform: 'facebook',
		options: [{ id: 'page-1', display_name: 'North Coffee' }],
		return_url: '',
		return_host: '',
		expires_at: '2027-01-01T00:00:00Z'
	};
	let status = 'selecting';
	vi.stubGlobal('fetch', async (_url: string, init?: RequestInit) => {
		if (init?.method !== 'POST') return Response.json({ ...choosing, status });
		status = 'expired';
		return Response.json({}, { status: 409 });
	});
	await render(ConnectPage);
	await page.getByRole('checkbox').first().click();
	await page.getByRole('button', { name: 'Connect' }).click();
	await expect.element(page.getByText('Ask Little Joy for a new one.')).toBeVisible();
});

it('ends on its own page when the link came from no site', async () => {
	const answer = {
		workspace_name: 'Little Joy',
		status: 'connected',
		platforms: [],
		accounts: [{ id: 'a', platform: 'youtube', username: 'Joy TV' }],
		return_url: '',
		return_host: '',
		expires_at: '2027-01-01T00:00:00Z'
	};
	vi.stubGlobal('fetch', async () => Response.json(answer));
	const connected = await render(ConnectPage);
	await expect.element(page.getByText('You can close this page.')).toBeVisible();
	expect(page.getByRole('button', { name: 'Return now' }).elements()).toHaveLength(0);
	await connected.unmount();

	vi.stubGlobal('fetch', async () => Response.json({ ...answer, status: 'expired' }));
	await render(ConnectPage);
	await expect.element(page.getByText('Ask Little Joy for a new one.')).toBeVisible();
	expect(page.getByRole('button').elements()).toHaveLength(0);
});
