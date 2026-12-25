import { afterEach, expect, it, vi } from 'vitest';
import { page } from 'vitest/browser';
import { client } from '#lib/api/client.ts';
import { accepted, clearPage, renderPage } from '../kit/page.test-support.ts';
import LogsPage from './logs-page.svelte';
import '../../../routes/layout.css';

const ago = (minutes: number) => new Date(Date.now() - minutes * 60_000).toISOString();
const answers = {
	'/webhooks': {
		webhooks: [{ id: 'hook', name: '', url: 'https://hooks.example.com/in' }],
		events: []
	},
	'/webhooks/deliveries': {
		deliveries: [
			{
				id: 'sent',
				webhook_id: 'hook',
				event_id: 'event-1',
				event_type: 'post.published',
				status: 'delivered',
				attempt_count: 1,
				response_status: 200,
				created_at: ago(5)
			},
			{
				id: 'lost',
				webhook_id: 'hook',
				event_id: 'event-2',
				event_type: 'post.failed',
				status: 'failed',
				attempt_count: 5,
				response_status: 503,
				last_error: 'endpoint answered 503',
				created_at: ago(20)
			}
		]
	},
	'/mcp/activity': [
		{
			id: 'call',
			tool_name: 'posts_create',
			client_name: 'Claude',
			status: 'success',
			duration_ms: 120,
			created_at: ago(10)
		}
	]
};

afterEach(clearPage);

it('sends a failed delivery again from its details', async () => {
	const resend = vi.spyOn(client, 'POST').mockResolvedValue(accepted());
	renderPage(LogsPage, answers);
	await expect
		.element(page.getByTestId('logs-summary'))
		.toHaveTextContent('3 events 1 error (33.3%)');
	await page.getByRole('button', { name: /post\.published/ }).click();
	const drawer = page.getByRole('dialog');
	await expect.element(drawer.getByText('event-1')).toBeVisible();
	await expect.element(drawer.getByRole('button', { name: 'Resend' })).not.toBeInTheDocument();
	await drawer.getByRole('button', { name: 'Close' }).click();
	await page.getByRole('button', { name: /post\.failed/ }).click();
	await drawer.getByRole('button', { name: 'Resend' }).click();
	await expect.poll(() => resend.mock.calls.length).toBe(1);
	expect(resend.mock.calls[0]?.[1]).toMatchObject({ params: { path: { id: 'lost' } } });
});

it('shows people without edit rights the calls only', async () => {
	renderPage(LogsPage, answers, { role: 'viewer', can_edit: false });
	await expect.element(page.getByTestId('log')).toHaveTextContent('posts_create');
	expect(vi.mocked(client.GET).mock.calls.map((call) => String(call[0]))).not.toContain(
		'/webhooks/deliveries'
	);
});

it('opens one step of the period and closes it again', async () => {
	renderPage(LogsPage, answers);
	await page.getByRole('group', { name: '3 events, 1 error' }).getByRole('button').click();
	await expect.element(page.getByTestId('logs-zoom')).toBeVisible();
	await expect
		.poll(() => page.getByRole('group').getByRole('button').elements().length)
		.toBeGreaterThan(1);
	await page.getByTestId('logs-zoom').getByRole('button', { name: 'Clear' }).click();
	await expect.element(page.getByTestId('logs-zoom')).not.toBeInTheDocument();
	expect(page.getByRole('group').getByRole('button').elements()).toHaveLength(1);
});

it('asks again by itself while it is live', async () => {
	renderPage(LogsPage, answers);
	const live = page.getByRole('button', { name: 'Live' });
	await expect.element(live).toHaveAttribute('aria-pressed', 'false');
	const asked = () =>
		vi.mocked(client.GET).mock.calls.filter((call) => String(call[0]) === '/mcp/activity').length;
	const before = asked();
	await live.click();
	await expect.element(live).toHaveAttribute('aria-pressed', 'true');
	await expect.poll(asked, { timeout: 8000 }).toBeGreaterThan(before);
});
