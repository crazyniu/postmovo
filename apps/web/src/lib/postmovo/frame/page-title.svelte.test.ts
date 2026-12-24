import { flushSync } from 'svelte';
import { afterEach, expect, it } from 'vitest';
import { pageTitle } from './page-title.svelte.ts';

let stop = () => {};
afterEach(() => stop());

function register(title: string) {
	const owner = Symbol(title);
	pageTitle.set(owner, title);
	return () => pageTitle.clear(owner);
}

it('keeps the name of the page that comes when the page that goes is cleared after it', () => {
	let arrived = $state(false);
	stop = $effect.root(() => {
		$effect.pre(() => (arrived ? register('Queues') : undefined));
		$effect.pre(() => (arrived ? undefined : register('All posts')));
	});
	flushSync();
	expect(pageTitle.current).toBe('All posts');
	arrived = true;
	flushSync();
	expect(pageTitle.current).toBe('Queues');
});
