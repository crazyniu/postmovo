// PostMovo fork: when a phone sees the app's page instead of the web. Someone who chose the browser
// is left alone for a week.
import { createContext } from 'svelte';
import { needsBrowser, type Phone } from './phone.ts';
import type { StoreLinks } from './store-links.ts';

const storageKey = 'postmovo:browser-on-phone';
const quietTime = 7 * 24 * 60 * 60 * 1000;

export class AppOffer {
	#declined = $state(false);
	readonly #installable: boolean;

	constructor(
		readonly phone: Phone | null,
		links: StoreLinks
	) {
		this.#installable = phone !== null && links[phone] !== '';
		try {
			const since = Date.now() - Number(localStorage.getItem(storageKey));
			this.#declined = since >= 0 && since < quietTime;
		} catch {
			// Without storage the page only comes back with the next visit.
		}
	}

	/** Whether the app's page stands in front of this address. */
	covers(address: Parameters<typeof needsBrowser>[0]): boolean {
		return this.#installable && !this.#declined && !needsBrowser(address);
	}

	/** Stays in the browser. */
	decline = () => {
		this.#declined = true;
		try {
			localStorage.setItem(storageKey, String(Date.now()));
		} catch {
			// See above.
		}
	};
}

export const [useAppOffer, setAppOffer] = createContext<AppOffer>();
