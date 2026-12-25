import { afterEach, expect, it, vi } from 'vitest';
import { page } from 'vitest/browser';
import { client } from '#lib/api/client.ts';
import { accepted, clearPage, renderPage } from '../kit/page.test-support.ts';
import ApiKeysPage from './api-keys-page.svelte';
import '../../../routes/layout.css';

const key = (id: string, name: string, more = {}) => ({
	id,
	name,
	token_prefix: `op_${id}`,
	scope: 'api:write',
	status: 'active',
	created_at: '2026-12-01T00:00:00Z',
	...more
});
const answers = {
	'/api-tokens': [
		key('script', 'Launch script'),
		key('report', 'Weekly report', { scope: 'api:read' }),
		key('claude', 'Claude', { scope: 'mcp:full' })
	],
	'/api-usage': { api_keys: 5, app_clients: 5, metered: false },
	'/app-clients': { clients: [], scopes: ['posts:read'] }
};
const row = (name: string) => page.getByRole('row', { name: new RegExp(name) });

afterEach(clearPage);

it('revokes the key it asked about, and leaves connected assistants out', async () => {
	const remove = vi.spyOn(client, 'DELETE').mockResolvedValue(accepted());
	renderPage(ApiKeysPage, answers);
	await expect.element(row('Launch script')).toBeVisible();
	await expect.element(row('Claude')).not.toBeInTheDocument();
	await row('Weekly report').getByRole('button', { name: 'More actions' }).click();
	await page.getByRole('menuitem', { name: 'Revoke' }).click();
	await expect.element(page.getByText('Revoke “Weekly report”?')).toBeVisible();
	expect(remove).not.toHaveBeenCalled();
	await page.getByRole('alertdialog').getByRole('button', { name: 'Revoke' }).click();
	await expect.poll(() => remove.mock.calls.length).toBe(1);
	expect(remove).toHaveBeenCalledWith('/api-tokens/{id}', { params: { path: { id: 'report' } } });
});

it('shows a new key once and makes it for this workspace', async () => {
	const create = vi
		.spyOn(client, 'POST')
		.mockResolvedValue(accepted({ ...key('new', 'Build server'), token: 'op_secret' }));
	renderPage(ApiKeysPage, answers);
	await page.getByRole('button', { name: 'Create key' }).click();
	const drawer = page.getByRole('dialog');
	await drawer.getByRole('textbox', { name: /Key name/ }).fill('Build server');
	await drawer.getByRole('radio', { name: /Read only/ }).click();
	await drawer.getByRole('button', { name: 'Create key' }).click();
	await expect.element(drawer.getByText('op_secret')).toBeVisible();
	expect(create).toHaveBeenCalledWith('/api-tokens', {
		body: expect.objectContaining({
			name: 'Build server',
			scope: 'api:read',
			workspace_id: 'workspace-1'
		})
	});
});
