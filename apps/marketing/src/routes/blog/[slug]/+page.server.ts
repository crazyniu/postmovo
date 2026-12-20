import { error } from '@sveltejs/kit';
import { marketingPrerenderEntries } from '@openpost/social-images';
import { postmovoPosts } from '@openpost/social-images/postmovo-site';
import { blogBody } from '../../_postmovo/content/articles';
import type { PageServerLoad } from './$types';

export const prerender = true;

export function entries() {
	return marketingPrerenderEntries('/blog');
}

export const load: PageServerLoad = ({ params }) => {
	const post = postmovoPosts.find((candidate) => candidate.slug === params.slug);
	const blocks = blogBody(params.slug);
	if (!post || !blocks) error(404, 'Not found');
	const related = postmovoPosts
		.filter((other) => other.slug !== post.slug)
		.slice(0, 3)
		.map((other) => ({
			href: `/blog/${other.slug}`,
			title: other.title,
			summary: other.summary,
			date: other.date,
			cover: other.cover
		}));
	return { post, blocks, related };
};
