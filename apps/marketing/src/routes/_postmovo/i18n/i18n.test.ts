import { describe, expect, test } from 'vitest';
import { marketingRouteManifest } from '@openpost/social-images';
import { postmovoTextWidth } from '@openpost/social-images/postmovo-site';
import { GET } from '../../sitemap.xml/+server';
import { agents, channelList, features, indexablePaths, publicPaths } from '../site';
import { structuredDataForPage } from '../structured-data';
import { alternatesFor, pageHead, pageMeta } from './head';
import { loadMessages } from './load';
import {
	isLocaleCode,
	localePath,
	localizedPaths,
	localizedRoutes,
	siteLocales,
	splitLocalePath,
	translatedLocales
} from './locales';
import enChannels from './messages/en/channels';
import enFeatures from './messages/en/features';
import en from './messages/en/index';
import enMcp from './messages/en/mcp';

// Messages are text, lists of text and named groups of them.
type Texts = string | readonly Texts[] | { readonly [key: string]: Texts };
// The same tree with every text replaced by the names of its placeholders.
type PlaceholderTree =
	| readonly string[]
	| readonly PlaceholderTree[]
	| { readonly [key: string]: PlaceholderTree };

const languages = import.meta.glob<{ default: Texts }>('./messages/*/index.ts', { eager: true });
// The feature and channel pages keep their texts in files of their own, loaded only by them.
const featureTexts = import.meta.glob<{ default: Texts }>('./messages/*/features.ts', {
	eager: true
});
const channelTexts = import.meta.glob<{ default: Texts }>('./messages/*/channels.ts', {
	eager: true
});

const mcpTexts = import.meta.glob<{ default: Texts }>('./messages/*/mcp.ts', { eager: true });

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
		expect(localePath('de', '/channels')).toBe('/de/channels');
		expect(localePath('de', '/channels/youtube')).toBe('/de/channels/youtube');
		expect(localePath('ko', '/features/publish')).toBe('/ko/features/publish');
		// A slug that is no channel or feature is not a translated page.
		expect(localePath('ko', '/features/unknown')).toBe('/features/unknown');
		expect(localePath('ko', '/agents/claude')).toBe('/agents/claude');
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
		expect(splitLocalePath('/zh-tw/channels/x')).toMatchObject({
			locale: { code: 'zh-tw' },
			path: '/channels/x'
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

	test('a search result shows every title and description whole, in every language', async () => {
		const tooLong: string[] = [];
		for (const { code } of siteLocales) {
			const texts = await loadMessages(code);
			for (const path of localizedPaths) {
				const { title, description } = pageMeta(path, texts);
				if (postmovoTextWidth(title) > 60) tooLong.push(`${code} ${path}: ${title}`);
				if (postmovoTextWidth(description) > 160) tooLong.push(`${code} ${path}: ${description}`);
			}
		}
		expect(tooLong).toEqual([]);
	});

	// The catalogue also feeds the menus' fallbacks, the social cards and llms.txt.
	test("the English feature names and channel formats are the catalogue's", () => {
		expect(Object.keys(en.pages.features)).toEqual(features.map((feature) => feature.slug));
		for (const feature of features) {
			expect(en.shell.nav.features).toMatchObject({
				[feature.slug]: { title: feature.name, text: feature.menu }
			});
		}
		expect(Object.keys(en.pages.formats)).toEqual(channelList.map((channel) => channel.slug));
		for (const channel of channelList) {
			expect(en.pages.formats).toMatchObject({
				[channel.slug]: { title: channel.formats, text: channel.formats.toLowerCase() }
			});
		}
		expect(Object.keys(enFeatures).filter((key) => key !== 'page')).toEqual(
			features.map((feature) => feature.slug)
		);
	});

	test('a translated channel page links its breadcrumb in its own language', () => {
		const head = pageHead('/ja/channels/youtube', en);
		expect(head.social.canonical).toBe('https://postmovo.com/ja/channels/youtube');
		const graph = structuredDataForPage(head.social, head.locale.lang, {
			code: head.locale.code,
			texts: en
		})['@graph'];
		const crumbs = graph.find((node) => node['@id'] === `${head.social.canonical}#breadcrumb`);
		expect(crumbs).toMatchObject({
			itemListElement: [
				{ name: 'Home', item: 'https://postmovo.com/ja' },
				{ name: 'Channels', item: 'https://postmovo.com/ja/channels' },
				{ name: 'YouTube', item: 'https://postmovo.com/ja/channels/youtube' }
			]
		});
		const english = structuredDataForPage(entry('/features/publish'))['@graph'];
		expect(
			english.find((node) => node['@id'] === 'https://postmovo.com/features/publish#breadcrumb')
		).toMatchObject({
			itemListElement: [
				{ name: 'Home', item: 'https://postmovo.com' },
				{ name: 'Features', item: 'https://postmovo.com/features' },
				{ name: 'Publish', item: 'https://postmovo.com/features/publish' }
			]
		});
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
			'https://postmovo.com',
			'https://postmovo.com/pricing',
			'https://postmovo.com/ja',
			'https://postmovo.com/zh-cn/pricing',
			'https://postmovo.com/channels/youtube',
			'https://postmovo.com/fr/channels',
			'https://postmovo.com/zh-tw/mcp',
			'https://postmovo.com/ko/features/insights'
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
		for (const texts of [en, enFeatures, enChannels, enMcp]) {
			expect(JSON.parse(JSON.stringify(texts))).toEqual(texts);
		}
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

	// A language without these files would show those pages in English.
	test('every language has the feature, channel and MCP pages, with the keys of English', () => {
		const codes = Object.keys(languages).map((file) => file.split('/')[2]);
		for (const [files, english] of [
			[featureTexts, enFeatures],
			[channelTexts, enChannels],
			[mcpTexts, enMcp]
		] as const) {
			expect(Object.keys(files).map((file) => file.split('/')[2])).toEqual(codes);
			for (const [file, module] of Object.entries(files)) {
				expect(placeholderTree(module.default), file).toEqual(placeholderTree(english));
			}
		}
	});

	test("the MCP page's English client texts are the catalogue's", () => {
		expect(enMcp.clients.surfaces).toEqual(
			Object.fromEntries(agents.map((agent) => [agent.slug, agent.surface]))
		);
		for (const [slug, tagline] of Object.entries(enMcp.connect.taglines)) {
			expect(agents.find((agent) => agent.slug === slug)?.tagline).toBe(tagline);
		}
	});

	test('every channel page has facts of its own', () => {
		const slugs = channelList.map((channel) => channel.slug).sort();
		expect(Object.keys(enChannels.page.networks).sort()).toEqual(slugs);
	});
});
