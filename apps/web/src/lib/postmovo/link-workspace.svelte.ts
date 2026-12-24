// PostMovo fork: a link in a mail or a notice names the workspace it is about,
// as `?workspace_id=`. The page it opens goes there first.
import { untrack } from 'svelte';
import { page } from '$app/state';
import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';

/** Switches to the link's workspace once. Call it while a component is set up. */
export function followLinkWorkspace() {
	const wanted = $derived(page.url.searchParams.get('workspace_id') ?? '');
	const arrived = $derived(!wanted || workspaceCtx.currentWorkspace?.id === wanted);
	let followed = $state('');
	$effect(() => {
		const { href } = page.url;
		const { workspaces, loading } = workspaceCtx;
		if (!wanted || followed === href || loading || workspaces.length === 0) return;
		untrack(() => {
			followed = href;
			const target = workspaces.find(({ id }) => id === wanted);
			if (target && !arrived) void workspaceCtx.setWorkspace(target, () => page.url.href === href);
		});
	});
	return {
		/** The app stands in the workspace the link names, or the link names none. */
		get arrived(): boolean {
			return arrived;
		},
		/** The switch is still to come. False also when the person has no such workspace. */
		get pending(): boolean {
			return !arrived && followed !== page.url.href;
		}
	};
}
