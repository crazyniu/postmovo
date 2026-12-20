import { describe, expect, test } from 'vitest';
import { marketingRouteManifest } from '@openpost/social-images';
import { GET } from '../../sitemap.xml/+server';
import { indexablePaths, publicPaths } from '../site';
import { structuredDataForPage } from '../structured-data';
import { alternatesFor, pageHead, pageMeta } from './head';
import {
	isLocaleCode,
	localePath,
	localizedPaths,
	localizedRoutes,
	siteLocales,
	splitLocalePath,
	translatedLocales
} from './locales';
import en from './messages/en/index';

// Messages are text, lists of text and named groups of them.
type Texts = string | readonly Texts[] | { readonly [key: string]: Texts };
// The same tree with every text replaced by the names of its placeholders.
type PlaceholderTree =
	| readonly string[]
	| readonly PlaceholderTree[]
	| { readonly [key: string]: PlaceholderTree };

const languages = import.meta.glob<{ default: Texts }>('./messages/*/index.ts', { eager: true });

const entry = (path: string) => {
	const found = marketingRouteManifest.find((route) => route.path === path);
	if (!found) throw new Error(`No route for ${path}`);
	return found;
};

describe('language paths', () => {
	test('English has no prefix and other languages prefix only the translated pages', () => {
		expect(localePath('en', '/pricing')).toBe('/pricing');
		expect(localePath('ja', '/')).toBe('/ja');
		expect(localePath('zh-tw', '/pricing')).toBe('/zh-tw/pricing');
		expect(localePath('ja', '/blog')).toBe('/blog');
	});

	test('a URL splits into its language and the English path it translates', () => {
		expect(splitLocalePath('/')).toMatchObject({ locale: { code: 'en' }, path: '/' });
		expect(splitLocalePath('/pricing')).toMatchObject({ locale: { code: 'en' }, path: '/pricing' });
		expect(splitLocalePath('/ja')).toMatchObject({ locale: { code: 'ja' }, path: '/' });
		expect(splitLocalePath('/ja/')).toMatchObject({ locale: { code: 'ja' }, path: '/' });
		expect(splitLocalePath('/pt-br/pricing')).toMatchObject({
			locale: { code: 'pt-br', lang: 'pt-BR' },
			path: '/pricing'
		});
		// English is never a prefix, and an unknown first segment is an ordinary page.
		expect(splitLocalePath('/en/pricing').path).toBe('/en/pricing');
		expect(isLocaleCode('en')).toBe(false);
		expect(isLocaleCode('blog')).toBe(false);
	});

	test('every translated page is public, indexable and round-trips through its URL', () => {
		expect(localizedRoutes).toHaveLength(translatedLocales.length * localizedPaths.size);
		for (const route of localizedRoutes) {
			expect(publicPaths.has(route.path)).toBe(true);
			expect(indexablePaths.has(route.path)).toBe(true);
			expect(splitLocalePath(route.path)).toEqual({ locale: route.locale, path: route.english });
		}
	});
});

