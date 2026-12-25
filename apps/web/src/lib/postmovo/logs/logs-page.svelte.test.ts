import { SvelteURL } from 'svelte/reactivity';
import { afterEach, beforeEach, expect, it, vi } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import { page as app } from '$app/state';
import { client } from '#lib/api/client.ts';
import { accepted, clearPage, inApp, renderPage, serve } from '../kit/page.test-support.ts';
import LogsPage from './logs-page.svelte';
import '../../../routes/layout.css';

// oxlint-disable-next-line anti-slop/no-module-mocking
vi.mock('$app/state', async () => {
	const { SvelteURL } = await import('svelte/reactivity');
	return {
		page: { url: new SvelteURL('https://app.example/logs'), route: { id: '/logs' }, shallow: null }
	};
});
// oxlint-disable-next-line anti-slop/no-module-mocking
vi.mock('$app/navigation', () => ({
	goto: async (url: URL) => {
		await Promise.resolve();
		address().search = url.search;
	}
}));

function address(): SvelteURL {
	if (!(app.url instanceof SvelteURL)) throw new Error('Expected the reactive fixture URL');
	return app.url;
}

const ago = (minutes: number) => new Date(Date.now() - minutes * 60_000).toISOString();
const url = 'https://hooks.example.com/in';
const sent = {
	kind: 'webhook',
	id: 'sent',
	created_at: ago(5),
	state: 'ok',
	activity: 'post.published',
	source: url,
	webhook_id: 'hook',
	url,
	event_id: 'event-1',
	delivery_status: 'delivered',
	attempts: 1,
	response_status: 200
};
const lost = {
	...sent,
	id: 'lost',
	created_at: ago(20),
	state: 'failed',
	activity: 'post.failed',
	error: 'endpoint answered 503',
	event_id: 'event-2',
	delivery_status: 'failed',
	attempts: 5,
	response_status: 503
};
const call = {
	kind: 'tool',
	id: 'call',
	created_at: ago(10),
	state: 'ok',
	activity: 'posts_create',
	source: 'Claude',
	duration_ms: 120
};
const summary = '/workspaces/{id}/logs/summary';
const answers = {
	'/webhooks': { webhooks: [{ id: 'hook', name: '', url }], events: [] },
	'/workspaces/{id}/logs': { entries: [sent, call, lost] },
	[summary]: { total: 73, failed: 1, bars: [{ step: 27, total: 73, failed: 1 }] },
	'/webhooks/deliveries/{id}': {
		...{ id: 'lost', webhook_id: 'hook', event_id: 'event-2', event_type: 'post.failed' },
		...{ status: 'failed', attempt_count: 6, response_status: 502, created_at: ago(20) },
		...{ url, header_names: [], payload: '{"id":"event-2"}', response_body: 'Bad gateway' }
	}
};

/** What the page asked the list for, the latest last. */
const asked = (path = '/workspaces/{id}/logs') =>
	vi
		.mocked(client.GET)
		.mock.calls.filter((request) => String(request[0]) === path)
		.map((request) => JSON.stringify(request[1]));

beforeEach(() => {
	address().search = '';
});
afterEach(clearPage);

it('shows what was sent and answered, and says how a resent delivery went', async () => {
	const resend = vi.spyOn(client, 'POST').mockResolvedValue(accepted());
	renderPage(LogsPage, answers);
	await expect
		.element(page.getByTestId('logs-summary'))
		.toHaveTextContent('73 events 1 error (1.4%)');
	await page.getByRole('button', { name: /post\.published/ }).click();
	const drawer = page.getByRole('dialog');
	await expect.element(drawer.getByText('event-1', { exact: true })).toBeVisible();
	await expect.element(drawer.getByRole('button', { name: 'Resend' })).not.toBeInTheDocument();
	await drawer.getByRole('button', { name: 'Close' }).click();
	await page.getByRole('button', { name: /post\.failed/ }).click();
	await expect.element(drawer.getByText('Bad gateway')).toBeVisible();
	await drawer.getByRole('button', { name: 'Resend' }).click();
	await expect.poll(() => resend.mock.calls.length).toBe(1);
	expect(resend.mock.calls[0]?.[1]).toMatchObject({ params: { path: { id: 'lost' } } });
	// It is asked for again until its result is there.
	await expect
		.poll(() => asked('/webhooks/deliveries/{id}').length, { timeout: 5000 })
		.toBeGreaterThan(1);
	await expect.element(drawer.getByRole('button', { name: 'Resend' })).toBeEnabled();
});

