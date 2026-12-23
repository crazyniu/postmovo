import { browser } from '$app/env';
import {
	readLocalStorage,
	readSessionStorage,
	removeSessionStorage,
	writeLocalStorage,
	writeSessionStorage
} from '#lib/safe-storage.ts';

export type LandingPreference = 'posts' | 'compose';

const landingStorageKey = 'openpost-landing';
const composerSessionKey = 'openpost-composer-open';

class SidebarPreferences {
	landing = $state<LandingPreference>(
		browser && readLocalStorage(landingStorageKey) === 'compose' ? 'compose' : 'posts'
	);
	#composerRequested = false;

	setLanding(landing: LandingPreference) {
		this.landing = landing;
		writeLocalStorage(landingStorageKey, landing);
	}

	requestComposer() {
		this.#composerRequested = true;
		writeSessionStorage(composerSessionKey, 'true');
	}

	/** `/` is both the app entry and the composer. Only entry follows the landing preference. */
	shouldOpenComposer(hasComposerParameters: boolean): boolean {
		if (hasComposerParameters || this.landing === 'compose' || this.#composerRequested) return true;
		return readSessionStorage(composerSessionKey) === 'true';
	}

	leaveComposer() {
		this.#composerRequested = false;
		removeSessionStorage(composerSessionKey);
	}
}

export const sidebarPreferences = new SidebarPreferences();
