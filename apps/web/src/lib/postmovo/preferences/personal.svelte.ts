// PostMovo fork: Buffer's time format and landing page, kept on this device
// like the other personal preferences.
import { browser } from '$app/env';
import { getLocaleTag } from '#lib/i18n.ts';
import { readLocalStorage, writeLocalStorage } from '#lib/safe-storage.ts';
import { sidebarPreferences } from '#lib/stores/sidebar-preferences.svelte.ts';
import {
	landingPath,
	parseLandingPage,
	parseTimeFormat,
	timeLocaleTag,
	type LandingPage,
	type TimeFormat
} from './personal.ts';

const timeFormatKey = 'postmovo.time-format';
const landingKey = 'postmovo.landing';

class PersonalPreferences {
	timeFormat = $state<TimeFormat>(
		parseTimeFormat(browser ? readLocalStorage(timeFormatKey) : null)
	);
	#landing = $state<LandingPage>(parseLandingPage(browser ? readLocalStorage(landingKey) : null));

	setTimeFormat(format: TimeFormat) {
		this.timeFormat = format;
		writeLocalStorage(timeFormatKey, format);
	}

	/** Upstream's "open on the composer" choice is one of the landing pages here. */
	get landing(): LandingPage {
		return sidebarPreferences.landing === 'compose' ? 'compose' : this.#landing;
	}

	setLanding(page: LandingPage) {
		sidebarPreferences.setLanding(page === 'compose' ? 'compose' : 'posts');
		if (page !== 'compose') {
			this.#landing = page;
			writeLocalStorage(landingKey, page);
		}
	}

	get landingPath() {
		return landingPath(this.#landing);
	}
}

export const personalPreferences = new PersonalPreferences();

/** The locale tag for formatting a time of day, in the person's clock. */
export function timeLocale(): string {
	return timeLocaleTag(getLocaleTag(), personalPreferences.timeFormat);
}
