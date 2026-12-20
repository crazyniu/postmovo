import { loadMessages } from './_postmovo/i18n/load';
import { siteLocale } from './_postmovo/i18n/locales';
import type { LayoutLoad } from './$types';

export const prerender = true;

// Every page gets its language and texts here: English unless the URL starts with a language.
export const load: LayoutLoad = async ({ params }) => {
	const locale = siteLocale(params.lang);
	return { locale: locale.code, messages: await loadMessages(locale.code) };
};
