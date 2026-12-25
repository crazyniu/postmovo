import { flushSync } from 'svelte';
import { page } from '$app/state';
import { SvelteURL } from 'svelte/reactivity';
import { afterEach, beforeEach, expect, it, vi } from 'vitest';
import type { Workspace } from '#lib/api/client.ts';
import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
import { followLinkWorkspace } from './link-workspace.svelte.ts';

// oxlint-disable-next-line anti-slop/no-module-mocking
vi.mock('$app/state', async () => {
	const { SvelteURL } = await import('svelte/reactivity');
	return { page: { url: new SvelteURL('https://app.example/community?workspace_id=b') } };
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
const linkTo = (id: string) => address().searchParams.set('workspace_id', id);

// SAFETY: following a link reads the id alone.
const workspace = (id: string) => ({ id }) as Workspace;

function buildPage() {
	let link!: ReturnType<typeof followLinkWorkspace>;
	const leave = $effect.root(() => {
		link = followLinkWorkspace();
	});
	flushSync();
	return { link, leave };
}

beforeEach(() => {
	address().search = '?status=open&workspace_id=b';
});

afterEach(() => {
	workspaceCtx.currentWorkspace = null;
	workspaceCtx.workspaces = [];
	vi.restoreAllMocks();
});

it('waits until the workspace of the link is open, so no page acts on the one before', async () => {
	workspaceCtx.workspaces = [workspace('a'), workspace('b')];
	workspaceCtx.currentWorkspace = workspace('a');
	let finish!: () => void;
	const switched = vi.spyOn(workspaceCtx, 'setWorkspace').mockImplementation(async (target) => {
		await new Promise<void>((done) => (finish = done));
		workspaceCtx.currentWorkspace = target;
		return true;
	});
	const { link, leave } = buildPage();
	expect(switched).toHaveBeenCalledOnce();
	expect(link.pending).toBe(true);
	finish();
	await vi.waitFor(() => expect(link.pending).toBe(false));
	expect(link.arrived).toBe(true);
	await vi.waitFor(() => expect(page.url.search).toBe('?status=open'));
	leave();
});

it('lets go of the workspace once it is open, although changing it builds the page again', async () => {
	workspaceCtx.workspaces = [workspace('a'), workspace('b')];
	workspaceCtx.currentWorkspace = workspace('a');
	const switched = vi.spyOn(workspaceCtx, 'setWorkspace').mockImplementation(async (target) => {
		workspaceCtx.currentWorkspace = target;
		return true;
	});
	buildPage().leave();
	expect(workspaceCtx.currentWorkspace?.id).toBe('b');

	// Somebody goes on to the other workspace: it stays open, on this page too.
	workspaceCtx.currentWorkspace = workspace('a');
	buildPage().leave();
	await vi.waitFor(() => expect(page.url.search).toBe('?status=open'));
	const { link, leave } = buildPage();
	expect(switched).toHaveBeenCalledOnce();
	expect(workspaceCtx.currentWorkspace?.id).toBe('a');
	expect(link.pending).toBe(false);

	// The same link is followed again each time it is opened.
	for (const times of [2, 3]) {
		linkTo('b');
		flushSync();
		expect(switched).toHaveBeenCalledTimes(times);
		await vi.waitFor(() => expect(page.url.search).toBe('?status=open'));
		workspaceCtx.currentWorkspace = workspace('a');
		flushSync();
	}
	leave();
});

it('keeps naming a workspace this person is not in, so nothing acts on another one', () => {
	workspaceCtx.workspaces = [workspace('a')];
	workspaceCtx.currentWorkspace = workspace('a');
	const { link, leave } = buildPage();
	expect(link.arrived).toBe(false);
	expect(link.pending).toBe(false);
	expect(page.url.searchParams.get('workspace_id')).toBe('b');
	leave();
});

it('does not return a settled later link to pending when an earlier switch finishes', async () => {
	workspaceCtx.workspaces = [workspace('a'), workspace('b')];
	workspaceCtx.currentWorkspace = workspace('a');
	let finish!: (result: boolean) => void;
	const switched = vi
		.spyOn(workspaceCtx, 'setWorkspace')
		.mockImplementation(async () => new Promise<boolean>((done) => (finish = done)));
	let link!: ReturnType<typeof followLinkWorkspace>;
	const stop = $effect.root(() => {
		link = followLinkWorkspace();
	});
	try {
		flushSync();
		expect(switched).toHaveBeenCalledOnce();
		expect(link.pending).toBe(true);
		linkTo('unavailable');
		flushSync();
		expect(link.pending).toBe(false);
		finish(false);
		await Promise.resolve();
		await Promise.resolve();
		await Promise.resolve();
		flushSync();
		expect(link.pending).toBe(false);
	} finally {
		stop();
	}
});

it('does not settle a second visit to the same target with the first visit’s response', async () => {
	workspaceCtx.workspaces = [workspace('a'), workspace('b')];
	workspaceCtx.currentWorkspace = workspace('a');
	const requests: { current: () => boolean; finish: (result: boolean) => void }[] = [];
	const switched = vi
		.spyOn(workspaceCtx, 'setWorkspace')
		.mockImplementation(
			async (_target, current = () => true) =>
				new Promise<boolean>((finish) => requests.push({ current, finish }))
		);
	let link!: ReturnType<typeof followLinkWorkspace>;
	const stop = $effect.root(() => {
		link = followLinkWorkspace();
	});
	try {
		flushSync();
		expect(requests).toHaveLength(1);
		linkTo('unavailable');
		flushSync();
		expect(link.pending).toBe(false);
		linkTo('b');
		flushSync();
		expect(requests).toHaveLength(2);
		expect(link.pending).toBe(true);
		expect(requests[0].current()).toBe(false);
		expect(requests[1].current()).toBe(true);
		requests[0].finish(false);
		await Promise.resolve();
		await Promise.resolve();
		await Promise.resolve();
		flushSync();
		expect(link.pending).toBe(true);
		requests[1].finish(false);
		await vi.waitFor(() => expect(link.pending).toBe(false));
		expect(switched).toHaveBeenCalledTimes(2);
	} finally {
		stop();
	}
});
