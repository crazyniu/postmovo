import { translatedLocales } from '../../_postmovo/i18n/locales';

export const prerender = true;

export const entries = () => translatedLocales.map((locale) => ({ lang: locale.code }));
