import { afterEach, expect, it, vi } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import { Toaster } from '@openpost/ui/components/sonner';
import { client } from '#lib/api/client.ts';
import WebhooksRoute from '../../../routes/webhooks/+page.svelte';
import { accepted, clearPage, renderPage, serve } from '../kit/page.test-support.ts';
import WebhooksPage from './webhooks-page.svelte';
import '../../../routes/layout.css';

const events = ['post.published', 'post.failed', 'comment.received'];
const webhook = (id: string, more = {}) => ({
	id,
	workspace_id: 'workspace-1',
	name: '',
	header_names: [],
	url: `https://${id}.example.com/hook`,
	enabled: true,
	failing: false,
	consecutive_failures: 0,
	events,
	created_at: '2026-12-01T00:00:00Z',
	delivered_7d: 0,
	failed_7d: 0,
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
		.mockResolvedValue(accepted({ ...webhook('new'), secret: 'whsec_once' }));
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
			name: '',
			url: 'https://new.example.com/hook',
			events: ['post.failed'],
			headers: []
		}
	});
});

it('shows a new secret only in the window that asked for it', async () => {
	let answer: (made: ReturnType<typeof accepted>) => void = () => {};
	vi.spyOn(client, 'POST').mockReturnValue(new Promise((resolve) => (answer = resolve)));
	const empty = { '/webhooks': { webhooks: [], events } };
	renderPage(WebhooksRoute, empty);
	await page.getByTestId('webhooks-add').click();
	const drawer = page.getByRole('dialog');
	await drawer.getByRole('textbox', { name: 'Endpoint URL' }).fill('https://new.example.com/hook');
	await drawer.getByRole('button', { name: 'Add endpoint' }).click();
	await expect.element(drawer.getByRole('button', { name: 'Cancel' })).toBeDisabled();
	await drawer.getByRole('button', { name: 'Close' }).click();
	await userEvent.keyboard('{Escape}');
	await expect.element(drawer).toHaveAttribute('data-state', 'open');

	serve(empty, { id: 'workspace-2' });
	await expect.element(drawer).not.toBeInTheDocument();
	await page.getByTestId('webhooks-add').click();
	answer(accepted({ ...webhook('new'), secret: 'whsec_first' }));
	await expect.element(drawer.getByRole('textbox', { name: 'Endpoint URL' })).toHaveValue('');
	await expect.element(page.getByText('whsec_first')).not.toBeInTheDocument();
});

const menuOf = async (name: RegExp, action: string) => {
	await page.getByRole('row', { name }).getByRole('button', { name: 'More actions' }).click();
	await page.getByRole('menuitem', { name: action }).click();
};

it('says what the server answered to a test event', async () => {
	const send = vi
		.spyOn(client, 'POST')
		.mockResolvedValueOnce(accepted({ status: 'failed', response_status: 401 }))
		.mockResolvedValueOnce(accepted({ status: 'failed' }));
	render(Toaster);
	renderPage(WebhooksPage, { '/webhooks': { webhooks: [webhook('one')], events } });
	await menuOf(/one\.example\.com/, 'Send test event');
	await expect.element(page.getByText(/refused the test event with status 401/)).toBeVisible();
	expect(send.mock.calls[0]?.[0]).toBe('/webhooks/{id}/test');
	await menuOf(/one\.example\.com/, 'Send test event');
	await expect.element(page.getByText(/didn’t answer the test event/)).toBeVisible();
});

it('replaces the signing secret only after a yes, and shows the new one', async () => {
	const renew = vi
		.spyOn(client, 'POST')
		.mockResolvedValue(accepted({ ...webhook('one'), secret: 'whsec_second' }));
	renderPage(WebhooksPage, { '/webhooks': { webhooks: [webhook('one')], events } });
	await menuOf(/one\.example\.com/, 'New signing secret');
	expect(renew).not.toHaveBeenCalled();
	await page.getByRole('alertdialog').getByRole('button', { name: 'New signing secret' }).click();
	await expect.element(page.getByTestId('webhook-secret-value')).toHaveTextContent('whsec_second');
	expect(renew.mock.calls[0]?.[0]).toBe('/webhooks/{id}/secret');
});

it('keeps a header it cannot show when something else is changed', async () => {
	const change = vi.spyOn(client, 'PATCH').mockResolvedValue(accepted(webhook('one')));
	renderPage(WebhooksPage, {
		'/webhooks': { webhooks: [webhook('one', { header_names: ['Authorization'] })], events }
	});
	await page.getByRole('button', { name: 'https://one.example.com/hook' }).click();
	const drawer = page.getByRole('dialog');
	await drawer.getByRole('textbox', { name: /^Name/ }).fill('Shop');
	await drawer.getByRole('button', { name: 'Save' }).click();
	await expect.poll(() => change.mock.calls.length).toBe(1);
	expect(change.mock.calls[0]?.[1]).toMatchObject({
		body: { name: 'Shop', headers: [{ name: 'Authorization' }] }
	});
});

it('asks for the header values again when the address changes', async () => {
	const change = vi.spyOn(client, 'PATCH').mockResolvedValue(accepted(webhook('one')));
	renderPage(WebhooksPage, {
		'/webhooks': { webhooks: [webhook('one', { header_names: ['Authorization'] })], events }
	});
	await page.getByRole('button', { name: 'https://one.example.com/hook' }).click();
	const drawer = page.getByRole('dialog');
	await drawer.getByRole('textbox', { name: 'Endpoint URL' }).fill('https://two.example.com/hook');
	await expect.element(drawer.getByText(/header values again/)).toBeVisible();
	await expect.element(drawer.getByRole('button', { name: 'Save' })).toBeDisabled();
	await drawer.getByLabelText('Header value').fill('Bearer second');
	await drawer.getByRole('button', { name: 'Save' }).click();
	await expect.poll(() => change.mock.calls.length).toBe(1);
	expect(change.mock.calls[0]?.[1]).toMatchObject({
		body: {
			url: 'https://two.example.com/hook',
			headers: [{ name: 'Authorization', value: 'Bearer second' }]
		}
	});
});

it('says how deliveries went lately, and switches on again what was paused for failing', async () => {
	const change = vi.spyOn(client, 'PATCH').mockResolvedValue(accepted(webhook('two')));
	renderPage(WebhooksPage, {
		'/webhooks': {
			webhooks: [
				webhook('one', { delivered_7d: 3, failed_7d: 1 }),
				webhook('two', { enabled: false, paused_at: '2026-12-24T00:00:00Z' })
			],
			events
		}
	});
	await expect
		.element(page.getByRole('row', { name: /one\.example\.com/ }))
		.toHaveTextContent('75%');
	await expect.element(page.getByText(/two\.example\.com took no event for a day/)).toBeVisible();
	await page.getByRole('button', { name: 'Resume' }).click();
	await expect.poll(() => change.mock.calls.length).toBe(1);
	expect(change.mock.calls[0]?.[1]).toMatchObject({
		params: { path: { id: 'two' } },
		body: { enabled: true }
	});
});
