import { flushSync } from 'svelte';
import { afterEach, expect, it, vi } from 'vitest';
import type { Workspace } from '#lib/api/client.ts';
import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
import { followLinkWorkspace } from './link-workspace.svelte.ts';

const route = vi.hoisted(() => ({ url: new URL('https://app.example/community?workspace_id=b') }));
// oxlint-disable-next-line anti-slop/no-module-mocking
vi.mock('$app/state', () => ({ page: route }));

// SAFETY: following a link reads the id alone.
const workspace = (id: string) => ({ id }) as Workspace;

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
