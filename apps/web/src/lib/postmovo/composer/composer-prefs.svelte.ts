// PostMovo fork: the composer's "Create another" choice, kept per browser.
const storageKey = 'postmovo.composer.create-another';

function readCreateAnother() {
	try {
		return globalThis.localStorage?.getItem(storageKey) === '1';
	} catch {
		return false;
	}
}

let createAnother = $state(readCreateAnother());

export const composerPrefs = {
	get createAnother() {
		return createAnother;
	},
	set createAnother(value: boolean) {
		createAnother = value;
		try {
			globalThis.localStorage?.setItem(storageKey, value ? '1' : '0');
		} catch {
			// Private browsing can refuse storage; the choice then lasts for this page.
		}
	}
};
