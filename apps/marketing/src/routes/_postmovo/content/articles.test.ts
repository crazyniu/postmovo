import { describe, expect, test } from 'vitest';
import { postmovoNews, postmovoPosts, postmovoTopics } from '@openpost/social-images/postmovo-site';
import { articleFileSlugs, blogBody, newsBody, readMinutes } from './articles';
import { headingId } from './blocks';
import { relatedBlogCards } from './cards';
import { parseArticle } from './markdown';

describe('article Markdown files', () => {
	// Parses every article, which takes seconds on a busy machine.
	test(
		'every catalogued post has exactly one body file, and no file is orphaned',
		{ timeout: 30_000 },
		() => {
			expect([...articleFileSlugs.blog].sort()).toEqual(
				postmovoPosts.map((post) => post.slug).sort()
			);
			expect([...articleFileSlugs.news].sort()).toEqual(
				postmovoNews.map((item) => item.slug).sort()
			);
			for (const post of postmovoPosts) expect(blogBody(post.slug)?.length).toBeGreaterThan(0);
			for (const item of postmovoNews) expect(newsBody(item.slug)?.length).toBeGreaterThan(0);
		}
	);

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
		for (const post of postmovoPosts) {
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
