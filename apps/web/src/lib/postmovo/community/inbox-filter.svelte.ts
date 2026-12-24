// What the Inbox lists and what is open in it. The address holds all of it, so
// a view can be saved, and a link opens one post's comments.
import { goto } from '$app/navigation';
import { page } from '$app/state';
import type { PostSort } from './community.ts';

export type Shown = '' | 'all' | 'answered';

export function createInboxFilter() {
	const params = $derived(page.url.searchParams);
	const shown = $derived.by((): Shown => {
		const value = params.get('show');
		return value === 'all' || value === 'answered' ? value : '';
	});
	function set(changes: Record<string, string>) {
		const url = new URL(page.url.href);
		for (const [key, value] of Object.entries(changes)) {
			if (value) url.searchParams.set(key, value);
			else url.searchParams.delete(key);
		}
		void goto(url, { replace: true, reset: false });
	}
	return {
		/** Unanswered ones unless asked otherwise. */
		get shown() {
			return shown;
		},
		get channel() {
			return params.get('channel') ?? '';
		},
		get sort(): PostSort {
			return params.get('sort') === 'unanswered' ? 'unanswered' : 'recent';
		},
		get active() {
			return shown !== '' || params.has('channel') || params.has('sort');
		},
		/** The open entry, and the post it is on when a link names it. */
		get open() {
			return params.get('post') ?? '';
		},
		get openPublication() {
			return params.get('publication') ?? '';
		},
		set,
		show: (key: string, publication = '') => set({ post: key, publication })
	};
}
