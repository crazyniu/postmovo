// Turns an article's Markdown into body blocks at build time. Only the subset the article
// layout renders is accepted; anything else fails the build so it is never silently dropped.
import { fromMarkdown } from 'mdast-util-from-markdown';
import { gfmTableFromMarkdown } from 'mdast-util-gfm-table';
import { gfmTable } from 'micromark-extension-gfm-table';
import type { BlockContent, ListItem, PhrasingContent, RootContent } from 'mdast';
import type { Block, Inline } from './blocks';

const tipPrefix = 'Tip:';

function unsupported(kind: string, source: string): never {
	throw new Error(`${source}: Markdown ${kind} is not supported in articles`);
}

function inline(
	nodes: readonly PhrasingContent[],
	source: string,
	marks: Omit<Inline, 'text'> = {}
) {
	const out: Inline[] = [];
	for (const node of nodes) {
		switch (node.type) {
			case 'text':
				out.push({ ...marks, text: node.value.replace(/\s*\n\s*/gu, ' ') });
				break;
			case 'break':
				out.push({ ...marks, text: ' ' });
				break;
			case 'inlineCode':
				out.push({ ...marks, code: true, text: node.value });
				break;
			case 'strong':
				out.push(...inline(node.children, source, { ...marks, strong: true }));
				break;
			case 'emphasis':
				out.push(...inline(node.children, source, { ...marks, em: true }));
				break;
			case 'link':
				out.push(...inline(node.children, source, { ...marks, href: node.url }));
				break;
			default:
				unsupported(node.type, source);
		}
	}
	return out;
}

function listItem(item: ListItem, source: string) {
	const [first, ...rest] = item.children;
	if (first?.type !== 'paragraph' || rest.length > 0) unsupported('nested list content', source);
	return inline(first.children, source);
}

function block(node: RootContent | BlockContent, source: string): Block {
	switch (node.type) {
		case 'heading':
			if (node.depth === 2) return { h2: inline(node.children, source) };
			if (node.depth === 3) return { h3: inline(node.children, source) };
			return unsupported(`level ${node.depth} heading`, source);
		case 'paragraph': {
			const [only] = node.children;
			if (node.children.length === 1 && only.type === 'image') {
				return { image: only.url, alt: only.alt ?? '' };
			}
			return { p: inline(node.children, source) };
		}
		case 'list': {
			const items = node.children.map((item) => listItem(item, source));
			return node.ordered ? { ol: items } : { ul: items };
		}
		case 'table': {
			const [head, ...rows] = node.children.map((row) =>
				row.children.map((cell) => inline(cell.children, source))
			);
			if (!head || rows.length === 0) return unsupported('table without rows', source);
			return { table: { head, rows } };
		}
		case 'code':
			return node.lang ? { code: node.value, lang: node.lang } : { code: node.value };
		case 'blockquote': {
			const [only] = node.children;
			if (node.children.length !== 1 || only.type !== 'paragraph') {
				return unsupported('multi-paragraph quote', source);
			}
			const [lead, ...after] = only.children;
			// "> **Tip:** text" is a tip callout; any other quote stays a quote.
			if (
				lead?.type === 'strong' &&
				lead.children.length === 1 &&
				lead.children[0].type === 'text' &&
				lead.children[0].value === tipPrefix
			) {
				const text = inline(after, source);
				const [head, ...tail] = text;
				return { tip: head ? [{ ...head, text: head.text.trimStart() }, ...tail] : [] };
			}
			return { quote: inline(only.children, source) };
		}
		default:
			return unsupported(node.type, source);
	}
}

export function parseArticle(markdown: string, source: string): readonly Block[] {
	return fromMarkdown(markdown, {
		extensions: [gfmTable()],
		mdastExtensions: [gfmTableFromMarkdown()]
	}).children.map((node) => block(node, source));
}
