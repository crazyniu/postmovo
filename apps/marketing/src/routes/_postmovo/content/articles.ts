// Article bodies: one Markdown file per post in `blog/` and `news/`, named after the slug in
// `postmovoPostPlan` or `postmovoNewsPlan` (packages/social-images/src/postmovo-site.js). The catalogue
// holds the title, summary, date and cover; the file holds the body. Server-only: the parsed
// blocks reach the page through prerendered data.
import {
	postmovoNews,
	postmovoNewsPlan,
	postmovoPostPlan,
	postmovoPosts
} from '@openpost/social-images/postmovo-site';
import type { Block, Rich } from './blocks';
import { channelStatus } from './channel-status';
import { parseArticle } from './markdown';
import { planFacts } from './plan-facts';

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

const paths = (section: string, items: readonly { slug: string }[]) =>
	items.map((item) => `/${section}/${item.slug}`);
const published = new Set([...paths('blog', postmovoPosts), ...paths('news', postmovoNews)]);
const waiting = new Set(
	[...paths('blog', postmovoPostPlan), ...paths('news', postmovoNewsPlan)].filter(
		(path) => !published.has(path)
	)
);

// Articles written together link to each other but come out on different days. A link to one that
// is not out yet stays plain words; the build of its day turns it into a link.
export const unlinkWaiting = (markdown: string, isWaiting = (path: string) => waiting.has(path)) =>
	markdown.replace(
		/\[([^\]]+)\]\((?:https:\/\/postmovo\.com)?(\/(?:blog|news)\/[a-z0-9-]+)(?:#[^)]*)?\)/gu,
		(link, text: string, path: string) => (isWaiting(path) ? text : link)
	);

// Every page with post cards reads all bodies for their reading time, so each is parsed once.
const parsed = new Map<string, readonly Block[]>();

function body(
	files: typeof blogFiles,
	section: string,
	slug: string
): readonly Block[] | undefined {
	const path = `./${section}/${slug}.md`;
	const known = parsed.get(path);
	if (known) return known;
	const markdown = Object.entries(files).find(([key]) => key === path)?.[1];
	if (markdown === undefined) return undefined;
	const source = `${section}/${slug}.md`;
	const text = planFacts(channelStatus(unlinkWaiting(markdown), source), source);
	const blocks = parseArticle(text, source);
	parsed.set(path, blocks);
	return blocks;
}

export const blogBody = (slug: string) => body(blogFiles, 'blog', slug);
export const newsBody = (slug: string) => body(newsFiles, 'news', slug);

const slugsOf = (files: typeof blogFiles) =>
	Object.keys(files).map((path) => path.replace(/^.*\/(.+)\.md$/u, '$1'));
export const articleFileSlugs = { blog: slugsOf(blogFiles), news: slugsOf(newsFiles) };

const words = (text: string) => text.split(/\s+/u).filter(Boolean).length;
const richWords = (rich: Rich) => words(rich.map((part) => part.text).join(''));

function blockWords(block: Block): number {
	if ('code' in block) return words(block.code);
	if ('image' in block) return 0;
	if ('ul' in block) return block.ul.reduce((sum, item) => sum + richWords(item), 0);
	if ('ol' in block) return block.ol.reduce((sum, item) => sum + richWords(item), 0);
	if ('table' in block) {
		return [block.table.head, ...block.table.rows]
			.flat()
			.reduce((sum, cell) => sum + richWords(cell), 0);
	}
	if ('h2' in block) return richWords(block.h2);
	if ('h3' in block) return richWords(block.h3);
	if ('quote' in block) return richWords(block.quote);
	if ('tip' in block) return richWords(block.tip);
	return richWords(block.p);
}

export const wordCount = (blocks: readonly Block[]) =>
	blocks.reduce((sum, block) => sum + blockWords(block), 0);

// Reading time at 220 words a minute, never less than one minute.
export const readMinutes = (blocks: readonly Block[]) =>
	Math.max(1, Math.round(wordCount(blocks) / 220));
