import { afterEach, expect, it, vi } from 'vitest';
import { page } from 'vitest/browser';
import { client } from '#lib/api/client.ts';
import { accepted, clearPage, renderPage } from '../kit/page.test-support.ts';
import WebhooksPage from './webhooks-page.svelte';
import '../../../routes/layout.css';

const events = ['post.published', 'post.failed', 'comment.received'];
const webhook = (id: string, more = {}) => ({
	id,
	workspace_id: 'workspace-1',
	url: `https://${id}.example.com/hook`,
	enabled: true,
	failing: false,
	consecutive_failures: 0,
	events,
	created_at: '2026-12-01T00:00:00Z',
	...more
});

afterEach(clearPage);

it('deletes the endpoint it asked about', async () => {
	const remove = vi.spyOn(client, 'DELETE').mockResolvedValue(accepted());
	renderPage(WebhooksPage, { '/webhooks': { webhooks: [webhook('one'), webhook('two')], events } });
	await page
		.getByRole('row', { name: /two\.example\.com/ })
		.getByRole('button', { name: 'More actions' })
		.click();
	await page.getByRole('menuitem', { name: 'Delete' }).click();
	await expect.element(page.getByText(/https:\/\/two\.example\.com\/hook stops/)).toBeVisible();
	await page.getByRole('alertdialog').getByRole('button', { name: 'Delete' }).click();
	await expect.poll(() => remove.mock.calls.length).toBe(1);
	expect(remove.mock.calls[0]?.[0]).toBe('/webhooks/{id}');
	expect(remove.mock.calls[0]?.[1]).toMatchObject({ params: { path: { id: 'two' } } });
});

it('keeps the signing secret on screen until the drawer is closed', async () => {
	const create = vi
		.spyOn(client, 'POST')
		.mockResolvedValue(accepted({ webhook: webhook('new'), secret: 'whsec_once' }));
	renderPage(WebhooksPage, { '/webhooks': { webhooks: [], events } });
	await page.getByTestId('webhooks-add').click();
	const drawer = page.getByRole('dialog');
	await drawer.getByRole('textbox', { name: 'Endpoint URL' }).fill('https://new.example.com/hook');
	await drawer.getByRole('button', { name: 'Clear' }).click();
	await drawer.getByRole('checkbox', { name: /post\.failed/ }).click();
	await drawer.getByRole('button', { name: 'Add endpoint' }).click();
	await expect.element(drawer.getByText('whsec_once')).toBeVisible();
	expect(create).toHaveBeenCalledWith('/webhooks', {
		body: {
			workspace_id: 'workspace-1',
			url: 'https://new.example.com/hook',
			events: ['post.failed']
		}
	});
});
