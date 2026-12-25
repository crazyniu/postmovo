import { flushSync } from 'svelte';
import { afterEach, beforeEach, expect, it, vi } from 'vitest';
import type { Workspace } from '#lib/api/client.ts';
import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
import { followLinkWorkspace } from './link-workspace.svelte.ts';

const route = vi.hoisted(() => ({ url: new URL('https://app.example/community') }));
// oxlint-disable-next-line anti-slop/no-module-mocking
vi.mock('$app/state', () => ({ page: route }));
// oxlint-disable-next-line anti-slop/no-module-mocking
vi.mock('$app/navigation', () => ({
	goto: async (url: URL) => {
		await Promise.resolve();
		route.url = url;
	}
}));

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
	route.url = new URL('https://app.example/community?status=open&workspace_id=b');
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
	await vi.waitFor(() => expect(route.url.search).toBe('?status=open'));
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
	await vi.waitFor(() => expect(route.url.search).toBe('?status=open'));
	const { link, leave } = buildPage();
	expect(switched).toHaveBeenCalledOnce();
	expect(workspaceCtx.currentWorkspace?.id).toBe('a');
	expect(link.pending).toBe(false);
	leave();
});

it('keeps naming a workspace this person is not in, so nothing acts on another one', () => {
	workspaceCtx.workspaces = [workspace('a')];
	workspaceCtx.currentWorkspace = workspace('a');
	const { link, leave } = buildPage();
	expect(link.arrived).toBe(false);
	expect(link.pending).toBe(false);
	expect(route.url.searchParams.get('workspace_id')).toBe('b');
	leave();
});
