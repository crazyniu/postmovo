import { flushSync } from 'svelte';
import { SvelteURL } from 'svelte/reactivity';
import { page } from '$app/state';
import { expect, it, vi } from 'vitest';
import { openNewFromAddress } from './open-new.svelte.ts';

// oxlint-disable-next-line anti-slop/no-module-mocking
vi.mock('$app/state', async () => {
	const { SvelteURL } = await import('svelte/reactivity');
	return { page: { url: new SvelteURL('https://app.example/webhooks') } };
});
// oxlint-disable-next-line anti-slop/no-module-mocking
vi.mock('$app/navigation', () => ({
	goto: async (url: URL) => {
		await Promise.resolve();
		address().search = url.search;
	}
}));

function address(): SvelteURL {
	if (!(page.url instanceof SvelteURL)) throw new Error('Expected the reactive fixture URL');
	return page.url;
}

it('opens the form when the page is ready, once for each visit, and keeps the rest of the address', async () => {
	let ready = $state(false);
	const open = vi.fn();
	address().search = '?search=a&new=1';
	const leave = $effect.root(() => openNewFromAddress(() => ready, open));
	flushSync();
	expect(open).not.toHaveBeenCalled();

	ready = true;
	flushSync();
	expect(open).toHaveBeenCalledOnce();
	await vi.waitFor(() => expect(address().search).toBe('?search=a'));

	// Asked for again while the page is already open.
	address().search = '?new=1';
	flushSync();
	expect(open).toHaveBeenCalledTimes(2);
	leave();
});
