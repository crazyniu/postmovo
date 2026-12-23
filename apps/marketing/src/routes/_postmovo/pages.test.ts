import { describe, expect, test } from 'vitest';
import {
	marketingTelemetryPath,
	resolveMarketingSocial,
	splitMarketingListPage
} from '@openpost/social-images';
import { cardsPerPage, laterPages, listPage, listPagePath, pageLinks } from './pages';
import { isIndexable, posts, postsInTopic, topicPath, topics } from './site';
import { structuredDataForPage } from './structured-data';

const blogPages = ['1', ...laterPages('/blog', posts)].map(Number);
const lists = [
	{ path: '/blog', items: posts },
	...topics.map((topic) => ({ path: topicPath(topic.slug), items: postsInTopic(topic.slug) }))
];

describe('list pages', () => {
	test('every post of the blog and of each topic is on exactly one page, in order', () => {
		for (const { path, items } of lists) {
			const pages = ['1', ...laterPages(path, items)].map((page) =>
				listPage(path, items, Number(page))
			);
			expect(
				pages.flatMap((page) => page.items),
				path
			).toEqual(items);
			for (const page of pages) expect(page.items.length, path).toBeGreaterThan(0);
		}
		// The wide card on top of the blog comes on top of its twelve.
		expect(listPage('/blog', posts, 1).items).toHaveLength(cardsPerPage + 1);
		expect(listPage('/blog', posts, 2).items).toHaveLength(cardsPerPage);
	});

	test('a full last page has no empty page after it', () => {
		const items = (count: number) => Array.from({ length: count }, (_, index) => index);
		expect(laterPages('/blog/topic/x', items(cardsPerPage))).toEqual([]);
		expect(laterPages('/blog/topic/x', items(cardsPerPage + 1))).toEqual(['2']);
		expect(laterPages('/blog', items(cardsPerPage + 1))).toEqual([]);
	});

	test('page links keep the ends and the neighbours, and dots stand for two pages or more', () => {
		expect(pageLinks(1, 2)).toEqual([1, 2]);
		expect(pageLinks(1, 8)).toEqual([1, 2, null, 8]);
		expect(pageLinks(4, 8)).toEqual([1, 2, 3, 4, 5, null, 8]);
		expect(pageLinks(5, 9)).toEqual([1, null, 4, 5, 6, null, 9]);
		expect(pageLinks(8, 8)).toEqual([1, null, 7, 8]);
	});

	test('each page of the blog has its own address, title and description', () => {
		expect(blogPages.length).toBeGreaterThan(1);
		const heads = blogPages.map((page) => resolveMarketingSocial(listPagePath('/blog', page)));
		for (const key of ['canonical', 'title', 'description'] as const) {
			expect(new Set(heads.map((head) => head[key])).size, key).toBe(blogPages.length);
		}
		const [, second] = heads;
		expect(second.canonical).toBe('https://postmovo.com/blog/page/2');
		expect(second.title).toContain('page 2');
		for (const { path } of lists) {
			const { title } = resolveMarketingSocial(listPagePath(path, 10));
			expect(title.length, title).toBeLessThanOrEqual(60);
		}
		expect(isIndexable('/blog/page/2')).toBe(true);
		// Statistics count the list, whichever page of it was open.
		expect(marketingTelemetryPath('/blog/page/2')).toBe('/blog');
		expect(marketingTelemetryPath('/unlisted/page/2')).toBe('/unknown');
		expect(splitMarketingListPage('/blog/page/1')).toEqual({ path: '/blog/page/1', page: 1 });
	});

	test('a later page lists its own posts for search engines, under its place in the site', () => {
		const graph = structuredDataForPage(resolveMarketingSocial('/blog/page/2'))['@graph'];
		expect(graph.find((node) => node['@type'] === 'Blog')).toMatchObject({
			blogPost: listPage('/blog', posts, 2).items.map((post) => ({ headline: post.title }))
		});
		expect(graph.find((node) => node['@type'] === 'BreadcrumbList')).toMatchObject({
			itemListElement: [{ name: 'Home' }, { name: 'Blog' }, { name: 'Page 2' }]
		});
	});
});
