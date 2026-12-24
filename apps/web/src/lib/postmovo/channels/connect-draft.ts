// PostMovo fork: a network's own sign-in leaves the app. The draft it was
// opened from waits here, in this tab, until the new channel comes back.
import {
	readSessionStorage,
	removeSessionStorage,
	writeSessionStorage
} from '#lib/safe-storage.ts';

const storageKey = 'postmovo.connect-draft';

/** Every departure decides anew, so an old draft never opens for another sign-in. */
export function rememberConnectDraft(publicationId: string): void {
	if (publicationId) writeSessionStorage(storageKey, publicationId);
	else removeSessionStorage(storageKey);
}

export function takeConnectDraft(): string {
	const publicationId = readSessionStorage(storageKey) ?? '';
	removeSessionStorage(storageKey);
	return publicationId;
}
