import { afterEach, expect, it, vi } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import { clearPage, inApp, renderPage, serve } from '../kit/page.test-support.ts';
import ApiButton from './api-button.svelte';
import WebhooksPage from '../webhooks/webhooks-page.svelte';
import '../../../routes/layout.css';

const answers = {
	'/feature-visibility': { api_url: 'https://api.example.com/v1' },
	'/webhooks': {
		webhooks: [
			{
				id: 'hook-1',
				url: 'https://example.com/hook',
				events: ['post.failed'],
				enabled: true,
				created_at: '2026-12-01T00:00:00Z'
			}
		],
		event_types: ['post.published', 'post.failed']
	}
};

afterEach(clearPage);

it('gives a request for this workspace to copy, in the language picked for the whole list', async () => {
	const copy = vi.spyOn(navigator.clipboard, 'writeText').mockResolvedValue();
	renderPage(WebhooksPage, answers);
	await page.getByTestId('api-open').click();
	const drawer = page.getByTestId('api-drawer');
	await drawer.getByRole('button', { name: /^List webhooks / }).click();
	const lines = drawer.getByTestId('endpoint-example-lines');
	await expect.element(lines).toHaveTextContent('/webhooks?workspace_id=workspace-1');
	await drawer.getByTestId('endpoint-example-python').click();
	await expect.element(lines).toHaveTextContent('requests.get(');

	await drawer.getByRole('button', { name: 'Copy prompt: Delete a webhook' }).click();
	await expect.poll(() => copy.mock.calls.length).toBe(1);
	expect(copy.mock.calls[0][0]).toContain('Delete a webhook (DELETE /webhooks/{id})');

	await expect
		.element(drawer.getByRole('link', { name: 'Create key' }))
		.toHaveAttribute('href', '/api-keys?new=1');
});

it('is there for members and left out for people who only approve', async () => {
	serve(answers);
	const { unmount } = await render(ApiButton, { page: 'posts' }, inApp);
	await expect.element(page.getByTestId('api-open')).toBeVisible();
	await unmount();
	serve(answers, { review_only_access: true });
	render(ApiButton, { page: 'posts' }, inApp);
	await expect.element(page.getByTestId('api-open')).not.toBeInTheDocument();
});
