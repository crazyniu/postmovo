import type { Handle } from '@sveltejs/kit/hooks';
import { defaultLocale, localizedPaths, splitLocalePath } from './routes/_postmovo/i18n/locales';

const modulePreload = /<link href="[^"]+" rel="modulepreload">/g;

// Every page sets its text in DM Sans. Preloading the Latin file lets the first paint use it
// instead of swapping from the fallback once the stylesheet has been parsed.
const preload = ({ type, path }: { type: string; path: string }) =>
	type === 'js' || type === 'css' || (type === 'font' && path.includes('dm-sans-latin-wght-normal'));

// app.html says English; a translated page says its own language.
const htmlLang = '<html lang="en"';

export const handle: Handle = ({ event, resolve }) => {
	const { locale, path } = splitLocalePath(event.url.pathname);
	const translated = locale.code !== defaultLocale && localizedPaths.has(path);
	// The home page, in every language, drops its module preloads.
	if (!translated && path !== '/') return resolve(event, { preload });
	return resolve(event, {
		preload,
		transformPageChunk: ({ html }) => {
			const page = path === '/' ? html.replace(modulePreload, '') : html;
			return translated ? page.replace(htmlLang, `<html lang="${locale.lang}"`) : page;
		}
	});
};
