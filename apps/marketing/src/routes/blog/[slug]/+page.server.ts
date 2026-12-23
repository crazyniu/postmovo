import { error } from '@sveltejs/kit';
import { marketingPrerenderEntries } from '@openpost/social-images';
import { postmovoPosts } from '@openpost/social-images/postmovo-site';
import { blogBody, readMinutes } from '../../_postmovo/content/articles';
import { blogCard, relatedBlogCards } from '../../_postmovo/content/cards';
import type { PageServerLoad } from './$types';

export const prerender = true;

export function entries() {
	return marketingPrerenderEntries('/blog');
}

export const load: PageServerLoad = ({ params }) => {
	const post = postmovoPosts.find((candidate) => candidate.slug === params.slug);
	const blocks = blogBody(params.slug);
	if (!post || !blocks) error(404, 'Not found');
	return {
		post,
		blocks,
		minutes: readMinutes(blocks),
		topic: blogCard(post).topic,
		related: relatedBlogCards(post)
	};
};
