import { page } from '$app/state';
import english, { type Messages } from './messages/en/index';
import { defaultLocale, localePath } from './locales';

export type { Messages };
export { fill } from './fill';

/** The current page's language code. Read it inside markup or `$derived`. */
export const currentLocale = (): string => page.data.locale ?? defaultLocale;

/** The current page's texts. Read it inside markup or `$derived` so it follows navigation. */
export const messages = (): Messages => page.data.messages ?? english;

/** A site path in the current language; untranslated pages keep their English path. */
export const localize = (path: string): string => localePath(currentLocale(), path);
