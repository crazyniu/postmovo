import { describe, expect, test } from 'vitest';
import {
	postmovoNewsPlan,
	postmovoPostPlan,
	postmovoPosts,
	postmovoPublished,
	postmovoTopics
} from '@openpost/social-images/postmovo-site';
import { articleFileSlugs, blogBody, newsBody, readMinutes, unlinkWaiting } from './articles';
import { headingId } from './blocks';
import { relatedBlogCards } from './cards';
import { parseArticle } from './markdown';

const articleSources = import.meta.glob<string>('./{blog,news}/*.md', {
	query: '?raw',
	import: 'default',
	eager: true
});

describe('article Markdown files', () => {
	// Parses every article, which takes seconds on a busy machine.
	test(
		'every catalogued post has exactly one body file, and no file is orphaned',
		{ timeout: 30_000 },
		() => {
			expect([...articleFileSlugs.blog].sort()).toEqual(
				postmovoPostPlan.map((post) => post.slug).sort()
			);
			expect([...articleFileSlugs.news].sort()).toEqual(
				postmovoNewsPlan.map((item) => item.slug).sort()
			);
			for (const post of postmovoPostPlan) expect(blogBody(post.slug)?.length).toBeGreaterThan(0);
			for (const item of postmovoNewsPlan) expect(newsBody(item.slug)?.length).toBeGreaterThan(0);
		}
	);

	test('an article comes out on its day, newest first, and keeps the order given within a day', () => {
		const plan = [
			{ slug: 'later', date: '2027-01-06' },
			{ slug: 'first', date: '2027-01-02' },
			{ slug: 'same-day-a', date: '2027-01-04' },
			{ slug: 'same-day-b', date: '2027-01-04' }
		];
		const slugs = (day: string) => postmovoPublished(plan, day).map((item) => item.slug);
		expect(slugs('2027-01-01')).toEqual([]);
		expect(slugs('2027-01-03')).toEqual(['first']);
		expect(slugs('2027-01-04')).toEqual(['same-day-a', 'same-day-b', 'first']);
		expect(slugs('2027-01-06')).toEqual(['later', 'same-day-a', 'same-day-b', 'first']);
	});

	test('a link to an article that is not out yet stays plain words', () => {
		const waiting = (path: string) => path === '/blog/waiting';
		expect(
			unlinkWaiting(
				'See [this](/blog/waiting), [that](https://postmovo.com/blog/waiting#part) and [these](/blog/out).',
				waiting
			)
		).toBe('See this, that and [these](/blog/out).');
	});

	test('every date is a real day, and no day after the first batch brings more than two posts', () => {
		const perDay = new Map<string, number>();
		for (const { slug, date } of [...postmovoPostPlan, ...postmovoNewsPlan]) {
			expect(new Date(`${date}T00:00:00Z`).toISOString().slice(0, 10), slug).toBe(date);
		}
		for (const { date } of postmovoPostPlan) perDay.set(date, (perDay.get(date) ?? 0) + 1);
		expect([...perDay].filter(([day, count]) => day > '2026-12-23' && count > 2)).toEqual([]);
	});

	test('an article is changed after it came out, not while it waits for its day', () => {
		expect(
			postmovoPostPlan
				.filter(({ date, updated }) => updated !== undefined && updated <= date)
				.map(({ slug }) => slug)
		).toEqual([]);
	});

	test('every link to an article names one in the catalogue', () => {
		const known = new Set([
			...postmovoPostPlan.map((post) => `/blog/${post.slug}`),
			...postmovoNewsPlan.map((item) => `/news/${item.slug}`)
		]);
		const links = Object.values(articleSources).flatMap((markdown) =>
			[...markdown.matchAll(/\]\((?:https:\/\/postmovo\.com)?(\/(?:blog|news)\/[^)#\s]+)/gu)].map(
				([, path]) => path
			)
		);
		expect(links.length).toBeGreaterThan(300);
		expect(links.filter((path) => !known.has(path) && !path.startsWith('/blog/topic/'))).toEqual(
			[]
		);
	});

	test('parses the supported subset with inline formatting and tips', () => {
		const blocks = parseArticle(
			[
				'## Set **it** up',
				'Read [the docs](https://postmovo.com/docs) and run `openpost login`.',
				'1. One\n2. Two',
				'> **Tip:** Keep drafts.',
				'```bash\nopenpost posts list\n```',
				'![Calendar](https://example.com/calendar.webp)',
				'| Network | Limit |\n| --- | --- |\n| X | **280** |'
			].join('\n\n'),
			'fixture.md'
		);
		expect(blocks).toEqual([
			{ h2: [{ text: 'Set ' }, { strong: true, text: 'it' }, { text: ' up' }] },
			{
				p: [
					{ text: 'Read ' },
					{ href: 'https://postmovo.com/docs', text: 'the docs' },
					{ text: ' and run ' },
					{ code: true, text: 'openpost login' },
					{ text: '.' }
				]
			},
			{ ol: [[{ text: 'One' }], [{ text: 'Two' }]] },
			{ tip: [{ text: 'Keep drafts.' }] },
			{ code: 'openpost posts list', lang: 'bash' },
			{ image: 'https://example.com/calendar.webp', alt: 'Calendar' },
			{
				table: {
					head: [[{ text: 'Network' }], [{ text: 'Limit' }]],
					rows: [[[{ text: 'X' }], [{ strong: true, text: '280' }]]]
				}
			}
		]);
	});

	test('rejects Markdown the article layout cannot show', () => {
		expect(() => parseArticle('# Title', 'a.md')).toThrow('a.md: Markdown level 1 heading');
		expect(() => parseArticle('<div>raw</div>', 'b.md')).toThrow('b.md: Markdown html');
		expect(() => parseArticle('- a\n  - b', 'c.md')).toThrow('nested list content');
	});

	test('every post names at least one topic, and only catalogued ones', () => {
		const known = new Set(postmovoTopics.map((topic) => topic.slug));
		for (const post of postmovoPostPlan) {
			expect(post.topics.length, post.slug).toBeGreaterThan(0);
			expect(
				post.topics.filter((topic) => !known.has(topic)),
				post.slug
			).toEqual([]);
		}
	});

	test('reading time counts every kind of block at 220 words a minute', () => {
		const word = (count: number) => [
			{ text: Array.from({ length: count }, () => 'word').join(' ') }
		];
		expect(readMinutes([{ p: word(3) }])).toBe(1);
		expect(
			readMinutes([{ p: word(300) }, { ul: [word(100), word(100)] }, { code: 'a b c d e f' }])
		).toBe(2);
	});

	test('section anchors are lowercase words joined by hyphens', () => {
		expect(
			headingId([{ text: 'Set ' }, { text: 'it', strong: true }, { text: ' up: step 1!' }])
		).toBe('set-it-up-step-1');
	});

	test('related articles share the most topics first and leave the post itself out', () => {
		const post = postmovoPosts.find((item) => item.slug === 'one-long-video-many-short-ones');
		expect(post).toBeDefined();
		if (!post) return;
		const related = relatedBlogCards(post);
		expect(related).toHaveLength(3);
		expect(related.map((card) => card.href)).not.toContain(`/blog/${post.slug}`);
		const shared = (href: string) =>
			postmovoPosts
				.find((item) => `/blog/${item.slug}` === href)
				?.topics.filter((topic) => post.topics.includes(topic)).length ?? 0;
		const chosen = related.map((card) => shared(card.href));
		const every = postmovoPosts
			.filter((item) => item !== post)
			.map((item) => shared(`/blog/${item.slug}`))
			.toSorted((a, b) => b - a);
		expect(chosen).toEqual(every.slice(0, 3));
		expect(every[0]).toBeGreaterThan(every.at(-1) ?? 0);
	});
});
