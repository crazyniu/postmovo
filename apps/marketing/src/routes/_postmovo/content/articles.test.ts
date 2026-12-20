import { describe, expect, test } from 'vitest';
import { postmovoNews, postmovoPosts } from '@openpost/social-images/postmovo-site';
import { articleFileSlugs, blogBody, newsBody } from './articles';
import { parseArticle } from './markdown';

describe('article Markdown files', () => {
	test('every catalogued post has exactly one body file, and no file is orphaned', () => {
		expect([...articleFileSlugs.blog].sort()).toEqual(
			postmovoPosts.map((post) => post.slug).sort()
		);
		expect([...articleFileSlugs.news].sort()).toEqual(postmovoNews.map((item) => item.slug).sort());
		for (const post of postmovoPosts) expect(blogBody(post.slug)?.length).toBeGreaterThan(0);
		for (const item of postmovoNews) expect(newsBody(item.slug)?.length).toBeGreaterThan(0);
	});

	test('parses the supported subset with inline formatting and tips', () => {
		const blocks = parseArticle(
			[
				'## Set **it** up',
				'Read [the docs](https://postmovo.com/docs) and run `openpost login`.',
				'1. One\n2. Two',
				'> **Tip:** Keep drafts.',
				'```bash\nopenpost posts list\n```',
				'![Calendar](https://example.com/calendar.webp)'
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
			{ image: 'https://example.com/calendar.webp', alt: 'Calendar' }
		]);
	});

	test('rejects Markdown the article layout cannot show', () => {
		expect(() => parseArticle('# Title', 'a.md')).toThrow('a.md: Markdown level 1 heading');
		expect(() => parseArticle('<div>raw</div>', 'b.md')).toThrow('b.md: Markdown html');
		expect(() => parseArticle('- a\n  - b', 'c.md')).toThrow('nested list content');
	});
});
