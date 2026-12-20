// Article bodies: one Markdown file per post in `blog/` and `news/`, named after the slug in
// `postmovoPosts` or `postmovoNews` (packages/social-images/src/postmovo-site.js). The catalogue
// holds the title, summary, date and cover; the file holds the body. Server-only: the parsed
// blocks reach the page through prerendered data.
import type { Block } from './blocks';
import { parseArticle } from './markdown';

const blogFiles = import.meta.glob<string>('./blog/*.md', {
	query: '?raw',
	import: 'default',
	eager: true
});
const newsFiles = import.meta.glob<string>('./news/*.md', {
	query: '?raw',
	import: 'default',
	eager: true
});

function body(
	files: typeof blogFiles,
	section: string,
	slug: string
): readonly Block[] | undefined {
	const path = `./${section}/${slug}.md`;
	const markdown = Object.entries(files).find(([key]) => key === path)?.[1];
	return markdown === undefined ? undefined : parseArticle(markdown, `${section}/${slug}.md`);
}

export const blogBody = (slug: string) => body(blogFiles, 'blog', slug);
export const newsBody = (slug: string) => body(newsFiles, 'news', slug);

const slugsOf = (files: typeof blogFiles) =>
	Object.keys(files).map((path) => path.replace(/^.*\/(.+)\.md$/u, '$1'));
export const articleFileSlugs = { blog: slugsOf(blogFiles), news: slugsOf(newsFiles) };
