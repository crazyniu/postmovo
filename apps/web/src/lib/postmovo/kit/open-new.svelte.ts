// `?new=1` opens the form for something new on the page it leads to, once: the
// search and other pages link to it.
import { untrack } from 'svelte';
import { goto } from '$app/navigation';
import { page } from '$app/state';

/** Call it while the page is set up; `ready` says when the form can open. */
export function openNewFromAddress(ready: () => boolean, open: () => void) {
	$effect(() => {
		const { searchParams } = page.url;
		// A link that names a workspace goes there first.
		if (searchParams.get('new') !== '1' || searchParams.has('workspace_id') || !ready()) return;
		untrack(() => {
			open();
			const url = new URL(page.url.href);
			url.searchParams.delete('new');
			void goto(url, { replace: true, reset: false });
		});
	});
}
