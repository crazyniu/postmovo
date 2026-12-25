import { afterEach, expect, it, vi } from 'vitest';
import type { Workspace } from '#lib/api/client.ts';
import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
import { UnsavedChangesContext } from '#lib/unsaved-changes.svelte.ts';
import { createAppCommandProvider } from './app-commands.ts';

// SAFETY: the palette reads the names and rights alone.
const workspace = (id: string) => ({ id, name: id, can_edit: true }) as Workspace;

afterEach(() => {
	workspaceCtx.currentWorkspace = null;
	workspaceCtx.workspaces = [];
	vi.restoreAllMocks();
});

it('stays in the workspace when somebody keeps their unsaved changes', async () => {
	workspaceCtx.workspaces = [workspace('a'), workspace('b')];
	workspaceCtx.currentWorkspace = workspace('a');
	const switched = vi.spyOn(workspaceCtx, 'setWorkspace').mockResolvedValue(true);
	let discard = false;
	const unsavedChanges = new UnsavedChangesContext();
	vi.spyOn(unsavedChanges, 'confirmDiscard').mockImplementation(async () => discard);
	const other = () =>
		createAppCommandProvider({ unsavedChanges })()
			.flatMap(({ items }) => items)
			.find(({ id }) => id === 'workspace:switch:b')!;

	await other().run();
	expect(switched).not.toHaveBeenCalled();
	discard = true;
	await other().run();
	expect(switched).toHaveBeenCalledOnce();
});
