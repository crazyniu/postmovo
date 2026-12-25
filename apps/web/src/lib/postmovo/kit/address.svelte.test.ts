import { flushSync } from 'svelte';
import { SvelteURL } from 'svelte/reactivity';
import { page } from '$app/state';
import { afterEach, expect, it, vi } from 'vitest';
import { createAddressSearch } from './address-search.svelte.ts';
import { addressList, setAddress } from './address.ts';

// oxlint-disable-next-line anti-slop/no-module-mocking
vi.mock('$app/state', async () => {
	const { SvelteURL } = await import('svelte/reactivity');
	return { page: { url: new SvelteURL('https://app.example/connections') } };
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

afterEach(() => vi.useRealTimers());

it('keeps every change made before the app has arrived at the first', async () => {
	address().search = '?view=table&status=draft,failed&tags=a';
	expect(addressList('status')).toEqual(['draft', 'failed']);
	await Promise.all([
		setAddress({ status: [] }),
		setAddress({ tags: '' }),
		setAddress({ platform: ['x', 'bluesky'] })
	]);
	expect(address().search).toBe('?view=table&platform=x%2Cbluesky');
	// The next change starts from where the app is now.
	address().search = '?view=grid';
	await setAddress({ q: 'sale' });
	expect(address().search).toBe('?view=grid&q=sale');
});

it('writes the words once typing pauses, and follows a link that brings others', async () => {
	vi.useFakeTimers();
	address().search = '?q=old';
	let search: ReturnType<typeof createAddressSearch> | undefined;
	const leave = $effect.root(() => {
		search = createAddressSearch();
	});
	flushSync();
	if (!search) throw new Error('Expected the search');
	expect(search.words).toBe('old');

	search.words = 'sal';
	flushSync();
	await vi.advanceTimersByTimeAsync(200);
	search.words = 'sale';
	flushSync();
	expect(address().search).toBe('?q=old');
	await vi.advanceTimersByTimeAsync(400);
	flushSync();
	expect(address().search).toBe('?q=sale');
	expect(search.words).toBe('sale');

	address().search = '';
	flushSync();
	expect(search.words).toBe('');
	await vi.advanceTimersByTimeAsync(1000);
	expect(address().search).toBe('');
	leave();
});
