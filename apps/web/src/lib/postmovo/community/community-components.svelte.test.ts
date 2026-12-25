import { expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { QueryClientProvider } from '@tanstack/svelte-query';
import { page, userEvent } from 'vitest/browser';
import { m } from '#lib/paraglide/messages.js';
import { queryClient } from '#lib/query/client.ts';
import CommentCard from './comment-card.svelte';
import type { EngagementItem } from './community.ts';
import { createReplying } from './replying.svelte.ts';
import '../../../routes/layout.css';

const wrapper = { wrapper: QueryClientProvider, wrapperProps: { client: queryClient } };

function comment(id: string, at: string, extra: Partial<EngagementItem> = {}): EngagementItem {
	// SAFETY: the fixture sets every field the components read; the others stay unset.
	return {
		id,
		kind: 'comment',
		workspace_id: 'w',
		social_account_id: 'a',
		platform: 'youtube',
		publication_id: '',
		rendition_id: `post-${id}`,
		publication_title: `Post ${id}`,
		provider_post_url: 'https://www.youtube.com/watch?v=vid',
		remote_id: `c-${id}`,
		author_name: `Fan ${id}`,
		body: `Comment ${id}`,
		is_ours: false,
		can_reply: true,
		can_hide: true,
		created_at: at,
		...extra
	} as EngagementItem;
}

const replyingWith = (more: Partial<ReturnType<typeof createReplying>>) =>
	Object.assign(
		createReplying(() => ({ actorId: 'u', workspaceId: 'w' })),
		more
	);

it('marks a comment answered from its round button and links it on its network', async () => {
	const toggleAnswered = vi.fn();
	const props = {
		item: comment('1', '2026-12-19T10:00:00Z'),
		canEdit: true,
		replying: replyingWith({ toggleAnswered }),
		openId: '',
		saved: [],
		onchange: vi.fn()
	};
	const screen = await render(CommentCard, props, wrapper);
	const answered = page.getByTestId('community-answered');
	await expect.element(answered).toHaveAttribute('aria-pressed', 'false');
	await answered.click();
	expect(toggleAnswered).toHaveBeenCalledOnce();
	await expect
		.element(page.getByRole('link', { name: 'View on YouTube' }))
		.toHaveAttribute('href', 'https://www.youtube.com/watch?v=vid&lc=c-1');

	await screen.rerender({
		item: comment('1', '2026-12-19T10:00:00Z', { read_at: '2026-12-19T11:00:00Z' })
	});
	await expect.element(answered).toHaveAttribute('aria-pressed', 'true');

	// Lemmy turns Markdown into bold text, so it is shown that way here too.
	const words = { body: 'Also with **pictures**?', reply_body: 'Yes, with **pictures**.' };
	await screen.rerender({
		item: comment('1', '2026-12-19T10:00:00Z', { platform: 'lemmy', ...words })
	});
	await expect
		.poll(() =>
			page
				.getByText('pictures', { exact: true })
				.elements()
				.map((element) => element.localName)
		)
		.toEqual(['strong', 'strong']);
});

it('shows the answer an app wrote, to send, to change or to throw away', async () => {
	const send = vi.fn();
	const discard = vi.fn();
	const start = vi.fn();
	const props = {
		item: comment('1', '2026-12-19T10:00:00Z', {
			prepared_reply: 'Thanks for watching!',
			prepared_reply_by: 'Claude'
		}),
		canEdit: true,
		replying: replyingWith({ send, discard, start }),
		openId: '',
		saved: [],
		onchange: vi.fn()
	};
	const screen = await render(CommentCard, props, wrapper);
	const prepared = page.getByTestId('prepared-reply');
	await expect.element(prepared).toHaveTextContent('Thanks for watching!');
	await expect.element(prepared).toHaveTextContent('Claude');
	await prepared.getByRole('button', { name: m.engagement_send_reply() }).click();
	expect(send).toHaveBeenCalledWith(props.item, 'Thanks for watching!');
	await prepared.getByRole('button', { name: m.common_edit() }).click();
	expect(start).toHaveBeenCalledOnce();
	await prepared.getByRole('button', { name: m.settings_backup_discard() }).click();
	expect(discard).toHaveBeenCalledOnce();

	// While it is being changed the reply box takes its place.
	await screen.rerender({ openId: '1' });
	await expect.element(page.getByPlaceholder(m.engagement_reply_placeholder())).toBeInTheDocument();
	await expect.element(prepared).not.toBeInTheDocument();
});

it('offers likes, hiding and deleting under an answer as well, and shows a hidden comment again', async () => {
	const onchange = vi.fn();
	const hidden = comment('1', '2026-12-19T10:00:00Z', {
		platform: 'facebook',
		hidden: true,
		can_unhide: true
	});
	const theirs = comment('2', '2026-12-19T11:00:00Z', { can_like: true, like_count: 3 });
	const ours = comment('3', '2026-12-19T12:00:00Z', { is_ours: true, can_delete: true });
	await render(
		CommentCard,
		{
			item: { ...hidden, reply_body: 'Comment 3' },
			replies: [theirs, ours],
			canEdit: true,
			replying: replyingWith({}),
			openId: '2',
			saved: [],
			onchange
		},
		wrapper
	);
	await expect.element(page.getByText(m.postmovo_comment_hidden())).toBeVisible();
	await page.getByRole('button', { name: m.postmovo_comment_unhide() }).click();
	expect(onchange).toHaveBeenLastCalledWith(expect.objectContaining({ id: '1' }), 'unhide');
	await page.getByTestId('community-like').click();
	expect(onchange).toHaveBeenLastCalledWith(theirs, 'like');
	await page.getByRole('button', { name: m.common_delete() }).click();
	expect(onchange).toHaveBeenLastCalledWith(ours, 'delete');
	await expect
		.element(page.getByText(m.postmovo_comment_replying_to({ name: 'Fan 2' })))
		.toBeVisible();
	// The network has listed our answer, so it does not stand there twice.
	await expect.element(page.getByText('Comment 3')).toBeVisible();
	await expect.element(page.getByTestId('community-own-reply')).not.toBeInTheDocument();
});

it('keeps what was written when Escape closes the reply box', async () => {
	const replying = createReplying(() => ({ actorId: 'u', workspaceId: 'w' }));
	const item = comment('1', '2026-12-19T10:00:00Z');
	const props = { item, canEdit: true, replying, openId: '1', saved: [], onchange: vi.fn() };
	await render(CommentCard, props, wrapper);
	const box = page.getByPlaceholder(m.engagement_reply_placeholder());
	await box.fill('Thank y');
	expect(replying.writingFor).toBe('1');
	await userEvent.keyboard('{Escape}');
	expect(replying.writingFor).toBe('');
	expect(replying.closed).toBe(true);
	await expect.element(box).toHaveValue('Thank y');
});
