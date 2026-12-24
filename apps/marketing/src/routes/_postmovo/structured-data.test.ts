import { existsSync, readFileSync } from 'node:fs';
import { describe, expect, test } from 'vitest';
import { marketingRouteManifest } from '@openpost/social-images';
import { film } from './film';
import { pageHead } from './i18n/head';
import en from './i18n/messages/en/index';
import { freeChannels, planMonthly, volumeBands } from './pricing';
import { listPage } from './pages';
import {
	agents,
	channelList,
	features,
	indexablePaths,
	listedTopics,
	news,
	posts,
	topics
} from './site';
import { articleDates, structuredDataForPage } from './structured-data';

function graph(path: string) {
	const entry = marketingRouteManifest.find((route) => route.path === path);
	if (!entry) throw new Error(`No route for ${path}`);
	return structuredDataForPage(entry)['@graph'];
}
const types = (path: string) => graph(path).flatMap((node) => node['@type']);

describe('structured data', () => {
	test('a blog post is an article with its category, and a topic page is only a list', () => {
		const post = '/blog/schedule-youtube-shorts-with-claude';
		expect(graph(post).find((node) => node['@type'] === 'BlogPosting')).toMatchObject({
			articleSection: 'AI agents',
			keywords: 'AI agents, YouTube, Video, Claude'
		});
		expect(types(post)).toContain('BreadcrumbList');

		expect(types('/blog/topic/ai-agents')).toContain('ItemList');
		expect(types('/blog/topic/ai-agents')).not.toContain('BlogPosting');
	});

	test('the feature, channel, agent and news indexes list their pages in order', () => {
		const list = (path: string) => graph(path).find((node) => node['@type'] === 'ItemList');
		for (const [path, pages] of [
			['/features', features.map((feature) => `/features/${feature.slug}`)],
			['/channels', channelList.map((channel) => `/channels/${channel.slug}`)],
			['/agents', agents.map((agent) => `/agents/${agent.slug}`)],
			['/news', news.map((item) => `/news/${item.slug}`)]
		] as const) {
			expect(list(path), path).toMatchObject({
				'@id': `https://postmovo.com${path}#list`,
				numberOfItems: pages.length,
				itemListElement: pages.map((page, index) => ({
					'@type': 'ListItem',
					position: index + 1,
					url: `https://postmovo.com${page}`
				}))
			});
			// The page says the list is what it is about.
			expect(
				graph(path).find((node) => node['@id'] === `https://postmovo.com${path}#webpage`)
			).toMatchObject({ mainEntity: { '@id': `https://postmovo.com${path}#list` } });
		}
		expect(list('/pricing')).toBeUndefined();
	});

	test('a translated channel index lists the channel pages of its own language', () => {
		const head = pageHead('/ja/channels', en);
		const list = structuredDataForPage(head.social, head.locale.lang, {
			code: head.locale.code,
			texts: en
		})['@graph'].find((node) => node['@type'] === 'ItemList');
		expect(list).toMatchObject({
			'@id': 'https://postmovo.com/ja/channels#list',
			itemListElement: channelList.map((channel) => ({
				url: `https://postmovo.com/ja/channels/${channel.slug}`
			}))
		});
	});

	test('an article is dated to the second with an offset and written by the organization', () => {
		const [post] = posts;
		const [item] = news;
		expect(posts.length + news.length).toBeGreaterThan(1);
		for (const [path, type, entry] of [
			[`/blog/${post.slug}`, 'BlogPosting', post],
			[`/news/${item.slug}`, 'NewsArticle', item]
		] as const) {
			const article = graph(path).find((node) => node['@type'] === type);
			expect(article, path).toMatchObject({
				datePublished: `${entry.date}T00:00:00+00:00`,
				dateModified: `${entry.updated ?? entry.date}T00:00:00+00:00`,
				author: { '@id': 'https://postmovo.com/#organization' }
			});
			const dates = articleDates(path);
			expect(dates).toEqual({
				published: `${entry.date}T00:00:00+00:00`,
				modified: `${entry.updated ?? entry.date}T00:00:00+00:00`
			});
			expect(Date.parse(dates?.modified ?? '')).toBeGreaterThanOrEqual(
				Date.parse(dates?.published ?? '')
			);
		}
		expect(articleDates('/pricing')).toBeUndefined();
		const blog = graph('/blog').find((node) => node['@type'] === 'Blog');
		expect(blog).toMatchObject({
			blogPost: listPage('/blog', posts, 1).items.map((entry) => ({
				datePublished: `${entry.date}T00:00:00+00:00`
			}))
		});
	});

	test('every node of the home page is named in the form the site nodes use', () => {
		const ids = JSON.stringify(graph('/')).match(/"@id":"[^"]+"/gu) ?? [];
		expect(ids).toContain('"@id":"https://postmovo.com/#webpage"');
		expect(ids).toContain('"@id":"https://postmovo.com/#website"');
		expect(ids.filter((id) => id.includes('postmovo.com#'))).toEqual([]);
		// The page's URL stays the canonical link's form.
		expect(
			graph('/').find((node) => node['@id'] === 'https://postmovo.com/#webpage')
		).toMatchObject({ url: 'https://postmovo.com' });
	});

	test('the home page names its film, whose files exist and whose length is the real one', () => {
		const page = graph('/').find((node) => node['@id'] === 'https://postmovo.com/#webpage');
		const node = graph('/').find((entry) => entry['@type'] === 'VideoObject');
		expect(page).toMatchObject({ video: { '@id': node?.['@id'] } });
		expect(node).toMatchObject({
			name: `PostMovo in ${film.seconds} seconds`,
			duration: `PT${film.seconds}S`,
			contentUrl: `https://postmovo.com${film.src}`
		});
		for (const file of [film.src, film.srcSmall, film.preview, film.poster, film.posterSmall])
			expect(existsSync(new URL(`../../../static${file}`, import.meta.url)), file).toBe(true);
		const source = readFileSync(new URL('../../../film/film.js', import.meta.url), 'utf8');
		expect(source).toContain(`LENGTH = ${film.seconds};`);
		expect(graph('/pricing').some((entry) => entry['@type'] === 'VideoObject')).toBe(false);
	});

	test('the pricing page offers the free plan and both paid plans at what a month costs', () => {
		const software = graph('/pricing').find((node) =>
			[node['@type']].flat().includes('SoftwareApplication')
		);
		expect(software).toMatchObject({ offers: [{ price: '0' }, { price: '6' }, { price: '12' }] });
	});
});

