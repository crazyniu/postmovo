import { loadChannelTexts } from '../../_postmovo/i18n/load-pages';
import { translatedLocales } from '../../_postmovo/i18n/locales';
import type { PageLoad } from './$types';

export const prerender = true;

export const entries = () => translatedLocales.map((locale) => ({ lang: locale.code }));

export const load: PageLoad = async ({ params }) => ({
	texts: (await loadChannelTexts(params.lang)).index
});
