import { postmovoChannels, postmovoFeatures } from '@openpost/social-images/postmovo-site';

// Languages of the public site. English has no URL prefix; every other language lives under
// `/<code>`. A page exists in other languages only when its path is in `localizedPaths`;
// links to any other page lead to the English one.
export interface SiteLocale {
	/** URL segment, and the folder name under `messages/`. */
	code: string;
	/** BCP 47 tag for `<html lang>` and `hreflang`. */
	lang: string;
	/** Open Graph locale. */
	og: string;
	/** The language's own name, shown in the language menu. */
	name: string;
}

export const defaultLocale = 'en';

export const siteLocales: readonly SiteLocale[] = [
	{ code: 'en', lang: 'en', og: 'en_US', name: 'English' },
	{ code: 'zh-tw', lang: 'zh-Hant', og: 'zh_TW', name: '繁體中文' },
	{ code: 'zh-cn', lang: 'zh-Hans', og: 'zh_CN', name: '简体中文' },
	{ code: 'ja', lang: 'ja', og: 'ja_JP', name: '日本語' },
	{ code: 'ko', lang: 'ko', og: 'ko_KR', name: '한국어' },
	{ code: 'es', lang: 'es', og: 'es_ES', name: 'Español' },
	{ code: 'pt-br', lang: 'pt-BR', og: 'pt_BR', name: 'Português (Brasil)' },
	{ code: 'de', lang: 'de', og: 'de_DE', name: 'Deutsch' },
	{ code: 'fr', lang: 'fr', og: 'fr_FR', name: 'Français' }
];

export const translatedLocales = siteLocales.filter((locale) => locale.code !== defaultLocale);

/** English paths that also exist under every language prefix. */
export const localizedPaths: ReadonlySet<string> = new Set([
	'/',
	'/pricing',
	'/features',
	'/channels',
	'/mcp',
	...postmovoChannels.map((channel) => `/channels/${channel.slug}`),
	...postmovoFeatures.map((feature) => `/features/${feature.slug}`)
]);

export const isLocaleCode = (value: string) =>
	translatedLocales.some((locale) => locale.code === value);

export const siteLocale = (code: string | undefined): SiteLocale =>
	siteLocales.find((locale) => locale.code === code) ?? siteLocales[0];

/** The path of an English page in a language, or the English path when it is not translated. */
export function localePath(code: string, path: string): string {
	if (code === defaultLocale || !localizedPaths.has(path)) return path;
	return path === '/' ? `/${code}` : `/${code}${path}`;
}

/** A URL path taken apart: its language and the English path it translates. */
export interface LocalePath {
	locale: SiteLocale;
	path: string;
}

/** Splits `/ja/pricing` into the language and the English path it translates. */
export function splitLocalePath(pathname: string): LocalePath {
	const trimmed = pathname.length > 1 ? pathname.replace(/\/+$/u, '') : pathname;
	const [, first = '', ...rest] = trimmed.split('/');
	if (!isLocaleCode(first)) return { locale: siteLocales[0], path: trimmed };
	return { locale: siteLocale(first), path: rest.length > 0 ? `/${rest.join('/')}` : '/' };
}

/** Every localized URL path of the site, for prerendering, the sitemap and the public path list. */
export const localizedRoutes: readonly { locale: SiteLocale; path: string; english: string }[] =
	translatedLocales.flatMap((locale) =>
		[...localizedPaths].map((english) => ({
			locale,
			path: localePath(locale.code, english),
			english
		}))
	);
