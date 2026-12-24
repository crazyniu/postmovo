import { afterEach, beforeEach, expect, it, vi } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import { client } from '#lib/api/client.ts';
import { accepted, clearPage, inApp, serve } from '../kit/page.test-support.ts';
import ApprovalsPage from './approvals-page.svelte';
import '../../../routes/layout.css';

const review = (n: number, text: string, current = true) => ({
	id: `review-${n}`,
	publication_id: `post-${n}`,
	workspace_id: 'workspace-1',
	epoch: n,
	current,
	note: '',
	reviewer_id: 'me',
	requested_by: 'mina',
	requested_by_name: 'Mina',
	includes_schedule: true,
	created_at: '2026-12-22T09:00:00Z',
	snapshot: {
		id: `post-${n}`,
		workspace_id: 'workspace-1',
		title: '',
		source_text: text,
		status: 'draft',
		scheduled_at: '',
		segments: [{ id: `segment-${n}`, body: text, media: [] }],
		media: [],
		renditions: []
	}
});
const items = [review(1, 'We are open'), review(2, 'Winter window', false), review(3, 'Fair')];
const show = () => {
	serve({ '/publication-reviews': { items, has_more: false }, '/accounts': [] });
	return render(ApprovalsPage, { workspaceId: 'workspace-1' }, inApp);
};
const post = (name: string) => page.getByRole('button', { name });
const drawer = page.getByTestId('approval-drawer');

beforeEach(() => page.viewport(1200, 900));
afterEach(clearPage);

it('asks for changes only with words about them, and the post leaves the list', async () => {
	const put = vi.spyOn(client, 'PUT').mockResolvedValue(accepted({}));
	await show();
	await post('We are open').click();
	await drawer.getByRole('button', { name: 'Request changes' }).click();
	const field = drawer.getByRole('textbox', { name: 'Feedback' });
	await expect.element(field).toHaveFocus();
	await expect.element(field).toHaveAttribute('aria-invalid', 'true');
	expect(put).not.toHaveBeenCalled();
	await field.fill('Name the opening hours.');
	await drawer.getByRole('button', { name: 'Request changes' }).click();
	expect(JSON.stringify(put.mock.calls)).toContain(
		'{"expected_epoch":1,"decision":"changes_requested","feedback":"Name the opening hours."}'
	);
	await expect.poll(() => post('We are open').elements()).toHaveLength(0);
});

it('approves chosen posts after a question, without those that changed since', async () => {
	const send = vi.spyOn(client, 'POST').mockResolvedValue(
		accepted({
			results: [{ publication_id: 'post-1', review_id: 'review-1', outcome: 'approved' }]
		})
	);
	await show();
	await page.getByRole('checkbox', { name: 'We are open' }).click();
	await page.getByRole('checkbox', { name: 'Winter window' }).click();
	await page.getByRole('button', { name: 'Approve', exact: true }).click();
	expect(send).not.toHaveBeenCalled();
	await page.getByRole('dialog').getByRole('button', { name: 'Approve all' }).click();
	expect(JSON.stringify(send.mock.calls)).toContain(
		'"items":[{"publication_id":"post-1","review_id":"review-1","expected_epoch":1}]'
	);
	await expect.poll(() => post('We are open').elements()).toHaveLength(0);
	await expect.element(post('Winter window')).toBeVisible();
});

it('offers no decision about a post that changed after it was sent', async () => {
	await show();
	await post('Winter window').click();
	await expect.element(drawer.getByText('It needs to be sent again.')).toBeVisible();
	expect(drawer.getByRole('button', { name: /^Approve/ }).elements()).toHaveLength(0);
});
