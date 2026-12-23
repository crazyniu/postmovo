import { browser } from '$app/env';
import { readLocalStorage, writeLocalStorage } from '#lib/safe-storage.ts';

export type PublicationView = 'list' | 'grid' | 'calendar';
const storageKey = 'openpost-publication-view';

function savedView(): PublicationView {
	if (!browser) return 'list';
	const value = readLocalStorage(storageKey);
	return value === 'calendar' || value === 'grid' ? value : 'list';
}

class PublicationViewPreference {
	current = $state<PublicationView>(savedView());
	get href() {
		if (this.current === 'calendar') return '/calendar';
		return this.current === 'grid' ? '/publications?view=grid' : '/publications';
	}
	remember(view: PublicationView) {
		this.current = view;
		writeLocalStorage(storageKey, view);
	}
}

export const publicationView = new PublicationViewPreference();
