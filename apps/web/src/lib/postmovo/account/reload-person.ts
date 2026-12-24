import { get } from 'svelte/store';
import { auth } from '#lib/stores/auth.ts';
import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
import type { SamePerson } from './security.svelte.ts';

/** Reads the signed-in person again after a change to how they sign in. */
export async function reloadPerson(samePerson: SamePerson) {
	const projection = auth.captureUserProjection(get(auth).user?.id ?? '');
	if (!projection) return;
	try {
		const bootstrap = await workspaceCtx.loadWorkspaces(workspaceCtx.currentWorkspace?.id, {
			selectionIsCurrent: samePerson
		});
		if (samePerson()) auth.projectBootstrap(bootstrap, projection);
	} catch {
		// The change itself is done; the next page reads the rest again.
	}
}
