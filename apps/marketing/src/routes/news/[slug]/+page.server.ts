import { error } from '@sveltejs/kit';
import { marketingPrerenderEntries } from '@openpost/social-images';
import { postmovoNews } from '@openpost/social-images/postmovo-site';
import { newsBody } from '../../_postmovo/content/articles';
import type { PageServerLoad } from './$types';

export const prerender = true;

export function entries() {
	return marketingPrerenderEntries('/news');
}

export const load: PageServerLoad = ({ params }) => {
	const item = postmovoNews.find((candidate) => candidate.slug === params.slug);
	const blocks = newsBody(params.slug);
	if (!item || !blocks) error(404, 'Not found');
	const related = postmovoNews
		.filter((other) => other.slug !== item.slug)
		.slice(0, 3)
		.map((other) => ({
			href: `/news/${other.slug}`,
			title: other.title,
			summary: other.summary,
			date: other.date,
			cover: other.cover
		}));
	return { item, blocks, related };
};
