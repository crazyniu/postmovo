// Somebody may lose a workspace while its page is open. Once the server turns
// its requests down, the app reads the list of workspaces again, says what
// happened and moves on, instead of showing a page that fails.
import { get } from 'svelte/store';
import { OpenPostQueryError } from '@openpost/query-catalog';
import { m } from '#lib/paraglide/messages.js';
import { queryClient } from '#lib/query/client.ts';
import { auth } from '#lib/stores/auth.ts';
import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
import { showToast } from '#lib/toast.ts';
import { reloadPerson } from '../account/reload-person.ts';

/** A page with a right missing asks many things at once, and once is enough. */
const quiet = 30_000;

/** Watches until the returned function is called. */
export function watchWorkspaceAccess(): () => void {
	let askedAt = -quiet;
	let asked = '';

	async function check(id: string, name: string) {
		const person = get(auth).user?.id;
		await reloadPerson(() => get(auth).user?.id === person);
		if (get(auth).user?.id !== person) return;
		if (workspaceCtx.workspaces.some((workspace) => workspace.id === id)) return;
		showToast(m.postmovo_access_lost({ workspace: name }), 'error', {
			id: `access-lost-${id}`,
			duration: Infinity,
			closeButton: true
		});
	}

	return queryClient.getQueryCache().subscribe((event) => {
		if (event.type !== 'updated' || event.action.type !== 'error') return;
		const { error } = event.action;
		if (!(error instanceof OpenPostQueryError) || (error.status !== 403 && error.status !== 404))
			return;
		const workspace = workspaceCtx.currentWorkspace;
		if (!workspace || !event.query.queryKey.includes(workspace.id)) return;
		if (asked === workspace.id && performance.now() - askedAt < quiet) return;
		asked = workspace.id;
		askedAt = performance.now();
		void check(workspace.id, workspace.name);
	});
}
