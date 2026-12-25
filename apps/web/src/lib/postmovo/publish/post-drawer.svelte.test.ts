import { expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { QueryClientProvider } from '@tanstack/svelte-query';
import { page } from 'vitest/browser';
import { m } from '#lib/paraglide/messages.js';
import { serve, clearPage } from '#lib/postmovo/kit/page.test-support.ts';
import { queryClient } from '#lib/query/client.ts';
import PostDrawer from './post-drawer.svelte';
import type { PostNumbers } from './post-numbers.ts';
import type { PostRow } from './post-views.ts';
import type { Publication, Rendition } from './queue.ts';
import '../../../routes/layout.css';

const wrapper = { wrapper: QueryClientProvider, wrapperProps: { client: queryClient } };
// Too new for a curve, whose place would be kept while it loads.
const sentAt = new Date(Date.now() - 3_600_000).toISOString();

function sentPost(platforms: string[], statuses: string[] = []): PostRow<Publication> {
	// SAFETY: the fixtures set every field the drawer reads; the others stay unset.
	const publication = {
		id: 'post-1',
		workspace_id: 'w',
		status: 'published',
		source_text: 'The timer that starts itself',
		actual_run_at: sentAt,
		renditions: platforms.map(
			(platform, index) =>
				({
					id: `r-${platform}`,
					platform,
					social_account_id: `a-${platform}`,
					status: statuses[index] ?? 'published',
					published_at: sentAt,
					settings: {}
				}) as Rendition
		)
	} as Publication;
	return {
		publication,
		channels: [],
		status: 'Published',
		tone: 'success',
		at: sentAt,
		error: '',
		warning: ''
	};
}

const numbers = new Map<string, PostNumbers>([
	['r-youtube', { seen: 18_037, views: 18_037, likes: 239, comments: 907, engagement: 1_146 }],
	['r-x', { likes: 12, comments: 0 }]
]);

function open(row: PostRow<Publication>, extra: { previous?: () => void; next?: () => void } = {}) {
	return render(
		PostDrawer,
		{
			open: true,
			row,
			workspaceId: 'w',
			accountByID: new Map(),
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

it('shows each network’s own numbers, and their sum below', async () => {
	await page.viewport(1280, 900);
	await open(sentPost(['youtube', 'x']));
	const analytics = page.getByTestId('post-numbers');
	await expect.element(analytics).toBeVisible();
	expect(sections()).toEqual(['post-drawer-content', 'post-drawer-platforms', 'post-numbers']);
	const labels = [...analytics.element().querySelectorAll('dt')].map((item) => item.textContent);
	expect(labels).toEqual([
		m.analytics_views(),
		m.analytics_likes(),
		m.common_comments(),
		m.analytics_engagement_rate()
	]);
	await expect.element(analytics.getByText('251', { exact: true })).toBeVisible();
	const channels = page.getByTestId('channel-numbers');
	await expect.element(channels.first()).toHaveTextContent('239');
	await expect.element(channels.last()).toHaveTextContent('12');
	// Only a channel with comments leads to them.
	const links = channels.elements().flatMap((list) => [...list.querySelectorAll('a')]);
	expect(links).toHaveLength(1);
	const target = new URL(links[0]?.href ?? '');
	expect(target.pathname).toBe('/community');
	expect(target.searchParams.get('post')).toBe('r-youtube');
	expect(target.searchParams.get('publication')).toBe('post-1');
});

it('says on which network it failed', async () => {
	await open(sentPost(['youtube', 'x'], ['published', 'failed']));
	const platforms = page.getByTestId('post-drawer-platforms');
	await expect.element(platforms.getByText(m.activity_status_failed())).toBeVisible();
	await expect.element(platforms.getByText(m.activity_status_published())).toBeVisible();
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

it('keeps combined historical numbers when all channels stop reporting them', async () => {
	const row = sentPost(['youtube', 'x']);
	row.publication.id = 'retained-post';
	serve({
		'/analytics/publications/{id}': {
			publication_id: row.publication.id,
			refreshing: false,
			growth: [],
			renditions: [
				{
					rendition_id: 'r-youtube',
					status: 'permission_required',
					error_code: 'feature_disabled',
					metric_availability: 'available',
					metrics: { likes: 239 },
					collected_at: sentAt
				},
				{
					rendition_id: 'r-x',
					status: 'unsupported',
					metric_availability: 'available',
					metrics: { likes: 12 },
					collected_at: sentAt
				}
			]
		}
	});
	try {
		await open(row);
		const channels = page.getByTestId('channel-numbers');
		await expect.element(channels.first()).toHaveTextContent('239');
		await expect.element(channels.last()).toHaveTextContent('12');
		await expect
			.element(page.getByText(m.postmovo_numbers_none({ network: 'YouTube' })))
			.toBeInTheDocument();
		await expect
			.element(page.getByTestId('post-numbers').getByText('251', { exact: true }), {
				timeout: 2000
			})
			.toBeInTheDocument();
	} finally {
		clearPage();
	}
});

it('hides the combined panel when its channels have never reported numbers', async () => {
	const row = sentPost(['youtube', 'x']);
	row.publication.id = 'no-measurements';
	serve({
		'/analytics/publications/{id}': {
			publication_id: row.publication.id,
			refreshing: false,
			growth: [],
			renditions: [
				{ rendition_id: 'r-youtube', status: 'unsupported', metrics: {} },
				{ rendition_id: 'r-x', status: 'unsupported', metrics: {} }
			]
		}
	});
	try {
		await open(row);
		await expect
			.element(page.getByText(m.postmovo_numbers_none({ network: 'YouTube' })))
			.toBeInTheDocument();
		await expect.element(page.getByTestId('post-numbers')).not.toBeInTheDocument();
	} finally {
		clearPage();
	}
});
