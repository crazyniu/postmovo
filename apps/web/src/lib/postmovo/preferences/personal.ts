// PostMovo fork: the personal preferences Buffer's Preferences page has and
// upstream does not: the time format and where the app opens.

export type TimeFormat = 'auto' | '12' | '24';
export type LandingPage = 'home' | 'publish' | 'compose';

export function parseTimeFormat(stored: string | null): TimeFormat {
	return stored === '12' || stored === '24' ? stored : 'auto';
}

export function parseLandingPage(stored: string | null): LandingPage {
	return stored === 'publish' || stored === 'compose' ? stored : 'home';
}

/**
 * A locale tag that formats times in the chosen clock: `en-US` becomes
 * `en-US-u-hc-h23` for 24-hour. A tag that already carries Unicode options
 * (`ar-u-nu-latn`) keeps them.
 */
export function timeLocaleTag(tag: string, format: TimeFormat): string {
	if (format === 'auto') return tag;
	const cycle = format === '24' ? 'h23' : 'h12';
	return tag.includes('-u-') ? `${tag}-hc-${cycle}` : `${tag}-u-hc-${cycle}`;
}

/** Where opening the app lands; the composer is opened by its own preference. */
export function landingPath(page: LandingPage): '/home' | '/calendar' {
	return page === 'publish' ? '/calendar' : '/home';
}
