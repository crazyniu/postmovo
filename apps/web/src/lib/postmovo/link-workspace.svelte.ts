// PostMovo fork: a link in a mail or a notice names the workspace it is about,
// as `?workspace_id=`. The page it opens goes there first.
import { untrack } from 'svelte';
import { goto } from '$app/navigation';
import { page } from '$app/state';
import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';

// Changing the workspace builds the page again, so this outlives the page.
let clearing = '';

/** The workspace is open: the address stops naming it, so it holds nobody there. */
async function clearAddress(link: string) {
	if (clearing) return;
	clearing = link;
	// What a sign-in brought back is already out of the address bar, not of page.url.
	const url = new URL((page.shallow?.url ?? page.url).href);
	url.searchParams.delete('workspace_id');
	try {
		await goto(url, { replace: true, reset: false });
	} finally {
		clearing = '';
	}
}

/**
 * Switches to the link's workspace and then takes it out of the address:
 * somebody who goes on to another workspace stays there, also after a reload.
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
		if (!wanted) followed = '';
		if (!wanted || clearing === wanted || loading || workspaces.length === 0) return;
		if (arrived) {
			untrack(() => void clearAddress(wanted));
			return;
		}
		if (followed === wanted) return;
		followed = wanted;
		const request = ++generation;
		untrack(() => {
			const link = wanted;
			const target = workspaces.find(({ id }) => id === link);
			if (!target) {
				settled = link;
				return;
			}
			settled = '';
			const current = () =>
				generation === request && page.url.searchParams.get('workspace_id') === link;
			void workspaceCtx.setWorkspace(target, current).finally(() => {
				if (current()) settled = link;
			});
			// The switch may take this page away before the effect runs again.
			if (workspaceCtx.currentWorkspace?.id === link) void clearAddress(link);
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
