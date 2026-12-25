import { flushSync } from 'svelte';
import { page } from '$app/state';
import { SvelteURL } from 'svelte/reactivity';
import { afterEach, expect, it, vi } from 'vitest';
import type { Workspace } from '#lib/api/client.ts';
import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
import { followLinkWorkspace } from './link-workspace.svelte.ts';

// oxlint-disable-next-line anti-slop/no-module-mocking
vi.mock('$app/state', async () => {
	const { SvelteURL } = await import('svelte/reactivity');
	return { page: { url: new SvelteURL('https://app.example/community?workspace_id=b') } };
});

function linkTo(id: string) {
	if (!(page.url instanceof SvelteURL)) throw new Error('Expected the reactive fixture URL');
	const url: SvelteURL = page.url;
	url.searchParams.set('workspace_id', id);
}

// SAFETY: following a link reads the id alone.
const workspace = (id: string) => ({ id }) as Workspace;

afterEach(() => {
	linkTo('b');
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
	let link!: ReturnType<typeof followLinkWorkspace>;
	const stop = $effect.root(() => {
		link = followLinkWorkspace();
	});
	flushSync();
	expect(switched).toHaveBeenCalledOnce();
	expect(link.pending).toBe(true);
	finish();
	await vi.waitFor(() => expect(link.pending).toBe(false));
	expect(link.arrived).toBe(true);

	// Going on to another workspace is not undone.
	workspaceCtx.currentWorkspace = workspace('a');
	workspaceCtx.workspaces = [workspace('a'), workspace('b')];
	flushSync();
	expect(switched).toHaveBeenCalledOnce();
	expect(link.pending).toBe(false);
	stop();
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
