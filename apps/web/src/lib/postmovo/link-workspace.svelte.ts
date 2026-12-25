// PostMovo fork: a link in a mail or a notice names the workspace it is about,
// as `?workspace_id=`. The page it opens goes there first.
import { untrack } from 'svelte';
import { page } from '$app/state';
import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';

/**
 * Switches to the link's workspace once. The address keeps naming it while its
 * filters change, so somebody who goes on to another workspace stays there.
 * Call it while a component is set up.
 */
export function followLinkWorkspace() {
	const wanted = $derived(page.url.searchParams.get('workspace_id') ?? '');
	const arrived = $derived(!wanted || workspaceCtx.currentWorkspace?.id === wanted);
	let followed = '';
	let generation = 0;
	let settled = $state('');
	$effect(() => {
		const { workspaces, loading } = workspaceCtx;
		if (followed === wanted || loading || workspaces.length === 0) return;
		followed = wanted;
		const request = ++generation;
		untrack(() => {
			const link = wanted;
			const target = workspaces.find(({ id }) => id === link);
			if (!target || arrived) settled = link;
			else {
				settled = '';
				const current = () => generation === request && wanted === link;
				void workspaceCtx.setWorkspace(target, current).finally(() => {
					if (current()) settled = link;
				});
			}
		});
	});
	return {
		/** The app stands in the workspace the link names, or the link names none. */
		get arrived(): boolean {
			return arrived;
		},
		/** The switch is not done yet. False also when the person has no such workspace. */
		get pending(): boolean {
			return !arrived && settled !== wanted;
		}
	};
}
