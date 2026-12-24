import { afterEach, beforeEach, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import { client } from '#lib/api/client.ts';
import { m } from '#lib/paraglide/messages.js';
import VideoApproval from './video-approval.svelte';
import '../../../routes/layout.css';

const post = vi.fn();
const inAnHour = new Date(Date.now() + 3_600_000).toISOString();
const anHourAgo = new Date(Date.now() - 3_600_000).toISOString();

function waiting(scheduledAt: string, revision = 4) {
	return {
		publication: { id: 'post-1', workspace_id: 'w', revision, scheduled_at: scheduledAt },
		rendition: { social_account_id: 'channel-1' }
	};
}

beforeEach(() => {
	post.mockReset();
	vi.spyOn(client, 'POST').mockImplementation(post);
});
afterEach(() => vi.restoreAllMocks());

it('approves the version on screen with one click, and asks again for the next one', async () => {
	post.mockResolvedValueOnce({ data: {}, response: new Response(null, { status: 200 }) });
	const screen = await render(VideoApproval, waiting(inAnHour));
	const notice = page.getByTestId('video-approval');
	await expect.element(notice).toHaveTextContent(m.postmovo_youtube_waits());

	await notice.getByRole('button', { name: m.postmovo_youtube_approve() }).click();
	await expect.element(notice).not.toBeInTheDocument();
	expect(post).toHaveBeenCalledExactlyOnceWith('/publications/{id}/channels/{account_id}/approve', {
		params: { path: { id: 'post-1', account_id: 'channel-1' } },
		body: { expected_revision: 4 }
	});

	await screen.rerender(waiting(inAnHour, 5));
	await expect.element(notice).toBeVisible();
});

it('says that a video whose time has passed goes out at once', async () => {
	await render(VideoApproval, waiting(anHourAgo));
	const notice = page.getByTestId('video-approval');
	await expect.element(notice).toHaveTextContent(m.postmovo_youtube_waits_due());
	await expect
		.element(notice.getByRole('button', { name: m.postmovo_youtube_approve_now() }))
		.toBeVisible();
});

it('keeps the button when the approval did not reach the server', async () => {
	post.mockRejectedValueOnce(new TypeError('Failed to fetch'));
	await render(VideoApproval, waiting(inAnHour));
	const approve = page.getByRole('button', { name: m.postmovo_youtube_approve() });
	await approve.click();
	await vi.waitFor(() => expect(post).toHaveBeenCalledOnce());
	await expect.element(approve).toBeEnabled();
});