describe('prices', () => {
	test('follow the plan source: three free channels, two months off a year, cheaper bands', () => {
		expect(freeChannels).toBe(3);
		expect(planMonthly('essentials', 1, 'monthly')).toBe(6);
		expect(planMonthly('essentials', 1, 'yearly')).toBe(5);
		expect(planMonthly('team', 3, 'yearly')).toBe(30);
		expect(volumeBands.map((band) => [band.label, band.essentials, band.team])).toEqual([
			['1–10', 6, 12],
			['11–25', 4, 4],
			['26–50', 3, 3],
			['51+', 1, 2]
		]);
	});

	test('the pricing title names the same starting price as the page', () => {
		const pricing = marketingRouteManifest.find((route) => route.path === '/pricing');
		expect(pricing?.title).toContain(`free for ${freeChannels} channels`);
		expect(pricing?.title).toContain(
			`then $${planMonthly('essentials', 1, 'monthly')} per channel`
		);
	});
});

describe('search results', () => {
	const english = marketingRouteManifest.filter((route) => indexablePaths.has(route.path));

	test('every indexable English page has a title and a description that are not cut off', () => {
		expect(english.length).toBeGreaterThan(50);
		for (const route of english) {
			expect(route.title.length, `${route.path} title: ${route.title}`).toBeLessThanOrEqual(60);
			expect(route.description.length, `${route.path} description`).toBeGreaterThanOrEqual(110);
			expect(route.description.length, `${route.path} description`).toBeLessThanOrEqual(160);
		}
	});

	test('every indexable page carries the day its content last changed', () => {
		for (const route of marketingRouteManifest.filter((entry) => indexablePaths.has(entry.path))) {
			expect(route.lastModified, route.path).toMatch(/^\d{4}-\d{2}-\d{2}$/u);
		}
	});

	test('a card is described once, without the label repeating its title', () => {
		expect(marketingRouteManifest.find((route) => route.path === '/contact')?.imageAlt).toBe(
			'Contact PostMovo. PostMovo preview card.'
		);
		expect(marketingRouteManifest.find((route) => route.path === '/pricing')?.imageAlt).toBe(
			'Pay for the channels you use. Pricing. PostMovo preview card.'
		);
	});

	test('a topic is listed once it has two posts, and only then indexed', () => {
		// Every topic has two posts at the moment; the loop still holds a new one-post topic back.
		expect(listedTopics.length).toBeGreaterThan(0);
		for (const topic of topics) {
			const listed = posts.filter((post) => post.topics.includes(topic.slug)).length >= 2;
			expect(listedTopics.includes(topic), topic.slug).toBe(listed);
			expect(indexablePaths.has(`/blog/topic/${topic.slug}`), topic.slug).toBe(listed);
		}
	});
});
