// The blog articles a channel, agent or feature page links to. Server-only, like the cards.
import { postmovoPosts } from '@openpost/social-images/postmovo-site';
import { named } from '../i18n/fill';
import { blogBody } from './articles';
import type { Block, Rich } from './blocks';
import { blogCard, type PostCardData } from './cards';

type Section = 'channels' | 'agents' | 'features';

const rich = (block: Block): readonly Rich[] => {
	if ('p' in block) return [block.p];
	if ('ul' in block) return block.ul;
	if ('ol' in block) return block.ol;
	if ('tip' in block) return [block.tip];
	if ('table' in block) return [block.table.head, ...block.table.rows].flat();
	return [];
};
const linksOf = (slug: string) =>
	new Set((blogBody(slug) ?? []).flatMap(rich).flatMap((parts) => parts.map((part) => part.href)));

// Shown after the articles about the page's own subject, so that no page stands without a guide.
const general = {
	channels: [
		'cross-post-without-sounding-like-a-robot',
		'manage-multiple-social-media-accounts',
		'social-media-character-limits'
	],
	agents: [
		'what-is-mcp-for-social-media',
		'write-social-media-posts-with-ai',
		'ai-social-media-manager-for-a-solo-founder'
	],
	features: []
} satisfies Record<Section, readonly string[]>;

// A feature covers too much for its name to find its guides, so they are chosen by hand.
export const featureGuides = {
	publish: [
		'find-your-best-time-to-post',
		'batch-a-month-of-social-media-content',
		'product-launch-on-social-media'
	],
	create: [
		'social-media-content-ideas',
		'content-pillars-for-social-media',
		'how-to-write-social-media-captions'
	],
	community: [
		'reply-to-comments-faster-with-saved-replies',
		'user-generated-content',
		'manage-multiple-social-media-accounts'
	],
	insights: [
		'read-your-numbers-in-ten-minutes',
		'social-media-kpis',
		'social-media-report-template'
	],
	collaborate: [
		'social-media-approval-workflow-for-small-teams',
		'social-media-content-calendar',
		'social-media-audit'
	]
} satisfies Record<string, readonly string[]>;

// How much an article is about a page: its address names the subject, the subject is its category
// or one of its topics, or its text links to the page.
function closeness(post: (typeof postmovoPosts)[number], section: Section, slug: string) {
	const named = `-${post.slug}-`.includes(`-${slug}-`) ? 4 : 0;
	const topic = post.topics[0] === slug ? 2 : post.topics.includes(slug) ? 1 : 0;
	return named + topic + (linksOf(post.slug).has(`/${section}/${slug}`) ? 1 : 0);
}

/** Three guides for a page, or six when the blog has that many about its subject. */
export function guidesFor(section: Section, slug: string): PostCardData[] {
	const chosen = section === 'features' ? (named(featureGuides, slug) ?? []) : [];
	const own = postmovoPosts
		.map((post, index) => ({ post, index, score: closeness(post, section, slug) }))
		.filter(({ score }) => score > 0)
		.sort((a, b) => b.score - a.score || a.index - b.index)
		.map(({ post }) => post.slug);
	const slugs = [...new Set([...chosen, ...own, ...general[section]])];
	return slugs
		.flatMap((wanted) => postmovoPosts.filter((post) => post.slug === wanted))
		.slice(0, section !== 'features' && own.length >= 6 ? 6 : 3)
		.map(blogCard);
}
