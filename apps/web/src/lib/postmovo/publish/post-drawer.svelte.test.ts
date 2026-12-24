import { expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { QueryClientProvider } from '@tanstack/svelte-query';
import { page } from 'vitest/browser';
import { m } from '#lib/paraglide/messages.js';
import { queryClient } from '#lib/query/client.ts';
import PostDrawer from './post-drawer.svelte';
import type { PostNumbers } from './post-numbers.ts';
import type { PostRow } from './post-views.ts';
import type { Publication, Rendition } from './queue.ts';
import '../../../routes/layout.css';

const wrapper = { wrapper: QueryClientProvider, wrapperProps: { client: queryClient } };

function sentPost(platforms: string[], statuses: string[] = []): PostRow<Publication> {
	// SAFETY: the fixtures set every field the drawer reads; the others stay unset.
	const publication = {
		id: 'post-1',
		workspace_id: 'w',
		status: 'published',
		source_text: 'The timer that starts itself',
		actual_run_at: '2026-12-20T09:00:00Z',
		renditions: platforms.map(
			(platform, index) =>
				({
					id: `r-${platform}`,
					platform,
					social_account_id: `a-${platform}`,
					status: statuses[index] ?? 'published',
					published_at: '2026-12-20T09:00:00Z',
					settings: {}
				}) as Rendition
		)
	} as Publication;
	return {
		publication,
		channels: [],
		status: 'Published',
		tone: 'success',
		at: '2026-12-20T09:00:00Z',
		error: '',
		warning: ''
	};
}

const numbers = new Map<string, PostNumbers>([
	['r-youtube', { views: 18_037, likes: 239, comments: 907 }],
	['r-x', { likes: 12, comments: 0 }]
]);

function open(row: PostRow<Publication>, extra: { previous?: () => void; next?: () => void } = {}) {
	return render(
		PostDrawer,
		{
			open: true,
			row,
			workspaceId: 'w',
			timeZone: 'UTC',
			accountByID: new Map(),
			channelName: (_account, platform = '') => platform,
			formatDateTime: (at) => at ?? '',
			numbers,
			...extra
		},
		wrapper
	);
}

const sections = () =>
	[...document.querySelectorAll('[data-testid="post-drawer"] section')].map((section) =>
		section.getAttribute('data-testid')
	);

it('leads a sent post with the numbers its networks reported', async () => {
	await page.viewport(1280, 900);
	await open(sentPost(['youtube', 'x']));
	const analytics = page.getByTestId('post-drawer-analytics');
	await expect.element(analytics).toBeVisible();
	expect(sections()[0]).toBe('post-drawer-analytics');
	const labels = [...analytics.element().querySelectorAll('dt')].map((item) => item.textContent);
	expect(labels).toEqual([m.analytics_views(), m.analytics_likes(), m.common_comments()]);
	// Only a channel with comments leads to them.
	const links = [...analytics.element().querySelectorAll('a')];
	expect(links).toHaveLength(1);
	const target = new URL(links[0]?.href ?? '');
	expect(target.pathname).toBe('/community');
	expect(target.searchParams.get('post')).toBe('r-youtube');
	expect(target.searchParams.get('publication')).toBe('post-1');
});

it('keeps a failure above the numbers', async () => {
	await open(sentPost(['youtube', 'x'], ['published', 'failed']));
	await expect.element(page.getByTestId('post-drawer-analytics')).toBeVisible();
	expect(sections().at(-1)).toBe('post-drawer-analytics');
});

it('says the numbers could not be read instead of that there are none', async () => {
	// No server answers here, and the page holds nothing for this network.
	await open(sentPost(['telegram']));
	await expect
		.element(page.getByText(m.analytics_failed_load()), { timeout: 10_000 })
		.toBeVisible();
	await expect.element(page.getByTestId('post-drawer')).toHaveFocus();
});

it('steps to the next listed post and stays put at the end', async () => {
	const next = vi.fn();
	await open(sentPost(['youtube']), { next });
	await page.getByRole('button', { name: m.postmovo_post_next() }).click();
	expect(next).toHaveBeenCalledOnce();
	await expect
		.element(page.getByRole('button', { name: m.postmovo_post_previous() }))
		.toHaveAttribute('aria-disabled', 'true');
});