it('keeps filters, order and period in the address and asks the server for them', async () => {
	address().search = '?type=webhook&webhook=hook&period=day';
	renderPage(LogsPage, answers);
	await expect.element(page.getByTestId('logs-webhook')).toHaveTextContent('hooks.example.com');
	expect(asked().at(-1)).toContain('"kinds":"webhook"');
	expect(asked().at(-1)).toContain('"webhook_id":"hook"');

	await page.getByRole('button', { name: '503', exact: true }).click();
	await expect.poll(() => address().searchParams.get('status')).toBe('failed');
	await expect.poll(() => asked().at(-1)).toContain('"states":"failed"');
	await page.getByRole('button', { name: 'Time', exact: true }).click();
	await expect.poll(() => address().searchParams.get('order')).toBe('oldest');
	await expect.poll(() => asked().at(-1)).toContain('"order":"oldest"');
	await page.getByTestId('logs-webhook').getByRole('button', { name: 'Clear' }).click();
	await expect.element(page.getByTestId('logs-webhook')).not.toBeInTheDocument();
	expect(address().searchParams.get('period')).toBe('day');
});

it('reads on past the first page', async () => {
	serve(answers);
	vi.mocked(client.GET).mockImplementation(async (path, options) => {
		if (path !== '/workspaces/{id}/logs')
			return {
				data: Object.entries(answers).find(([key]) => key === path)?.[1] ?? {},
				response: new Response()
			};
		const later = JSON.stringify(options).includes('"cursor":"more"');
		return {
			data: later ? { entries: [lost] } : { entries: [sent, call], next_cursor: 'more' },
			response: new Response()
		};
	});
	render(LogsPage, {}, inApp);
	await expect.element(page.getByRole('button', { name: /post\.failed/ })).toBeVisible();
	expect(page.getByTestId('log').elements()).toHaveLength(3);
	await expect.element(page.getByRole('button', { name: 'Load more' })).not.toBeInTheDocument();
});

it('says why nothing is listed and how to see more', async () => {
	address().search = '?status=failed';
	renderPage(LogsPage, { ...answers, [summary]: { total: 0, failed: 0, bars: [] } });
	const empty = page.getByTestId('logs-empty');
	await expect.element(empty).toHaveTextContent('Nothing matches your filters');
	await empty.getByRole('button', { name: 'Clear filters' }).click();
	await expect.element(empty).toHaveTextContent('Nothing happened in this period');
	await empty.getByRole('button', { name: 'Look at 30 days' }).click();
	await expect.element(empty).toHaveTextContent('No activity yet');
	expect(address().search).toBe('?period=month');
});

it('opens one step of the period and closes it again', async () => {
	renderPage(LogsPage, answers);
	await page.getByRole('group', { name: '73 events, 1 error' }).getByRole('button').click();
	await expect.element(page.getByTestId('logs-zoom')).toBeVisible();
	const { searchParams } = address();
	const stretch =
		Date.parse(searchParams.get('to') ?? '') - Date.parse(searchParams.get('from') ?? '');
	expect(stretch).toBe(6 * 60 * 60_000);
	await page.getByTestId('logs-zoom').getByRole('button', { name: 'Clear' }).click();
	await expect.element(page.getByTestId('logs-zoom')).not.toBeInTheDocument();
});

it('asks again by itself while it is live, but not over an open entry', async () => {
	renderPage(LogsPage, answers);
	const live = page.getByRole('button', { name: 'Live' });
	await expect.element(live).toHaveAttribute('aria-pressed', 'false');
	const before = asked(summary).length;
	await live.click();
	await expect.element(live).toHaveAttribute('aria-pressed', 'true');
	await expect.poll(() => asked(summary).length, { timeout: 8000 }).toBeGreaterThan(before);
	await page.getByRole('button', { name: /posts_create/ }).click();
	await expect.element(page.getByRole('dialog')).toBeVisible();
	const paused = asked(summary).length;
	await new Promise((resolve) => setTimeout(resolve, 5500));
	expect(asked(summary)).toHaveLength(paused);
}, 25_000);

it('follows a new log search supplied by the address without restoring the old search', async () => {
	address().search = '?search=first';
	renderPage(LogsPage, answers);
	const search = page.getByRole('searchbox', { name: 'Search' });
	await expect.element(search).toHaveValue('first');
	address().search = '?search=next';
	await expect.element(search).toHaveValue('next');
	await expect.poll(() => asked().at(-1)).toContain('"search":"next"');
	await new Promise((resolve) => setTimeout(resolve, 700));
	expect(address().searchParams.get('search')).toBe('next');
	await search.fill('typed');
	await expect.poll(() => address().searchParams.get('search')).toBe('typed');
	await expect.poll(() => asked().at(-1)).toContain('"search":"typed"');
});
