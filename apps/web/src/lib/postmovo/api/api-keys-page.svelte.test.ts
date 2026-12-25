import { afterEach, expect, it, vi } from 'vitest';
import { page, userEvent } from 'vitest/browser';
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

it('offers to end the old key once its copy is made', async () => {
	vi.spyOn(client, 'POST').mockResolvedValue(accepted({ item: key('new', 'x'), token: 'op_new' }));
	const remove = vi.spyOn(client, 'DELETE').mockResolvedValue(accepted());
	renderPage(ApiKeysPage, answers);
	await row('Launch script').getByRole('button', { name: 'Launch script' }).click();
	const details = page.getByTestId('api-key-details');
	await expect.element(details.getByText('op_script…')).toBeVisible();
	await details.getByRole('button', { name: 'Duplicate' }).click();
	const drawer = page.getByTestId('api-key-drawer');
	await drawer.getByRole('button', { name: 'Create key' }).click();
	await drawer.getByRole('button', { name: 'Revoke old key' }).click();
	await page.getByRole('alertdialog').getByRole('button', { name: 'Revoke' }).click();
	await expect.poll(() => remove.mock.calls.length).toBe(1);
	expect(remove).toHaveBeenCalledWith('/api-tokens/{id}', { params: { path: { id: 'script' } } });
});

it('lets an admin end a member’s key for this workspace, not one for all of theirs', async () => {
	const theirs = { user_id: 'ben', owner_name: 'Ben Ode', owner_email: 'ben@example.com' };
	const remove = vi.spyOn(client, 'DELETE').mockResolvedValue(accepted());
	renderPage(ApiKeysPage, {
		...answers,
		'/workspaces/{id}/api-keys': [
			key('here', 'Reports', { ...theirs, workspace_id: 'workspace-1' }),
			key('everywhere', 'Laptop', theirs)
		]
	});
	await page.getByTestId('api-keys-whose').click();
	await page.getByText('Team’s keys').click();
	await row('Laptop').getByRole('button', { name: 'Laptop' }).click();
	const details = page.getByTestId('api-key-details');
	await expect.element(details.getByRole('button', { name: 'Revoke' })).toBeDisabled();
	await expect.element(details.getByText(/only they can revoke it/)).toBeVisible();
	await userEvent.keyboard('{Escape}');
	await row('Reports').getByRole('button', { name: 'More actions' }).click();
	await page.getByRole('menuitem', { name: 'Revoke' }).click();
	await page.getByRole('alertdialog').getByRole('button', { name: 'Revoke' }).click();
	await expect.poll(() => remove.mock.calls.length).toBe(1);
	expect(remove).toHaveBeenCalledWith('/workspaces/{id}/api-keys/{key_id}', {
		params: { path: { id: 'workspace-1', key_id: 'here' } }
	});
});