describe('document head', () => {
	test('a translated page has its own URL and title and names every language', () => {
		const head = pageHead('/ja/pricing', en);
		expect(head).toMatchObject({ translated: true, path: '/pricing', locale: { og: 'ja_JP' } });
		expect(head.social.canonical).toBe('https://postmovo.com/ja/pricing');
		expect(head.social.path).toBe('/pricing');
		expect(head.social.imageUrl).toBe(entry('/pricing').imageUrl);
		expect(head.socialTitle).toBe(head.social.title);
		expect(head.alternates).toHaveLength(siteLocales.length + 1);
		expect(head.alternates).toContainEqual({
			hreflang: 'zh-Hant',
			href: 'https://postmovo.com/zh-tw/pricing'
		});
		expect(head.alternates.at(-1)).toEqual({
			hreflang: 'x-default',
			href: 'https://postmovo.com/pricing'
		});
	});

	test('the English page keeps the manifest entry and names the same languages', () => {
		const head = pageHead('/', en);
		expect(head.translated).toBe(false);
		expect(head.social).toBe(entry('/'));
		expect(head.alternates).toEqual(pageHead('/ko', en).alternates);
		expect(head.alternates).toContainEqual({ hreflang: 'en', href: 'https://postmovo.com' });
		expect(head.alternates).toContainEqual({ hreflang: 'ko', href: 'https://postmovo.com/ko' });
	});

	test('a page in English only names no other language', () => {
		expect(pageHead('/blog', en).alternates).toEqual([]);
		expect(alternatesFor('/contact')).toEqual([]);
	});

	// The English pages take their head from the route manifest, which also feeds the social
	// cards and llms.txt. The messages are what translators start from, so the two must agree.
	test('the English texts say what the route manifest says, with no placeholder left', () => {
		for (const path of localizedPaths) {
			const meta = pageMeta(path, en);
			expect(meta).toEqual({ title: entry(path).title, description: entry(path).description });
			expect(`${meta.title} ${meta.description}`).not.toMatch(/[{}]/u);
		}
	});

	test('structured data of a translated page says its language and URL', () => {
		const head = pageHead('/ja/pricing', en);
		const graph = structuredDataForPage(head.social, head.locale.lang)['@graph'];
		const webpage = graph.find((node) => node['@id'] === `${head.social.canonical}#webpage`);
		expect(webpage).toMatchObject({
			url: 'https://postmovo.com/ja/pricing',
			name: head.social.title,
			inLanguage: 'ja'
		});
		const english = structuredDataForPage(entry('/pricing'))['@graph'];
		expect(
			english.find((node) => node['@id'] === 'https://postmovo.com/pricing#webpage')
		).toMatchObject({ inLanguage: 'en' });
	});
});

describe('sitemap', () => {
	test('lists every language of a translated page, each with all the alternates', async () => {
		// SAFETY: the sitemap is built from the route manifest alone and reads nothing from its event.
		const xml = await (await GET({} as never)).text();
		const urls = xml.split('<url>').slice(1);
		const block = (loc: string) => urls.find((url) => url.includes(`<loc>${loc}</loc>`));
		for (const loc of [
			'https://postmovo.com/',
			'https://postmovo.com/pricing',
			'https://postmovo.com/ja',
			'https://postmovo.com/zh-cn/pricing'
		]) {
			expect(block(loc), loc).toBeDefined();
			expect(block(loc)?.match(/<xhtml:link /gu)).toHaveLength(siteLocales.length + 1);
		}
		expect(block('https://postmovo.com/ja')).toContain(
			'<xhtml:link rel="alternate" hreflang="x-default" href="https://postmovo.com" />'
		);
		expect(block('https://postmovo.com/blog')).not.toContain('xhtml:link');
		expect(urls).toHaveLength(
			marketingRouteManifest.filter((route) => indexablePaths.has(route.path)).length +
				localizedRoutes.length
		);
	});
});

// What a translator may change is the text. The keys, the list lengths and the `{placeholders}`
// of every string have to stay the same as in English, or a page loses a number or a section.
describe('translations', () => {
	const placeholders = (text: string): readonly string[] =>
		[...text.matchAll(/\{(\w+)\}/gu)].map((match) => match[1] ?? '').sort();
	const placeholderTree = (value: Texts): PlaceholderTree => {
		if (Array.isArray(value)) return value.map(placeholderTree);
		if (value instanceof Object) {
			return Object.fromEntries(
				Object.entries(value).map(([key, item]) => [key, placeholderTree(item)])
			);
		}
		return placeholders(value);
	};

	test('messages are plain data, never code: they survive being written as JSON', () => {
		expect(JSON.parse(JSON.stringify(en))).toEqual(en);
	});

	test('every language has the keys and placeholders of English', () => {
		const codes = Object.keys(languages).map((file) => file.split('/')[2]);
		expect(codes).toContain('en');
		for (const [file, module] of Object.entries(languages)) {
			const code = file.split('/')[2] ?? '';
			expect(code === 'en' || isLocaleCode(code), `${code} is a language of the site`).toBe(true);
			expect(placeholderTree(module.default), code).toEqual(placeholderTree(en));
		}
	});
});
