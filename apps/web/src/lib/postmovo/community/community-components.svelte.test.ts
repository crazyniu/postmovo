import { expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { QueryClientProvider } from '@tanstack/svelte-query';
import { page } from 'vitest/browser';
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
		replyOpen: false,
		saved: [],
		onhide: vi.fn()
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
		replyOpen: false,
		saved: [],
		onhide: vi.fn()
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
	await screen.rerender({ replyOpen: true });
	await expect.element(page.getByPlaceholder(m.engagement_reply_placeholder())).toBeInTheDocument();
	await expect.element(prepared).not.toBeInTheDocument();
});
