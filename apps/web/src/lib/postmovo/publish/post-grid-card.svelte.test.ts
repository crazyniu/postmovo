import { expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { QueryClientProvider } from '@tanstack/svelte-query';
import { page } from 'vitest/browser';
import { queryClient } from '#lib/query/client.ts';
import PostGridCard from './post-grid-card.svelte';
import type { PostRow } from './post-views.ts';
import type { Publication } from './queue.ts';
import '../../../routes/layout.css';

const wrapper = { wrapper: QueryClientProvider, wrapperProps: { client: queryClient } };
// SAFETY: the card reads only these fields; the others stay unset.
const publication = {
	id: 'post-1',
	workspace_id: 'w',
	status: 'scheduled',
	source_text: 'The timer that starts itself'
} as Publication;
const row: PostRow<Publication> = {
	publication,
	channels: [],
	status: 'Scheduled',
	tone: 'info',
	at: '2026-12-25T00:00:00Z',
	error: '',
	warning: ''
};

it('chooses a post by its box without opening it', async () => {
	const onopen = vi.fn();
	const onselect = vi.fn();
	render(PostGridCard, { row, when: 'Today', onopen, onselect, selecting: true }, wrapper);

	await page.getByRole('checkbox', { name: 'The timer that starts itself' }).click();
	expect(onselect).toHaveBeenCalledExactlyOnceWith(true);
	expect(onopen).not.toHaveBeenCalled();

	await page.getByTestId('post-grid-open').click();
	expect(onopen).toHaveBeenCalledOnce();
});

it('has no box where posts cannot be chosen', async () => {
	render(PostGridCard, { row, when: 'Today', onopen: () => {} }, wrapper);
	await expect.element(page.getByTestId('post-grid-open')).toBeVisible();
	expect(page.getByRole('checkbox').elements()).toHaveLength(0);
});
