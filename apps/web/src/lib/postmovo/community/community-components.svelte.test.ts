import { beforeEach, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { QueryClientProvider } from '@tanstack/svelte-query';
import { createRawSnippet } from 'svelte';
import { page } from 'vitest/browser';
import { m } from '#lib/paraglide/messages.js';
import { queryClient } from '#lib/query/client.ts';
import CommentCard from './comment-card.svelte';
import PostStrip from './post-strip.svelte';
import { groupByPost, type EngagementItem } from './community.ts';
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

beforeEach(() => localStorage.clear());

it('lists a first handful of posts, sorts by unanswered and folds to pictures', async () => {
	// Folding is a wide-screen control.
	await page.viewport(1280, 800);
	// Ten posts: post 0 is the newest; post 9, the oldest, has two unanswered.
	const items = Array.from({ length: 10 }, (_, index) =>
		comment(String(index), `2026-12-${String(19 - index).padStart(2, '0')}T10:00:00Z`, {
			read_at: index === 9 ? undefined : '2026-12-19T12:00:00Z'
		})
	);
	items.push(comment('9b', '2026-12-10T11:00:00Z', { rendition_id: 'post-9' }));
	const onselect = vi.fn();
	await render(
		PostStrip,
		{
			workspaceId: 'w',
			groups: groupByPost(items),
			selectedKey: 'post-0',
			accountByID: new Map(),
			onselect
		},
		wrapper
	);
	const strip = page.getByTestId('community-post-strip');
	const posts = () => strip.getByRole('button', { name: /^Post \d/ }).all();

	expect(await posts()).toHaveLength(8);
	await page.getByRole('button', { name: 'Show all 10 posts' }).click();
	expect(await posts()).toHaveLength(10);

	await page.getByRole('button', { name: 'Sort posts' }).click();
	await page.getByRole('menuitemradio', { name: 'Most unanswered' }).click();
	await expect.element((await posts())[0]).toHaveTextContent('Post 9');
	await expect.element((await posts())[0]).toHaveTextContent('2 unanswered');
	expect(localStorage.getItem('postmovo.community.post-sort')).toBe('unanswered');

	await (await posts())[0].click();
	expect(onselect).toHaveBeenCalledWith('post-9');

	await page.getByTestId('community-fold-posts').click();
	await expect
		.element(page.getByTestId('community-fold-posts'))
		.toHaveAttribute('aria-expanded', 'false');
	// Folded, each post keeps its name for assistive tech while its text hides.
	await expect.element(page.getByRole('button', { name: 'Post 9' })).toBeVisible();
	await expect.element(page.getByText('2 unanswered')).not.toBeVisible();
});

it('marks a comment answered from its round button and links it on its network', async () => {
	const ontoggleanswered = vi.fn();
	const props = {
		item: comment('1', '2026-12-19T10:00:00Z'),
		canEdit: true,
		busy: false,
		answering: false,
		replyOpen: false,
		onreply: vi.fn(),
		onhide: vi.fn(),
		ontoggleanswered,
		onsendprepared: vi.fn(),
		ondiscardprepared: vi.fn(),
		replyBox: createRawSnippet(() => ({ render: () => '<div></div>' }))
	};
	const screen = await render(CommentCard, props, wrapper);
	const answered = page.getByTestId('community-answered');
	await expect.element(answered).toHaveAttribute('aria-pressed', 'false');
	await answered.click();
	expect(ontoggleanswered).toHaveBeenCalledOnce();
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
	const onsendprepared = vi.fn();
	const ondiscardprepared = vi.fn();
	const onreply = vi.fn();
	const props = {
		item: comment('1', '2026-12-19T10:00:00Z', {
			prepared_reply: 'Thanks for watching!',
			prepared_reply_by: 'Claude'
		}),
		canEdit: true,
		busy: false,
		answering: false,
		replyOpen: false,
		onreply,
		onhide: vi.fn(),
		ontoggleanswered: vi.fn(),
		onsendprepared,
		ondiscardprepared,
		replyBox: createRawSnippet(() => ({ render: () => '<div data-testid="reply-box"></div>' }))
	};
	const screen = await render(CommentCard, props, wrapper);
	const prepared = page.getByTestId('prepared-reply');
	await expect.element(prepared).toHaveTextContent('Thanks for watching!');
	await expect.element(prepared).toHaveTextContent('Claude');
	await prepared.getByRole('button', { name: m.engagement_send_reply() }).click();
	expect(onsendprepared).toHaveBeenCalledOnce();
	await prepared.getByRole('button', { name: m.common_edit() }).click();
	expect(onreply).toHaveBeenCalledOnce();
	await prepared.getByRole('button', { name: m.settings_backup_discard() }).click();
	expect(ondiscardprepared).toHaveBeenCalledOnce();

	// While it is being changed the reply box takes its place.
	await screen.rerender({ replyOpen: true });
	await expect.element(page.getByTestId('reply-box')).toBeInTheDocument();
	await expect.element(prepared).not.toBeInTheDocument();
});
