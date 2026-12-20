import { defineParams } from '@sveltejs/kit/params';
// The build loads this file on its own, outside the bundler, so the import names its file in full.
import { isLocaleCode } from './routes/_postmovo/i18n/locales.ts';

// A URL's first segment names a language only when the site is translated into it.
export const params = defineParams({
	locale: (value) => (isLocaleCode(value) ? value : undefined)
});
