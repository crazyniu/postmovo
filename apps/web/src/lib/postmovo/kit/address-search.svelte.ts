// The search of a list: it filters as the words are typed, and the address
// keeps them once typing pauses.
import { page } from '$app/state';
import { setAddress } from './address.ts';

/** Call it while the page is set up. */
export function createAddressSearch() {
	const kept = $derived(page.url.searchParams.get('q') ?? '');
	let words = $state(page.url.searchParams.get('q') ?? '');
	let seen = page.url.searchParams.get('q') ?? '';
	let sent: string | undefined;
	$effect(() => {
		if (kept !== seen) {
			seen = kept;
			// A link, a saved view or Back brought other words.
			if (kept !== sent) {
				sent = undefined;
				words = kept;
				return;
			}
		}
		const typed = words.trim();
		if (typed === kept) return;
		const pause = setTimeout(() => {
			sent = typed;
			void setAddress({ q: typed });
		}, 400);
		return () => clearTimeout(pause);
	});
	return {
		get words() {
			return words;
		},
		set words(value: string) {
			words = value;
		}
	};
}
