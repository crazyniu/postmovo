import { page } from '$app/state';
import english, { type Messages } from './messages/en/index';
import { defaultLocale, localePath, siteLocale } from './locales';

export type { Messages };
export { fill, named } from './fill';

/** The current page's language code. Read it inside markup or `$derived`. */
export const currentLocale = (): string => page.data.locale ?? defaultLocale;

/** The current page's texts. Read it inside markup or `$derived` so it follows navigation. */
export const messages = (): Messages => page.data.messages ?? english;

/** A site path in the current language; untranslated pages keep their English path. */
export const localize = (path: string): string => localePath(currentLocale(), path);

/**
 * Names joined the way the current language writes a list: "A, B and C", or "A, B or C" with
 * `disjunction`. English follows the site's own style, which has no comma before "and".
 */
export function listNames(
	names: readonly string[],
	type: 'conjunction' | 'disjunction' = 'conjunction'
): string {
	const code = currentLocale();
	const lang = code === defaultLocale ? 'en-GB' : siteLocale(code).lang;
	return new Intl.ListFormat(lang, { style: 'long', type }).format(names);
}
